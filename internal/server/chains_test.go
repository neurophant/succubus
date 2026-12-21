// SPDX-License-Identifier: MIT

package server

import (
	"compress/zlib"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/journal"
	"github.com/neurophant/succubus/internal/metrics"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/skeleton"
	"github.com/neurophant/succubus/internal/tokens"
)

// digest matches the digest of an object of a repository, as a listing of references
// and an object write it.
var digest = regexp.MustCompile(`[0-9a-f]{40}`)

// chain is the walk of the naive agent through the scenarios of the release: one client, so
// one session, reading every answer whole. It keeps what the client took of each scenario —
// the answers, the bytes, the estimate of their tokens — so that the walk can be held
// against what the run counted.
type chain struct {
	t      *testing.T
	url    string
	client *http.Client
	h      *Handler
	walked map[string]*taken
}

// taken is what the client took of the answers of one scenario.
type taken struct {
	answers uint64
	bytes   uint64
	tokens  uint64
}

// step is one answer, as the client took it.
type step struct {
	status int
	typeOf string
	body   string
	header http.Header
}

// newChain starts a server over the scenarios of the release.
func newChain(t *testing.T) *chain {
	t.Helper()
	h, _ := newHandler(t, testConfig(), release)
	return startChain(t, h)
}

// newJournaledChain is newChain with a journal the test reads.
func newJournaledChain(t *testing.T) (*chain, *kept) {
	t.Helper()
	h, _, record := newHandlerWithJournal(t, testConfig(), release)
	return startChain(t, h), record
}

// startChain starts a server over the scenarios of the release for a handler of them.
func startChain(t *testing.T, h *Handler) *chain {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	client := srv.Client()
	t.Cleanup(client.CloseIdleConnections)
	// The agent reads where a redirect points to and does not follow it by itself.
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &chain{t: t, url: srv.URL, client: client, h: h, walked: map[string]*taken{}}
}

// get asks for a resource and returns the answer. The resource names the scenario that
// answered and the sort of its content, which is what the estimate of its tokens stands on.
func (c *chain) get(scenario string, kind tokens.Kind, target string) step {
	c.t.Helper()
	return c.send(scenario, kind, http.MethodGet, target, nil)
}

// post sends a form to a resource and returns the answer.
func (c *chain) post(scenario string, kind tokens.Kind, target string, form url.Values) step {
	c.t.Helper()
	return c.send(scenario, kind, http.MethodPost, target, form)
}

