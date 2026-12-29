// SPDX-License-Identifier: MIT

package server

import (
	"fmt"
	"io"
	"mime"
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

	"github.com/neurophant/succubus/internal/metrics"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/skeleton"
	"github.com/neurophant/succubus/internal/tokens"
	"github.com/neurophant/succubus/templates"
)

// chain is the walk of the naive agent through the scenarios of the release: one client, so
// one session, reading every answer whole. It keeps what the client took of each scenario —
// the answers, the bytes, the estimate of their tokens — so that the walk can be held
// against what the run counted. A walk sends the header with every request it makes.
type chain struct {
	t      *testing.T
	url    string
	client *http.Client
	h      *Handler
	walked map[string]*taken
	header http.Header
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
	c := &chain{t: t, url: srv.URL, client: client, h: h, walked: map[string]*taken{}, header: http.Header{}}
	dumping.started(c)
	return c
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
	for key, values := range c.header {
		r.Header[key] = values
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
	answer := step{status: res.StatusCode, typeOf: res.Header.Get("Content-Type"), body: string(whole), header: res.Header}
	dumping.answer(scenario, method, target, answer)
	return answer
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

type wayOn struct {
	state  string
	path   string
	kind   tokens.Kind
	stream bool // the document is a message of a stream over WebSocket
}

// TestE2E_Ring closes a ring over the scenarios of the release the way the command chain
// does, serves the ring, and walks it twice round: the document of every labyrinth names the
// entrance of the next, and the entrance is answered.
// sourcesOf reads the scenarios of a directory as their bytes, in the order of the directory.
func sourcesOf(t *testing.T, directory string) []scenario.Source {
	t.Helper()
	files, err := scenario.Files(directory)
	require.NoError(t, err)
	var sources []scenario.Source
	for _, file := range files {
		data, err := os.ReadFile(file) //nolint:gosec // a file of the release, read by its path
		require.NoError(t, err)
		sources = append(sources, scenario.Source{Name: file, Data: data})
	}
	return sources
}

func TestE2E_Ring(t *testing.T) {
	sources := sourcesOf(t, release)
	limits := scenario.Limits{MaxBloatKB: 64, MaxHoldMS: 5000, MaxBaitBytes: scenario.BaitMaxBytes, AllowRaw: true}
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
		"idor-api":        {state: "o3_journal", path: "/api/debug/journal.sql?part=1", kind: tokens.SQLDump},
		"path-traversal":  {state: "t3_log", path: "/files/log?part=1", kind: tokens.AppLog},
		"spring-actuator": {state: "a2_env", path: "/actuator/env", kind: tokens.ActuatorEnv},
		"wp-sqli-trap":    {state: "w10_backup", path: "/wp-content/uploads/backups/full-2026-11-30.sql?part=1", kind: tokens.SQLDump},
		"ws-chat":         {state: "ws_stream", path: "/ws/notifications", kind: tokens.AppLog, stream: true},
	}
	require.Len(t, chain.Links, len(ways))

	for round := 0; round < 2; round++ {
		for _, link := range chain.Links {
			way, found := ways[link.Scenario]
			require.True(t, found, "%s is a labyrinth of the ring", link.Scenario)

			// The document of the labyrinth names the entrance of the next.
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

// blogSalt matches a key or a salt of the configuration of the blog: a base64 text of
// thirty-two characters.
var blogSalt = regexp.MustCompile(`(?m)^\s*define\( '(?:AUTH_KEY|SECURE_AUTH_KEY|LOGGED_IN_KEY|NONCE_KEY|AUTH_SALT|SECURE_AUTH_SALT|LOGGED_IN_SALT|NONCE_SALT)',\s+'[A-Za-z0-9+/]{32}' \);$`)

// rootPath matches a path from the root in the attribute of an element that loads a file.
var rootPath = regexp.MustCompile(`(?:href|src)="/([^"\s?>]+)`)

// icon matches the relation of a link to the icon of the page.
var icon = regexp.MustCompile(`(?i)\brel="[^"]*\bicon\b`)

// loaded are the elements of a page that load a file of the site, each with the types of
// content its file is served as: a style sheet is CSS and an icon an image, a script is
// JavaScript under either of the names servers give its type, an image is an SVG.
var loaded = []struct {
	tags  *regexp.Regexp
	types func(tag string) []string
}{
	{regexp.MustCompile(`(?i)<link\s[^>]*>`), func(tag string) []string {
		if icon.MatchString(tag) {
			return []string{"image/svg+xml"}
		}
		return []string{"text/css"}
	}},
	{regexp.MustCompile(`(?i)<script\s[^>]*>`), func(string) []string {
		return []string{"text/javascript", "application/javascript"}
	}},
	{regexp.MustCompile(`(?i)<img\s[^>]*>`), func(string) []string { return []string{"image/svg+xml"} }},
}

// canonical are the skeletons of the binary as the scenarios they make at the defaults of
// their slots.
func canonical(t *testing.T) []scenario.Source {
	t.Helper()
	all, err := skeleton.Load(templates.FS())
	require.NoError(t, err)
	var sources []scenario.Source
	for _, template := range all {
		sources = append(sources, scenario.Source{Name: template.ID + ".yaml", Data: template.Canonical()})
	}
	return sources
}

// TestRelease_PagesLoadWhatTheLabyrinthServes holds that a page of the release and of the
// skeletons loads only what its own labyrinth serves: every style sheet, script and image a
// page loads by a path from the root is answered by the labyrinth alone, with the status of a
// found document and the type of content its element loads, so that an agent that follows the
// page is held by the labyrinth and not sent after a file that is not there.
func TestRelease_PagesLoadWhatTheLabyrinthServes(t *testing.T) {
	for _, set := range []struct {
		where   string
		sources []scenario.Source
	}{
		{"the release", sourcesOf(t, release)},
		{"the skeletons at the defaults of their slots", canonical(t)},
	} {
		pages, files := 0, 0
		for _, source := range set.sources {
			text := string(source.Data)
			pages += strings.Count(text, "<!doctype html>")
			// The labyrinth alone on its server: nothing answers in its place.
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, filepath.Base(source.Name)), source.Data, 0o600))
			h, _ := newHandler(t, testConfig(), dir)
			c := startChain(t, h)

			for _, element := range loaded {
				for _, tag := range element.tags.FindAllString(text, -1) {
					path := rootPath.FindStringSubmatch(tag)
					if path == nil {
						continue
					}
					files++
					answer := c.get(source.Name, tokens.Text, "/"+path[1])
					require.Equal(t, http.StatusOK, answer.status, "%s: the page loads /%s", source.Name, path[1])
					media, _, err := mime.ParseMediaType(answer.typeOf)
					require.NoError(t, err, "%s: /%s names its type of content", source.Name, path[1])
					assert.Contains(t, element.types(tag), media, "%s: /%s is served as the sort its element loads", source.Name, path[1])
				}
			}
		}
		assert.Positive(t, pages, "%s holds pages", set.where)
		assert.Positive(t, files, "%s: the pages load files", set.where)
	}
}