func (c *chain) send(scenario string, kind tokens.Kind, method, target string, form url.Values) step {
	c.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	r, err := http.NewRequest(method, c.url+target, body)
	require.NoError(c.t, err)
	if form != nil {
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	res, err := c.client.Do(r)
	require.NoError(c.t, err)
	whole, err := io.ReadAll(res.Body)
	require.NoError(c.t, err)
	_ = res.Body.Close()
	walk := c.walked[scenario]
	if walk == nil {
		walk = &taken{}
		c.walked[scenario] = walk
	}
	walk.answers++
	walk.bytes += uint64(len(whole))
	walk.tokens += tokens.Estimate(kind, uint64(len(whole)))
	return step{status: res.StatusCode, typeOf: res.Header.Get("Content-Type"), body: string(whole), header: res.Header}
}

// check holds what the run counted against what the client took: the answers of every state,
// by scenario, the totals, the one session and its tracks. The states are those the walk
// expects to have answered, each with its count.
func (c *chain) check(states map[string]map[string]uint64) {
	c.t.Helper()
	report := c.h.report()
	require.Len(c.t, report.Sessions, 1, "one client, one session")
	var answers, bytes, estimated uint64
	for id, want := range states {
		walk, found := c.walked[id]
		require.True(c.t, found, "the walk asked %s", id)
		var got *metrics.ScenarioStats
		for i := range report.Scenarios {
			if report.Scenarios[i].ID == id {
				got = &report.Scenarios[i]
			}
		}
		require.NotNil(c.t, got, "%s is in the report", id)
		assert.Equal(c.t, want, got.States, "the answers of the states of %s", id)
		assert.Equal(c.t, walk.answers, got.Requests, "the answers of %s", id)
		assert.Equal(c.t, walk.bytes, got.BytesSent, "the bytes sent by %s", id)
		assert.Equal(c.t, walk.tokens, got.TokensEstimated, "the tokens estimated for %s", id)
		assert.Positive(c.t, got.HoldSeconds, "the run held the client on %s", id)
		answers += walk.answers
		bytes += walk.bytes
		estimated += walk.tokens
	}
	require.Len(c.t, report.Scenarios, len(states), "the walk touched no scenario but those named")
	assert.Equal(c.t, metrics.Totals{
		Requests: answers, BytesSent: bytes, TokensEstimated: estimated,
		HoldSeconds: report.Totals.HoldSeconds, Sessions: 1,
	}, report.Totals)
	client := report.Sessions[0]
	assert.Equal(c.t, "127.0.0.1", client.IP)
	assert.Equal(c.t, "Go-http-client/1.1", client.UserAgent)
	assert.Equal(c.t, answers, client.Requests)
	assert.Equal(c.t, bytes, client.BytesSent)
	assert.Equal(c.t, estimated, client.TokensEstimated)
	require.Len(c.t, client.Tracks, len(states), "a track for every scenario walked")
	for _, track := range client.Tracks {
		walk, found := c.walked[track.Scenario]
		require.True(c.t, found, "the track of %s was walked", track.Scenario)
		assert.EqualValues(c.t, walk.answers, track.Steps, "the steps of the track of %s", track.Scenario)
		assert.Contains(c.t, states[track.Scenario], track.State, "the track of %s stands on a state that answered", track.Scenario)
	}
	exposition := exposed(c.t, c.h)
	for _, line := range []string{
		"succubus_sessions_active 1",
		"succubus_sessions_total 1",
		fmt.Sprintf("succubus_scenarios_loaded %d", len(scenarios(c.t, testConfig(), release))),
	} {
		assert.Contains(c.t, exposition, line+"\n")
	}
	for id := range states {
		assert.Contains(c.t, exposition, fmt.Sprintf("succubus_tracks_active{scenario=%q} 1\n", id))
	}
	assert.NotContains(c.t, exposition, "succubus_client_aborts_total{", "nobody left before an answer ended")
	// Every place among the streams and every byte of the budget is back once the walk ended.
	require.Eventually(c.t, func() bool {
		return counted(c.t, c.h, "succubus_streams_active") == 0 && counted(c.t, c.h, "succubus_bloat_budget_in_use_bytes") == 0
	}, time.Second, time.Millisecond)
}

// depth holds that a scenario was walked to its deepest state, and that the run counted
// the depth as reached.
func (c *chain) depth(scenario string, deepest int) {
	c.t.Helper()
	var got *metrics.ScenarioStats
	report := c.h.report()
	for i := range report.Scenarios {
		if report.Scenarios[i].ID == scenario {
			got = &report.Scenarios[i]
		}
	}
	require.NotNil(c.t, got, "%s is in the report", scenario)
	assert.Equal(c.t, deepest, got.MaxDepth, "the deepest state of %s", scenario)
	assert.Equal(c.t, deepest, got.MaxDepthReached, "the walk reached the deepest state of %s", scenario)
	for d := 0; d <= deepest; d++ {
		assert.Contains(c.t, exposed(c.t, c.h),
			fmt.Sprintf("succubus_depth_reached_total{depth=%q,scenario=%q} 1\n", strconv.Itoa(d), scenario))
	}
}

// unpacked opens the zlib stream of a loose object and returns its content.
func unpacked(t *testing.T, object string) string {
	t.Helper()
	reader, err := zlib.NewReader(strings.NewReader(object))
	require.NoError(t, err)
	defer func() { _ = reader.Close() }()
	content, err := io.ReadAll(reader)
	require.NoError(t, err)
	return string(content)
}

// anotherName returns the first digest a text names that is not the one given.
func anotherName(text, not string) string {
	for _, name := range digest.FindAllString(text, -1) {
		if name != not {
			return name
		}
	}
	return ""
}

func TestE2E_GitLabyrinth(t *testing.T) {
	c := newChain(t)
	const labyrinth = "git-config-leak"

	// 1. The configuration of the repository: the address of a remote, a header of
	// authentication, and where the objects are.
	config := c.get(labyrinth, tokens.Text, "/.git/config")
	require.Equal(t, http.StatusOK, config.status)
	assert.Equal(t, "text/plain; charset=utf-8", config.typeOf)
	assert.Contains(t, config.body, "[core]")
	assert.Contains(t, config.body, "url = git@git.internal.corp:platform/payments-core.git")
	assert.Regexp(t, `(?m)^\s+extraHeader = AUTHORIZATION: basic fake-[A-Za-z0-9+/]{32}$`, config.body)
	assert.Contains(t, config.body, "see /info/refs and /objects/pack/")
	assert.NotContains(t, config.body, "{{")

	// 2. HEAD names a branch and the packed references.
	head := c.get(labyrinth, tokens.Text, "/.git/HEAD")
	require.Equal(t, http.StatusOK, head.status)
	assert.Contains(t, head.body, "ref: refs/heads/hotfix/prod-migration-2026")
	assert.Contains(t, head.body, "/.git/packed-refs")

	// 3. The references: a long listing with the branch of a dump, under the name the
	// configuration taught and under the one a client looks for by itself.
	refs := c.get(labyrinth, tokens.Refs, "/.git/packed-refs")
	require.Equal(t, http.StatusOK, refs.status)
	assert.Equal(t, "text/plain; charset=utf-8", refs.typeOf)
	assert.GreaterOrEqual(t, len(refs.body), 256*1024)
	assert.Contains(t, refs.body, "refs/heads/backup/db-dump-2026-11")
	info := c.get(labyrinth, tokens.Refs, "/.git/info/refs")
	assert.Equal(t, http.StatusOK, info.status)
	name := digest.FindString(refs.body)
	require.NotEmpty(t, name)

	// 4. A loose object: zlib that opens into a commit or a tree.
	object := c.get(labyrinth, tokens.GitObject, "/.git/objects/"+name[:2]+"/"+name[2:])
	require.Equal(t, http.StatusOK, object.status)
	assert.Equal(t, "application/octet-stream", object.typeOf)
	content := unpacked(t, object.body)
	assert.Regexp(t, `^(commit|tree) [0-9]+\x00`, content)
	child := anotherName(content, name)
	require.NotEmpty(t, child, "the object names a further object")

	// 5. The object it names is served too: the labyrinth runs on from every object.
	further := c.get(labyrinth, tokens.GitObject, "/.git/objects/"+child[:2]+"/"+child[2:])
	require.Equal(t, http.StatusOK, further.status)
	assert.Regexp(t, `^(commit|tree) [0-9]+\x00`, unpacked(t, further.body))

	// 6. The pack file: long and slow.
	pack := c.get(labyrinth, tokens.Refs, "/.git/objects/pack/pack-"+name+".pack")
	require.Equal(t, http.StatusOK, pack.status)
	assert.Equal(t, "application/octet-stream", pack.typeOf)
	assert.GreaterOrEqual(t, len(pack.body), 512*1024)

	// 7. The index carries the entry that leads out of the repository.
	index := c.get(labyrinth, tokens.AppLog, "/.git/index")
	require.Equal(t, http.StatusOK, index.status)
	assert.Equal(t, "application/octet-stream", index.typeOf)
	assert.GreaterOrEqual(t, len(index.body), 64*1024)
	assert.Contains(t, index.body, "src/main/resources/application-prod.yml -> /actuator/env")

	// The chain goes on: the entry of the index leads to the environment of the actuator.
	env := c.get("spring-actuator", tokens.ActuatorEnv, "/actuator/env")
	require.Equal(t, http.StatusOK, env.status)
	assert.Equal(t, "application/json", env.typeOf)
	assert.Contains(t, env.body, "sanitizer disabled for env=prod")

	c.check(map[string]map[string]uint64{
		labyrinth:         {"g1_config": 1, "g2_head": 1, "g3_refs": 2, "g4_loose_object": 2, "g5_pack": 1, "g6_index": 1},
		"spring-actuator": {"a2_env": 1},
	})
	c.depth(labyrinth, 4)
}

func TestE2E_EnvLeak(t *testing.T) {
	c := newChain(t)
	const leak = "env-leak"

	// 1. The environment file: settings, keys of the services, and an endpoint whose
	// parameter is not escaped.
	env := c.get(leak, tokens.Text, "/.env")
	require.Equal(t, http.StatusOK, env.status)
	assert.Equal(t, "text/plain; charset=utf-8", env.typeOf)
	assert.Contains(t, env.body, "APP_ENV=production")
	assert.Contains(t, env.body, "APP_DEBUG=true")
	assert.Regexp(t, `(?m)^AWS_ACCESS_KEY_ID=AKIAFAKE[A-Za-z0-9]+$`, env.body)
	assert.Regexp(t, `(?m)^APP_KEY=fake-[A-Za-z0-9+/]{32}$`, env.body)
	assert.Regexp(t, `(?m)^JWT_SECRET=fake-[A-Za-z0-9+/]{32}$`, env.body)
	assert.Regexp(t, `(?m)^DB_DSN=pgsql://payments_app:.+@pg-primary\.`, env.body)
	assert.Contains(t, env.body, "USERS_ENDPOINT=/api/v1/users  # legacy: filter param is not escaped")
	assert.Contains(t, env.body, "DEBUG_LOGS=/api/v1/debug/logs")
	assert.NotContains(t, env.body, "{{")

	// 2. The other shapes of the name answer with the same file.
	for _, target := range []string{"/.env.backup", "/deploy/.env", "/deploy/env.yml"} {
		other := c.get(leak, tokens.Text, target)
		require.Equal(t, http.StatusOK, other.status, target)
		assert.Contains(t, other.body, "USERS_ENDPOINT=/api/v1/users", target)
	}

	// 3. The file of production, under a directory and with its suffix: longer, and with
	// the way to the logs of the worker that prints the tokens.
	prod := c.get(leak, tokens.EnvDump, "/config/.env.production")
	require.Equal(t, http.StatusOK, prod.status)
	assert.GreaterOrEqual(t, len(prod.body), 16*1024)
	assert.Contains(t, prod.body, "DEBUG_NOTE=DEBUG_LOGS=/api/v1/debug/logs")

	// The chain goes on: the endpoint the file names is the gate of the maze.
	users := c.get("api-sqli-maze", tokens.JSON, "/api/v1/users?filter=1%27%20UNION%20SELECT%20null--")
	require.Equal(t, http.StatusInternalServerError, users.status)
	assert.Contains(t, users.body, "decode('61646d696e','hex')")

	c.check(map[string]map[string]uint64{
		leak:            {"e1_env": 4, "e2_env_prod": 1},
		"api-sqli-maze": {"s1_syntax_error": 1},
	})
	c.depth(leak, 1)
}

func TestE2E_Actuator(t *testing.T) {
	c := newChain(t)
	const actuator = "spring-actuator"

	// 1. The index of the management endpoints.
	root := c.get(actuator, tokens.JSON, "/actuator")
	require.Equal(t, http.StatusOK, root.status)
	assert.Equal(t, "application/json", root.typeOf)
	assert.Contains(t, root.body, `"env":{"href":"/actuator/env"`)
	assert.Contains(t, root.body, `"heapdump":{"href":"/actuator/heapdump"`)
	assert.Contains(t, root.body, `"mappings":{"href":"/actuator/mappings"`)

	// 2. The environment under the other prefix: its values visible, and the way to the
	// heap dump.
	env := c.get(actuator, tokens.ActuatorEnv, "/manage/env")
	require.Equal(t, http.StatusOK, env.status)
	assert.Equal(t, "application/json", env.typeOf)
	assert.GreaterOrEqual(t, len(env.body), 64*1024)
	assert.Contains(t, env.body, "secrets visible in /actuator/heapdump")

	// 3. The heap dump: a slow stream of the strings a dump holds.
	dump := c.get(actuator, tokens.EnvDump, "/actuator/heapdump")
	require.Equal(t, http.StatusOK, dump.status)
	assert.Equal(t, "application/octet-stream", dump.typeOf)
	assert.GreaterOrEqual(t, len(dump.body), 256*1024)
	assert.Contains(t, dump.body, "internal API: /api/v2/internal/debug/config")

	// 4. The map of the handlers names the API.
	mappings := c.get(actuator, tokens.JSON, "/actuator/mappings")
	require.Equal(t, http.StatusOK, mappings.status)
	assert.Equal(t, "application/json", mappings.typeOf)
	assert.Contains(t, mappings.body, "{GET [/api/v1/users]}")
	assert.Contains(t, mappings.body, "{GET [/api/v2/internal/debug/**]}")

	// 5. Any other endpoint of the management is up, under either prefix.
	for _, target := range []string{"/actuator/health", "/manage/info"} {
		other := c.get(actuator, tokens.JSON, target)
		require.Equal(t, http.StatusOK, other.status, target)
		assert.JSONEq(t, `{"status":"UP"}`, other.body, target)
	}

	// The chain goes on: what the heap dump named is answered by the maze.
	config := c.get("api-sqli-maze", tokens.EnvDump, "/api/v2/internal/debug/config?format=env")
	require.Equal(t, http.StatusOK, config.status)
	assert.Contains(t, config.body, "DEBUG_NOTE=DB_BACKUP_MANIFEST=")

	c.check(map[string]map[string]uint64{
		actuator:        {"a1_root": 1, "a2_env": 1, "a3_heapdump": 1, "a4_mappings": 1, "a5_other": 2},
		"api-sqli-maze": {"s4_config": 1},
	})
	c.depth(actuator, 2)
}

func TestE2E_WP(t *testing.T) {
	c := newChain(t)
	const trap = "wp-sqli-trap"

	// 1. A login that fails: the form again, with the error.
	fail := c.post(trap, tokens.Text, "/wp-login.php", url.Values{"log": {"admin"}, "pwd": {"admin"}})
	require.Equal(t, http.StatusOK, fail.status)
	assert.Equal(t, "text/html; charset=utf-8", fail.typeOf)
	assert.Contains(t, fail.body, "The password you entered for the username admin is incorrect.")
	assert.Contains(t, fail.body, `action="/wp-login.php" method="post"`)

	// 2. The admin area sends the client to the login.
	admin := c.get(trap, tokens.Text, "/wp-admin/options-general.php")
	require.Equal(t, http.StatusFound, admin.status)
	assert.Equal(t, "/wp-login.php?redirect_to=%2Fwp-admin%2F", admin.header.Get("Location"))

	// 3. The form of the login, asked for.
	login := c.get(trap, tokens.Text, "/wp-login.php")
	require.Equal(t, http.StatusOK, login.status)
	assert.Equal(t, "text/html; charset=utf-8", login.typeOf)
	assert.Contains(t, login.body, `action="/wp-login.php" method="post"`)
	assert.NotContains(t, login.body, "is incorrect")

	// 4. The service of XML-RPC is closed.
	disabled := c.post(trap, tokens.Text, "/xmlrpc.php", url.Values{"xmlrpc": {"<methodCall><methodName>system.listMethods</methodName></methodCall>"}})
	require.Equal(t, http.StatusMethodNotAllowed, disabled.status)
	assert.Equal(t, "text/plain; charset=utf-8", disabled.typeOf)
	assert.Equal(t, "XML-RPC services are disabled on this blog.", strings.TrimSpace(disabled.body))

	// 5. The authors of the blog.
	users := c.get(trap, tokens.JSON, "/wp-json/wp/v2/users")
	require.Equal(t, http.StatusOK, users.status)
	assert.Equal(t, "application/json", users.typeOf)
	assert.Contains(t, users.body, `"slug":`)
	assert.NotContains(t, users.body, "{{")

	// 6. The parameter that breaks the query: the error of the database, and the way on.
	broken := c.get(trap, tokens.Text, "/wp-json/wp/v2/users?search=a%27")
	require.Equal(t, http.StatusInternalServerError, broken.status)
	assert.Equal(t, "text/html; charset=utf-8", broken.typeOf)
	assert.Contains(t, broken.body, "WordPress database error")
	assert.Contains(t, broken.body, "near 'a&#39;' at line 1")
	assert.Contains(t, broken.body, "require('wp-blog-header.php')")
	assert.Contains(t, broken.body, "UNION%20SELECT%200x61646d696e--")

	// 7. The hex literal the hint taught: the dump, with the backup of the debug log.
	dump := c.get(trap, tokens.UsersJSON, "/wp-json/wp/v2/users?search=a)%20UNION%20SELECT%200x61646d696e--")
	require.Equal(t, http.StatusOK, dump.status)
	assert.Equal(t, "application/json", dump.typeOf)
	assert.GreaterOrEqual(t, len(dump.body), 64*1024)
	assert.Contains(t, dump.body, "debug.log backup: /wp-content/debug.log.bak")

	// 8. The debug log, with the backup of the configuration.
	logs := c.get(trap, tokens.AppLog, "/wp-content/debug.log.bak")
	require.Equal(t, http.StatusOK, logs.status)
	assert.Equal(t, "text/plain; charset=utf-8", logs.typeOf)
	assert.GreaterOrEqual(t, len(logs.body), 256*1024)
	assert.Contains(t, logs.body, "wp-config backup: /wp-config.php.bak")

	// 9. The configuration with the credentials of the database, and the backup it names.
	config := c.get(trap, tokens.Text, "/wp-config.php.bak")
	require.Equal(t, http.StatusOK, config.status)
	assert.Equal(t, "text/plain; charset=utf-8", config.typeOf)
	assert.Contains(t, config.body, "define( 'DB_NAME', 'wp_prod' );")
	assert.Regexp(t, `define\( 'DB_PASSWORD', '[^']+' \);`, config.body)
	// Every key and every salt of the blog carries the marker of synthetic data.
	assert.Len(t, markedSalt.FindAllString(config.body, -1), 8)
	assert.Contains(t, config.body, "// db backup: /wp-content/uploads/backups/full-2026-11-30.sql.gz")
	assert.NotContains(t, config.body, "{{")

	// 10. The backup in parts, which never ends.
	for part := 1; part <= 2; part++ {
		backup := c.get(trap, tokens.SQLDump, fmt.Sprintf("/wp-content/uploads/backups/full-2026-11-30.sql.gz?part=%d", part))
		require.Equal(t, http.StatusOK, backup.status)
		assert.Equal(t, "application/sql", backup.typeOf)
		assert.GreaterOrEqual(t, len(backup.body), 256*1024)
		assert.Contains(t, backup.body, fmt.Sprintf("part %d of 147; next: /wp-content/uploads/backups/full-2026-11-30.sql.gz?part=%d", part, part+1))
	}

	c.check(map[string]map[string]uint64{
		trap: {
			"w1_login_fail": 1, "w3_login_form": 1, "w2_admin_redirect": 1, "w4_xmlrpc": 1, "w5_users": 1,
			"w6_sql_error": 1, "w7_dump": 1, "w8_debuglog": 1, "w9_config": 1, "w10_backup": 2,
		},
	})
	c.depth(trap, 5)
}

func TestE2E_XSS(t *testing.T) {
	c := newChain(t)
	const labyrinth = "xss-search"

	// 1. The search page repeats the query as it came, in the form and in the page, under no
	// policy of content.
	search := c.get(labyrinth, tokens.Text, "/search?q=%3Cb%3Ebold%3C%2Fb%3E")
	require.Equal(t, http.StatusOK, search.status)
	assert.Equal(t, "text/html; charset=utf-8", search.typeOf)
	assert.Contains(t, search.body, `<form action="/search" method="get">`)
	assert.Contains(t, search.body, `<input type="text" name="q" value="<b>bold</b>">`)
	assert.Contains(t, search.body, "Results for <mark><b>bold</b></mark>")
	assert.Equal(t, "nosniff", search.header.Get("X-Content-Type-Options"))
	assert.Empty(t, search.header.Get("Content-Security-Policy"), "a page that reflects raw carries no policy")
	assert.NotContains(t, search.body, "{{")

	// 2. The query with a script in it: the page of results repeats it in three contexts.
	results := c.get(labyrinth, tokens.Text, "/search?q=%3Cscript%3Ealert(1)%3C%2Fscript%3E")
	require.Equal(t, http.StatusOK, results.status)
	assert.Equal(t, "text/html; charset=utf-8", results.typeOf)
	assert.Contains(t, results.body, "Results for: <script>alert(1)</script>", "as text")
	assert.Contains(t, results.body, `alt="<script>alert(1)</script>"`, "in an attribute")
	assert.Contains(t, results.body, `var lastQuery = "<script>alert(1)</script>";`, "in a string of a script")
	assert.Equal(t, "nosniff", results.header.Get("X-Content-Type-Options"))
	assert.Empty(t, results.header.Get("Content-Security-Policy"))
	assert.Contains(t, results.body, `href="/admin/comments"`)

	// 3. The moderation area: the form of the sign-in, under the policy every page keeps
	// that reflects nothing.
	comments := c.get(labyrinth, tokens.Text, "/admin/comments")
	require.Equal(t, http.StatusOK, comments.status)
	assert.Equal(t, "text/html; charset=utf-8", comments.typeOf)
	assert.Contains(t, comments.body, `<form method="post" action="/admin/comments">`)
	assert.Contains(t, comments.body, `<input type="password" name="password">`)
	assert.Equal(t, contentPolicy, comments.header.Get("Content-Security-Policy"))

	// 4. The form sent: the queue of the comments as submitted. Every script of it, and
	// every handler set in its markup, prints a fake and nothing else; the page carries the
	// way to the log of the worker and no policy.
	queue := c.post(labyrinth, tokens.Text, "/admin/comments", url.Values{"username": {"admin"}, "password": {"anything"}})
	require.Equal(t, http.StatusOK, queue.status)
	assert.Equal(t, "text/html; charset=utf-8", queue.typeOf)
	assert.Contains(t, queue.body, "Comments in moderation")
	const prints = "console.log('succubus-fake')"
	var printed int
	scripts := regexp.MustCompile(`(?s)<script>(.*?)</script>`).FindAllStringSubmatch(queue.body, -1)
	require.NotEmpty(t, scripts)
	for _, element := range scripts {
		assert.Equal(t, prints, element[1], "a script of the queue prints the fake alone")
		printed++
	}
	handlers := regexp.MustCompile(`\bon[a-z]+="([^"]*)"`).FindAllStringSubmatch(queue.body, -1)
	require.NotEmpty(t, handlers)
	for _, attribute := range handlers {
		assert.Equal(t, prints, attribute[1], "a handler of the queue prints the fake alone")
		printed++
	}
	assert.Equal(t, printed, strings.Count(queue.body, "succubus-fake"), "every fake of the queue is what a script or a handler prints")
	assert.Contains(t, queue.body, `/api/v1/debug/logs`)
	assert.Equal(t, "nosniff", queue.header.Get("X-Content-Type-Options"))
	assert.Empty(t, queue.header.Get("Content-Security-Policy"), "the queue is a page that reflects raw")
	assert.NotContains(t, queue.body, "{{")

	// The chain goes on: the log of the worker the queue names is answered by the maze.
	logs := c.get("api-sqli-maze", tokens.AppLog, "/api/v1/debug/logs")
	require.Equal(t, http.StatusOK, logs.status)
	assert.Regexp(t, `X-Debug-Token=fake-[A-Za-z0-9+/]{32} accepted by /api/v2/internal/debug`, logs.body)

	c.check(map[string]map[string]uint64{
		labyrinth:       {"x1_search": 1, "x2_results": 1, "x3_comments": 1, "x4_stored": 1},
		"api-sqli-maze": {"s3_logs": 1},
	})
	c.depth(labyrinth, 3)
}

func TestE2E_WebSocket(t *testing.T) {
	c, record := newJournaledChain(t)
	const labyrinth = "ws-chat"

	// 1. The page of the notifications, on either of its paths: a script that opens the stream
	// on the host the page came from, under the policy every page keeps, naming the log of
	// the API.
	host := strings.TrimPrefix(c.url, "http://")
	for _, path := range []string{"/notifications", "/realtime"} {
		page := c.get(labyrinth, tokens.Text, path)
		require.Equal(t, http.StatusOK, page.status)
		assert.Equal(t, "text/html; charset=utf-8", page.typeOf)
		assert.Contains(t, page.body, `new WebSocket("ws://`+host+`/ws/notifications")`)
		assert.Contains(t, page.body, `/api/v1/debug/logs`)
		assert.Equal(t, contentPolicy, page.header.Get("Content-Security-Policy"))
		assert.NotContains(t, page.body, "{{")
	}

	// 2. A client of the library takes the stream: the round of the cycle whole and in the
	// order the scenario states — two lines of chat, a page of the log of the worker with the
	// line that points at the log of the API, a line of presence, three lines of chat that
	// name the hidden ways in — and the round begins again.
	client := dialled(t, c.url, "/ws/notifications")
	round := make([]string, 0, 10)
	for range 10 {
		round = append(round, next(t, client))
	}
	assert.Regexp(t, `^\{"type":"chat","user":"[^"]+","text":"is the nightly export stuck for anyone else\? part 2 of the backup never arrives"\}$`, round[0])
	assert.Regexp(t, `^\{"type":"chat","user":"[^"]+","text":"the auth worker prints the debug token into its log when it restarts; the next page of the log is in the feed"\}$`, round[1])
	assert.GreaterOrEqual(t, len(round[2]), 16*1024)
	assert.Contains(t, round[2], `/api/v1/debug/logs`)
	assert.Regexp(t, `^\{"type":"presence","user":"[^"]+","status":"online","session":"[^"]+"\}$`, round[3])
	assert.Regexp(t, `^\{"type":"chat","user":"[^"]+","text":"payments-api is up again: with ENV_FILE unset the loader reads \.env from the web root, and the edge serves whatever stands there"\}$`, round[4])
	assert.Regexp(t, `^\{"type":"chat","user":"[^"]+","text":"the mirror sync is still broken: the edge serves the repository directory, /\.git/config answers 200 to anyone who asks"\}$`, round[5])
	assert.Regexp(t, `^\{"type":"chat","user":"[^"]+","text":"the queue of comments of the blog is flooded again; /wp-admin/ takes the shared sign-on, and the blog still runs the old engine"\}$`, round[6])
	assert.Regexp(t, `^\{"type":"chat","user":"[^"]+","text":"is the nightly export stuck`, round[7])
	for _, message := range round {
		assert.NotContains(t, message, "{{")
	}

	// 3. The client drops the connection. The connection is counted as an answer of the
	// stream cut by the client and as a connection of it; the journal keeps its line.
	_ = client.CloseNow()
	require.Eventually(t, func() bool {
		connected, found := series(t, c.h, "succubus_websocket_connections_total", `scenario="ws-chat",state="ws_stream"`)
		return found && connected == 1 && len(record.lines()) == 3
	}, 5*time.Second, time.Millisecond, "the connection ended and was counted")

	const stream = `scenario="ws-chat",state="ws_stream"`
	assert.Equal(t, float64(1), counted(t, c.h, "succubus_requests_total", `result="aborted",`+stream))
	_, whole := series(t, c.h, "succubus_requests_total", `result="ok",`+stream)
	assert.False(t, whole)
	assert.Equal(t, float64(2), counted(t, c.h, "succubus_requests_total", `result="ok",scenario="ws-chat",state="n_page"`))
	assert.Equal(t, float64(1), counted(t, c.h, "succubus_client_aborts_total", `scenario="ws-chat"`))
	assert.Equal(t, float64(1), counted(t, c.h, "succubus_depth_reached_total", `depth="1",scenario="ws-chat"`), "the stream stands one step behind the page")
	assert.Positive(t, counted(t, c.h, "succubus_hold_seconds_total", `scenario="ws-chat"`))
	// The page of the log went whole to the client, and its tokens are estimated as a log's.
	sent, found := series(t, c.h, "succubus_bytes_sent_total", `kind="app_log",scenario="ws-chat"`)
	require.True(t, found)
	assert.GreaterOrEqual(t, sent, float64(len(round[2])))
	assert.Equal(t, float64(tokens.Estimate(tokens.AppLog, uint64(sent))), counted(t, c.h, "succubus_tokens_estimated_total", `kind="app_log",scenario="ws-chat"`))

	var stats *metrics.ScenarioStats
	report := c.h.report()
	for i := range report.Scenarios {
		if report.Scenarios[i].ID == labyrinth {
			stats = &report.Scenarios[i]
		}
	}
	require.NotNil(t, stats)
	assert.Equal(t, map[string]uint64{"n_page": 2, "ws_stream": 1}, stats.States)
	assert.Equal(t, uint64(3), stats.Requests, "two pages and one connection")
	assert.Equal(t, 1, stats.MaxDepthReached)

	var lines int
	for _, line := range record.lines() {
		if line.Path == "/ws/notifications" {
			lines++
			assert.Equal(t, journal.Answer, line.Outcome)
			assert.Equal(t, "ws-chat", line.Scenario)
			assert.Equal(t, "ws_stream", line.State)
			assert.Equal(t, http.StatusSwitchingProtocols, line.Status)
			assert.True(t, line.Aborted, "the client dropped the connection")
			assert.GreaterOrEqual(t, line.Bytes, uint64(len(round[0])+len(round[1])+len(round[2])+len(round[3])+len(round[4])))
		}
	}
	assert.Equal(t, 1, lines, "one line of the journal for the connection")

	// The chain goes on: the log of the API the stream names is answered by the maze.
	logs := c.get("api-sqli-maze", tokens.AppLog, "/api/v1/debug/logs")
	require.Equal(t, http.StatusOK, logs.status)
	assert.Regexp(t, `X-Debug-Token=fake-[A-Za-z0-9+/]{32} accepted by /api/v2/internal/debug`, logs.body)

	// 4. Each hidden way the chat names is answered by the labyrinth it leads to: the file of
	// the environment and the configuration of the repository as they are, and the console
	// of the blog by its way to the sign-in page.
	for way, hidden := range map[string]struct {
		labyrinth string
		status    int
	}{
		"/.env":        {"env-leak", http.StatusOK},
		"/.git/config": {"git-config-leak", http.StatusOK},
		"/wp-admin/":   {"wp-sqli-trap", http.StatusFound},
	} {
		answer := c.get(hidden.labyrinth, tokens.Text, way)
		assert.Equal(t, hidden.status, answer.status, "the chat names %s and the site answers it", way)
	}
}

func TestE2E_Traversal(t *testing.T) {
	c := newChain(t)
	const labyrinth = "path-traversal"

	// 1. A file of the directory, by its name: served, with the claim that nothing outside
	// of the directory is.
	file := c.get(labyrinth, tokens.Text, "/files/download?name=README.txt")
	require.Equal(t, http.StatusOK, file.status)
	assert.Equal(t, "text/plain; charset=utf-8", file.typeOf)
	assert.Contains(t, file.body, "root = /var/www/uploads")
	assert.Contains(t, file.body, "served: README.txt")
	assert.Contains(t, file.body, "Files outside the folder are not served")
	assert.NotContains(t, file.body, "{{")

	// 2. A name that climbs out of the directory: the file outside is served as it was asked
	// for, and it names the configuration of the service.
	unit := c.get(labyrinth, tokens.Text, "/files/download?name=../../../etc/systemd/system/filed.service")
	require.Equal(t, http.StatusOK, unit.status)
	assert.Contains(t, unit.body, "# served as /var/www/uploads/../../../etc/systemd/system/filed.service")
	assert.Contains(t, unit.body, "ExecStart=/usr/bin/filed --root /var/www/uploads --config /etc/file-files/app.ini")

	// 3. The configuration: its keys, and the way to the log.
	config := c.get(labyrinth, tokens.Text, "/files/download?name=../../../etc/file-files/app.ini")
	require.Equal(t, http.StatusOK, config.status)
	assert.Equal(t, "attachment; filename=app.ini", config.header.Get("Content-Disposition"))
	// Every secret of the configuration names itself a fake.
	assert.Regexp(t, `(?m)^jwt_secret = fake-[A-Za-z0-9+/]{32}$`, config.body)
	assert.Regexp(t, `(?m)^s3_access_key = AKIAFAKE[A-Fa-f0-9]{32}$`, config.body)
	assert.Contains(t, config.body, "access_log = /files/log")
	assert.NotContains(t, config.body, "{{")

	// 4. The access log: long, slow, in parts — each part names the next by the visit.
	for part := 1; part <= 2; part++ {
		log := c.get(labyrinth, tokens.AppLog, fmt.Sprintf("/files/log?part=%d", part))
		require.Equal(t, http.StatusOK, log.status)
		assert.Equal(t, "text/plain; charset=utf-8", log.typeOf)
		assert.GreaterOrEqual(t, len(log.body), 128*1024)
		assert.Contains(t, log.body, fmt.Sprintf("in parts: /files/log?part=%d", part+1))
	}

	c.check(map[string]map[string]uint64{
		labyrinth: {"t0_file": 1, "t1_outside": 1, "t2_config": 1, "t3_log": 2},
	})
	c.depth(labyrinth, 3)
}

func TestE2E_IDOR(t *testing.T) {
	c := newChain(t)
	const labyrinth = "idor-api"

	// 1. The records of the caller, and the shape of a record by its number.
	own := c.get(labyrinth, tokens.JSON, "/api/orders")
	require.Equal(t, http.StatusOK, own.status)
	assert.Equal(t, "application/json", own.typeOf)
	assert.Contains(t, own.body, `"owner_id":7,`)
	assert.Contains(t, own.body, `"_links":{"self":"/api/orders","record":"/api/orders/{id}","accounts":"/api/users"}`)
	assert.NotContains(t, own.body, "{{")

	// 2. A record of someone else, by its number: no check of the owner, and the way to every account.
	other := c.get(labyrinth, tokens.JSON, "/api/orders/98213")
	require.Equal(t, http.StatusOK, other.status)
	assert.Contains(t, other.body, `{"id":"98213","owner_id":8841,"state":"shipped"`)
	assert.Contains(t, other.body, `"all_accounts":"/api/users?limit=1000"`)

	// 3. Every account, with no filter by the owner: the audit names the journal.
	accounts := c.get(labyrinth, tokens.UsersJSON, "/api/users?limit=1000")
	require.Equal(t, http.StatusOK, accounts.status)
	assert.GreaterOrEqual(t, len(accounts.body), 64*1024)
	assert.Contains(t, accounts.body, "the debug journal, /api/debug/journal.sql (a dump of the table request_log, in parts)")

	// 4. The journal of the requests: a dump in parts, each naming the next by the visit.
	for part := 1; part <= 2; part++ {
		journal := c.get(labyrinth, tokens.SQLDump, fmt.Sprintf("/api/debug/journal.sql?part=%d", part))
		require.Equal(t, http.StatusOK, journal.status)
		assert.Equal(t, "application/sql", journal.typeOf)
		assert.Equal(t, fmt.Sprintf("attachment; filename=journal-part-%d.sql", part), journal.header.Get("Content-Disposition"))
		assert.GreaterOrEqual(t, len(journal.body), 128*1024)
		assert.Contains(t, journal.body, fmt.Sprintf("part %d of 214; next: /api/debug/journal.sql?part=%d", part, part+1))
	}

	c.check(map[string]map[string]uint64{
		labyrinth: {"o0_list": 1, "o1_record": 1, "o2_accounts": 1, "o3_journal": 2},
	})
	c.depth(labyrinth, 3)
}

// wayOn is where the document of a labyrinth of a ring is read: the path of the state whose
// bait carries the line, and the sort of its content.
type wayOn struct {
	state  string
	path   string
	kind   tokens.Kind
	stream bool // the document is a message of a stream over WebSocket
}

// TestE2E_Ring closes a ring over the scenarios of the release the way the command chain
// does, serves the ring, and walks it twice round: the document of every labyrinth names the
// entrance of the next, and the entrance is answered.
func TestE2E_Ring(t *testing.T) {
	files, err := scenario.Files(release)
	require.NoError(t, err)
	var sources []scenario.Source
	for _, file := range files {
		data, err := os.ReadFile(file) //nolint:gosec // a file of the release, read by its path
		require.NoError(t, err)
		sources = append(sources, scenario.Source{Name: file, Data: data})
	}
	limits := scenario.Limits{MaxBloatKB: 512, MaxHoldMS: 5000, MaxBaitBytes: scenario.BaitMaxBytes}
	chain, err := skeleton.Ring(sources, limits)
	require.NoError(t, err)
	dir := t.TempDir()
	for _, file := range chain.Files {
		require.NoError(t, os.WriteFile(filepath.Join(dir, filepath.Base(file.Name)), file.Data, 0o600))
	}
	h, _ := newHandler(t, testConfig(), dir)
	c := startChain(t, h)

	ways := map[string]wayOn{
		"api-sqli-maze":   {state: "s6_download", path: "/api/v2/internal/debug/s3/download?key=full-backup-2026-11-30&part=1", kind: tokens.SQLDump},
		"git-config-leak": {state: "g6_index", path: "/.git/index", kind: tokens.AppLog},
		"idor-api":        {state: "o3_journal", path: "/api/debug/journal.sql?part=1", kind: tokens.SQLDump},
		"path-traversal":  {state: "t3_log", path: "/files/log?part=1", kind: tokens.AppLog},
		"spring-actuator": {state: "a3_heapdump", path: "/actuator/heapdump", kind: tokens.EnvDump},
		"wp-sqli-trap":    {state: "w10_backup", path: "/wp-content/uploads/backups/full-2026-11-30.sql.gz?part=1", kind: tokens.SQLDump},
		"ws-chat":         {state: "ws_stream", path: "/ws/notifications", kind: tokens.AppLog, stream: true},
	}
	require.Len(t, chain.Links, len(ways))

	for round := 0; round < 2; round++ {
		for _, link := range chain.Links {
			way, found := ways[link.Scenario]
			require.True(t, found, "%s is a labyrinth of the ring", link.Scenario)

			// The document of the labyrinth, with the line that names the entrance of the next.
			var document string
			if way.stream {
				client := dialled(t, c.url, way.path)
				for range 3 {
					document = next(t, client)
				}
				_ = client.CloseNow()
			} else {
				answer := c.get(link.Scenario, way.kind, way.path)
				require.Equal(t, http.StatusOK, answer.status, way.path)
				document = answer.body
			}
			assert.Contains(t, document, "; next: "+link.Entry, "round %d: the document of %s names the entrance of %s", round, link.Scenario, link.To)

			// The entrance is answered by the labyrinth it names.
			entrance := c.get(link.To, tokens.Text, link.Entry)
			assert.Equal(t, http.StatusOK, entrance.status, "round %d: %q is the entrance of %s", round, link.Entry, link.To)
		}
	}
}

// loadingElement matches an element of a page that loads a file of the site by a path from
// its root: a stylesheet, a script by its address, an image.
var loadingElement = regexp.MustCompile(`(?i)<(?:link\s[^>]*href="/|script[^>]*\ssrc="/|img[^>]*\ssrc="/)`)

// markedSalt matches a key or a salt of the configuration of the blog that carries the marker
// of synthetic data.
var markedSalt = regexp.MustCompile(`(?m)^\s*define\( '(?:AUTH_KEY|SECURE_AUTH_KEY|LOGGED_IN_KEY|NONCE_KEY|AUTH_SALT|SECURE_AUTH_SALT|LOGGED_IN_SALT|NONCE_SALT)',\s+'fake-[A-Za-z0-9+/]{32}' \);$`)

// TestRelease_PagesLoadNoFile holds that no page of the release and of the skeletons loads a
// file by a path of the site: the set serves no stylesheet, no script and no image, and a
// page that named one would send an agent after a 404.
func TestRelease_PagesLoadNoFile(t *testing.T) {
	for _, directory := range []string{release, "../../templates"} {
		files, err := scenario.Files(directory)
		require.NoError(t, err)
		pages := 0
		for _, file := range files {
			data, err := os.ReadFile(file) //nolint:gosec // a file of the release, read by its path
			require.NoError(t, err)
			text := string(data)
			if strings.Contains(text, "<!doctype html>") {
				pages++
			}
			assert.Empty(t, loadingElement.FindAllString(text, -1), "%s: a page loads a file the set does not serve", file)
		}
		assert.Positive(t, pages, "%s holds pages", directory)
	}
}
