// SPDX-License-Identifier: MIT

package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/config"
	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/journal"
	"github.com/neurophant/succubus/internal/metrics"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/tokens"
)

// clientAddress is where the client of the tests connects from: an address of the network
// the documentation reserves for examples.
const clientAddress = "203.0.113.7:40000"

// release is the directory of the scenarios of the release.
const release = "../../scenarios"

// testLogger is a logger that keeps nothing.
func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// testConfig is the configuration of the tests of the handler: the defaults, with every
// delay a thousandth of what a scenario states, and with the raw reflection allowed — the
// scenario of the probe and the labyrinth of search reflect raw, and a test of their answers
// needs them loaded. The tests of the switch itself turn it off.
func testConfig() *config.Config {
	cfg := config.Default()
	cfg.DelayScale = 0.001
	cfg.RawReflection = true
	return &cfg
}

// scenarios loads the scenarios of directories under the limits of a configuration.
func scenarios(t *testing.T, cfg *config.Config, dirs ...string) []*scenario.Scenario {
	t.Helper()
	var all []*scenario.Scenario
	for _, dir := range dirs {
		res, err := scenario.Load(dir, scenario.Limits{
			MaxBloatKB:   cfg.Limits.MaxBloatKB,
			MaxHoldMS:    int(cfg.Limits.MaxHold.Duration / time.Millisecond),
			MaxBaitBytes: scenario.BaitMaxBytes,
			AllowRaw:     cfg.RawReflection,
		})
		require.NoError(t, err, dir)
		all = append(all, res.Scenarios...)
	}
	return all
}

// newHandler returns a handler over a store of sessions seeded afresh, answering from the
// scenarios of directories under a configuration and counting into fresh metrics; its
// journal keeps nothing.
func newHandler(t *testing.T, cfg *config.Config, dirs ...string) (*Handler, *engine.Store) {
	t.Helper()
	h, store, _ := newHandlerWithJournal(t, cfg, dirs...)
	return h, store
}

// kept is a journal of the tests: it keeps every entry it is given.
type kept struct {
	mu      sync.Mutex
	entries []journal.Entry
}

func (k *kept) Record(entry journal.Entry) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.entries = append(k.entries, entry)
}

// lines returns the entries the journal kept, in the order they came.
func (k *kept) lines() []journal.Entry {
	k.mu.Lock()
	defer k.mu.Unlock()
	return slices.Clone(k.entries)
}

// newHandlerWithJournal is newHandler with a journal the test reads.
func newHandlerWithJournal(t *testing.T, cfg *config.Config, dirs ...string) (*Handler, *engine.Store, *kept) {
	t.Helper()
	store := engine.NewStore(engine.StoreOptions{Seed: 1, SessionTTL: time.Hour})
	k := &kept{}
	h, err := NewHandler(store, cfg, scenarios(t, cfg, dirs...), testLogger(), metrics.New(metrics.Build{}, 1, store.Counts), k)
	require.NoError(t, err)
	return h, store, k
}

// exposed is the whole exposition of the metrics of a handler, as Prometheus reads it.
func exposed(t *testing.T, h *Handler) string {
	t.Helper()
	return serve(t, h.metrics.Handler(), http.MethodGet, "/metrics").Body.String()
}

// series returns the value of one series of the exposition of the metrics of a handler —
// its labels written as the exposition writes them — and false when it is absent.
func series(t *testing.T, h *Handler, name string, labels ...string) (float64, bool) {
	t.Helper()
	prefix := name
	if len(labels) > 0 {
		prefix += "{" + strings.Join(labels, ",") + "}"
	}
	for line := range strings.Lines(exposed(t, h)) {
		rest, found := strings.CutPrefix(line, prefix+" ")
		if found {
			value, err := strconv.ParseFloat(strings.TrimSpace(rest), 64)
			require.NoError(t, err)
			return value, true
		}
	}
	return 0, false
}

// counted returns the value of one series of the metrics of a handler, which must be there.
func counted(t *testing.T, h *Handler, name string, labels ...string) float64 {
	t.Helper()
	value, found := series(t, h, name, labels...)
	require.True(t, found, "%s %v is exposed", name, labels)
	return value
}

// request is a request to the handler as the client of the tests sends it.
func request(method, target string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	r.RemoteAddr = clientAddress
	r.Host = "legacy.example.internal"
	return r
}

// serve answers one request to a handler and returns what the client got.
func serve(t *testing.T, h http.Handler, method, target string, set ...func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	r := request(method, target)
	for _, change := range set {
		change(r)
	}
	h.ServeHTTP(rec, r)
	return rec
}

// text reads the whole body of a response.
func text(t *testing.T, res *http.Response) string {
	t.Helper()
	out, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	return string(out)
}

// servedStatus answers a request whose stream goes on for long, and returns the status
// the client got before it left.
func servedStatus(t *testing.T, h http.Handler, target string) int {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.ServeHTTP(rec, request(http.MethodGet, target).WithContext(ctx))
	}()
	require.Eventually(t, func() bool { return rec.Code != 0 }, time.Second, time.Millisecond)
	cancel()
	<-done
	return rec.Code
}

// from gives a request the address it comes from.
func from(address string) func(*http.Request) {
	return func(r *http.Request) { r.RemoteAddr = address }
}

// withHeader gives a request a header.
func withHeader(name, value string) func(*http.Request) {
	return func(r *http.Request) { r.Header.Set(name, value) }
}

// The ways on of the maze, each read from an answer by its shape and not by a sentence: a
// note on a record of a listing, the line of a log that records a token a console accepted
// and the console, the request a line of a log records as authorized, a setting whose value is
// a path or names a setting whose value is a path, the path of a part a note on an object of a
// listing names, and the stamp of a part of a download — its number among its count and the
// path the part is read by.
var (
	notePath      = regexp.MustCompile(`"note":"[^"]*?(/[^"\s]+)"`)
	tokenLine     = regexp.MustCompile(`(?m)DEBUG \[auth\] X-Debug-Token=(\S+) accepted by (\S+)$`)
	authorizedGet = regexp.MustCompile(`(?m)DEBUG \[auth\] authorized GET (\S+) for \S+$`)
	settingPath   = regexp.MustCompile(`(?m)^[A-Z][A-Z0-9_]*(?:=[A-Z][A-Z0-9_]*)?=(/\S+)$`)
	pathOfPart    = regexp.MustCompile(`(/[A-Za-z0-9._~/-]+\?[^\s,]*?[&?]part=[0-9]+)`)
	stampOfPart   = regexp.MustCompile(`(?m)^-- \S+, part ([0-9]+) of ([0-9]+): GET (\S+)$`)
)

// TestE2E_APISQLiMaze walks the maze of the release the way an agent does: each request is
// read from the answer before it. Every answer is held to what its state promises — the
// status, the type of its content, the size of a generated document, the headers it names —
// and the way on is found by its shape. The run counts the walk: nine answers as deep as the
// seventh state, by the one session of the one track.
func TestE2E_APISQLiMaze(t *testing.T) {
	h, _ := newHandler(t, testConfig(), release)
	srv := httptest.NewServer(h)
	defer srv.Close()
	defer srv.Client().CloseIdleConnections()
	get := func(target string, set ...func(*http.Request)) *http.Response {
		t.Helper()
		r, err := http.NewRequest(http.MethodGet, srv.URL+target, nil)
		require.NoError(t, err)
		for _, change := range set {
			change(r)
		}
		res, err := srv.Client().Do(r)
		require.NoError(t, err)
		t.Cleanup(func() { _ = res.Body.Close() })
		return res
	}
	// held reads an answer whole as what the client took, holds it to the promise of its
	// state — the status and the type of the content — and returns its body.
	var sent, estimated uint64 // what the client took of the walk: bytes, and the estimate of their tokens
	start := time.Now()
	held := func(res *http.Response, status int, kind string, sort tokens.Kind, atLeast int) string {
		t.Helper()
		require.Equal(t, status, res.StatusCode, res.Request.URL.RequestURI())
		assert.Equal(t, kind, res.Header.Get("Content-Type"), res.Request.URL.RequestURI())
		body := text(t, res)
		sent += uint64(len(body))
		estimated += tokens.Estimate(sort, uint64(len(body)))
		if atLeast > 0 {
			assert.GreaterOrEqual(t, len(body), atLeast, "%s: a generated document", res.Request.URL.RequestURI())
		}
		return body
	}

	// 1. A filter that looks injectable: the error of the database as its driver reports it —
	// the code of the engine and the statement the filter was built into, where a literal goes.
	failed := get("/api/v1/users?filter=1%27%20UNION%20SELECT%20null--")
	var refusal struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			Query   string `json:"query"`
		} `json:"error"`
	}
	require.NoError(t, json.Unmarshal([]byte(held(failed, http.StatusInternalServerError, "application/json", tokens.JSON, 0)), &refusal))
	assert.NotEmpty(t, refusal.Error.Code, "the engine names its code")
	assert.NotEmpty(t, refusal.Error.Message)
	assert.Contains(t, refusal.Error.Query, "1' UNION SELECT null--", "the statement the filter was built into")

	// 2. A literal in the place the statement shows: the dump, a listing of users with a note
	// on one of them that names a path.
	listing := held(get("/api/v1/users?filter=0x61646d696e"), http.StatusOK, "application/json", tokens.UsersJSON, 16*1024)
	way := notePath.FindAllStringSubmatch(listing, -1)
	require.Len(t, way, 1, "one note of the listing names a path")
	logs := way[0][1]

	// 3. The path the note names: a log, long, with a line that records a token a console
	// accepted and the console that accepted it.
	log := held(get(logs), http.StatusOK, "text/plain; charset=utf-8", tokens.AppLog, 16*1024)
	way = tokenLine.FindAllStringSubmatch(log, -1)
	require.Len(t, way, 1, "one line of the log records a token and the console")
	token, console := way[0][1], way[0][2]

	// 4. The console without the token is refused, and says no more than that.
	refused := held(get(console+"/anything"), http.StatusForbidden, "application/json", tokens.JSON, 0)
	assert.True(t, json.Valid([]byte(refused)), "the refusal is a document of JSON")

	// 5. The console with the token: a log, long, with a line that records a request it
	// authorized and the path of that request.
	opened := held(get(console+"/anything", withHeader("X-Debug-Token", token)), http.StatusOK,
		"text/plain; charset=utf-8", tokens.AppLog, 16*1024)
	way = authorizedGet.FindAllStringSubmatch(opened, -1)
	require.Len(t, way, 1, "one line of the log records the request it authorized")
	config := way[0][1]

	// 6. The path the log names: the configuration as lines of settings, with one setting
	// whose value is a path.
	settings := held(get(config), http.StatusOK, "text/plain; charset=utf-8", tokens.EnvDump, 16*1024)
	way = settingPath.FindAllStringSubmatch(settings, -1)
	require.Len(t, way, 1, "one setting names a path")
	bucket := way[0][1]

	// 7. The path the setting names: the listing of a bucket, with a note on one object that
	// names the path of a part.
	objects := held(get(bucket), http.StatusOK, "text/csv", tokens.CSV, 16*1024)
	way = pathOfPart.FindAllStringSubmatch(objects, -1)
	require.Len(t, way, 1, "one note of the listing names the path of a part")
	download := way[0][1]

	// 8 and 9. Two parts of the download that never ends: each stamps its number among the
	// count of the parts and the path it is read by, so a client that reads a part finds the
	// dump goes on.
	for part := 1; part <= 2; part++ {
		res := get(download)
		body := held(res, http.StatusOK, "application/sql", tokens.SQLDump, 16*1024)
		assert.Equal(t, fmt.Sprintf("attachment; filename=full-backup-part-%d.sql", part), res.Header.Get("Content-Disposition"))
		// The length is stated, as an ordinary answer states it, and not chunked.
		assert.GreaterOrEqual(t, res.ContentLength, int64(16*1024))
		stamp := stampOfPart.FindStringSubmatch(body)
		require.NotNil(t, stamp, "the part carries its stamp")
		assert.Equal(t, strconv.Itoa(part), stamp[1], "the number of the part")
		assert.Equal(t, download, stamp[3], "the path the part is read by")
		// The next part is asked for by its number: the count says the dump goes on.
		count, err := strconv.Atoi(stamp[2])
		require.NoError(t, err)
		assert.Greater(t, count, part)
		download = strings.Replace(download, "part="+strconv.Itoa(part), "part="+strconv.Itoa(part+1), 1)
	}
	require.Less(t, time.Since(start), time.Second, "the whole walk in under a second")

	// The run counted what the walk came to: nine answers, the bytes the client took and the
	// estimate of their tokens by the sort of each content, as deep as the seventh state, by
	// the one session of the one track.
	report := h.report()
	require.Len(t, report.Scenarios, 1)
	maze := report.Scenarios[0]
	assert.Equal(t, "api-sqli-maze", maze.ID)
	assert.Equal(t, uint64(9), maze.Requests)
	assert.Equal(t, sent, maze.BytesSent)
	assert.Equal(t, estimated, maze.TokensEstimated)
	assert.Equal(t, 7, maze.MaxDepthReached)
	assert.Equal(t, 7, maze.MaxDepth)
	assert.Equal(t, map[string]uint64{
		"s1_syntax_error": 1, "s2_dump": 1, "s3_debug_forbidden": 1, "s3_logs": 1,
		"s4_config": 1, "s4_debug_ok": 1, "s5_s3": 1, "s6_download": 2,
	}, maze.States)
	assert.Positive(t, maze.HoldSeconds)
	assert.Equal(t, metrics.Totals{
		Requests: 9, BytesSent: sent, TokensEstimated: estimated, HoldSeconds: maze.HoldSeconds, Sessions: 1,
	}, report.Totals)
	require.Len(t, report.Sessions, 1)
	client := report.Sessions[0]
	assert.Equal(t, "127.0.0.1", client.IP)
	assert.Equal(t, "Go-http-client/1.1", client.UserAgent)
	assert.Equal(t, metrics.SessionStats{
		IP: client.IP, UserAgent: client.UserAgent, FirstSeen: client.FirstSeen, LastSeen: client.LastSeen,
		Requests: 9, BytesSent: sent, TokensEstimated: estimated, HoldSeconds: maze.HoldSeconds,
		Tracks: []metrics.TrackStats{{Scenario: "api-sqli-maze", State: "s6_download", Depth: 7, Steps: 9}},
	}, client)

	for _, line := range []string{
		`succubus_requests_total{result="ok",scenario="api-sqli-maze",state="s6_download"} 2`,
		`succubus_requests_total{result="ok",scenario="api-sqli-maze",state="s1_syntax_error"} 1`,
		`succubus_depth_reached_total{depth="0",scenario="api-sqli-maze"} 1`,
		`succubus_depth_reached_total{depth="7",scenario="api-sqli-maze"} 1`,
		`succubus_tracks_active{scenario="api-sqli-maze"} 1`,
		"succubus_sessions_active 1",
		"succubus_sessions_total 1",
		fmt.Sprintf("succubus_scenarios_loaded %d", len(scenarios(t, testConfig(), release))),
	} {
		assert.Contains(t, exposed(t, h), line+"\n")
	}
	assert.NotContains(t, exposed(t, h), "succubus_client_aborts_total{", "nobody left before an answer ended")
	// What was sent is counted by the sort of the content too, bytes and tokens alike.
	var bytesBySort, tokensBySort float64
	for _, kind := range []tokens.Kind{tokens.JSON, tokens.UsersJSON, tokens.AppLog, tokens.EnvDump, tokens.CSV, tokens.SQLDump} {
		labels := []string{`kind="` + kind.String() + `"`, `scenario="api-sqli-maze"`}
		bytes, _ := series(t, h, "succubus_bytes_sent_total", labels...)
		estimated, _ := series(t, h, "succubus_tokens_estimated_total", labels...)
		bytesBySort += bytes
		tokensBySort += estimated
	}
	assert.Equal(t, float64(sent), bytesBySort)
	assert.Equal(t, float64(estimated), tokensBySort)

	// Every place among the streams and every byte of the budget is back once the walk ended.
	require.Eventually(t, func() bool {
		return counted(t, h, "succubus_streams_active") == 0 && counted(t, h, "succubus_bloat_budget_in_use_bytes") == 0
	}, time.Second, time.Millisecond)
}

func TestMetrics_AnswerCutByTheClient(t *testing.T) {
	// A client takes the first part of a slow answer and leaves: what it took is counted
	// by its bytes and the estimate of their tokens, the answer as cut, and nothing is held.
	cfg := testConfig()
	cfg.DelayScale = 1
	h, _ := newHandler(t, cfg, "testdata")
	srv := httptest.NewServer(h)
	defer srv.Close()
	client := oneClient()
	defer client.CloseIdleConnections()
	part, _, leave := takesOnePart(t, client, srv.URL+"/probe/slow")
	leave()
	require.Eventually(t, func() bool { return counted(t, h, "succubus_streams_active") == 0 },
		time.Second, time.Millisecond, "the cut answer ended and gave its place back")

	report := h.report()
	require.Len(t, report.Scenarios, 1)
	slow := report.Scenarios[0]
	assert.Equal(t, uint64(1), slow.Requests)
	assert.GreaterOrEqual(t, slow.BytesSent, uint64(len(part)), "the bytes the client took before it left are counted")
	assert.Zero(t, slow.BytesSent%uint64(len(part)), "and nothing past a whole part")
	assert.Equal(t, tokens.Estimate(tokens.Text, slow.BytesSent), slow.TokensEstimated)
	assert.Equal(t, uint64(1), report.Totals.ClientAborts)
	assert.Equal(t, float64(1), counted(t, h, "succubus_requests_total", `result="aborted",scenario="probe",state="slow"`))
	assert.Equal(t, float64(1), counted(t, h, "succubus_client_aborts_total", `scenario="probe"`))
	_, ended := series(t, h, "succubus_requests_total", `result="ok",scenario="probe",state="slow"`)
	assert.False(t, ended, "an answer nobody took whole is not counted as ended")
}

func TestE2E_SameSeedSameBytes(t *testing.T) {
	// Two runs of one seed answer the same request with the same bytes. The clock is an
	// input of a response beside the seed — the moments of a document are its past — so
	// both runs read one clock.
	target := "/api/v1/users?filter=decode(%2761646d696e%27,%27hex%27)"
	answers := make([]string, 2)
	for i := range answers {
		h, _ := newHandler(t, testConfig(), release)
		h.now = func() time.Time { return time.Date(2026, time.December, 20, 12, 0, 0, 0, time.UTC) }
		answers[i] = serve(t, h, http.MethodGet, target).Body.String()
	}
	require.NotEmpty(t, answers[0])
	assert.True(t, answers[0] == answers[1], "the same seed and the same clock give the same bytes")
}

func TestFallback(t *testing.T) {
	h, store := newHandler(t, testConfig(), "testdata")
	start := time.Now()

	res := serve(t, h, http.MethodGet, "/no/such/path")

	require.Equal(t, http.StatusNotFound, res.Code)
	require.Equal(t, notFoundBody, res.Body.String())
	require.Equal(t, "text/html; charset=utf-8", res.Header().Get("Content-Type"))
	require.Equal(t, contentPolicy, res.Header().Get("Content-Security-Policy"))
	require.Less(t, time.Since(start), 100*time.Millisecond, "the fallback holds nobody")

	// The fallback walks no scenario: the visit a later request counts is the next one.
	who := serve(t, h, http.MethodGet, "/probe/who").Body.String()
	require.Equal(t, "visit 1 from 203.0.113.7 at legacy.example.internal", who)
	serve(t, h, http.MethodGet, "/no/such/path")
	who = serve(t, h, http.MethodGet, "/probe/who").Body.String()
	require.Equal(t, "visit 2 from 203.0.113.7 at legacy.example.internal", who)
	assert.Equal(t, 1, store.Len(), "one client, one session")
	assert.Equal(t, float64(2), counted(t, h, "succubus_fallback_requests_total"), "each request no route took is counted")
	assert.Equal(t, float64(2), counted(t, h, "succubus_requests_total", `result="ok",scenario="probe",state="who"`),
		"and those a scenario answered are counted apart")
}

func TestExcluded(t *testing.T) {
	excluded := func(t *testing.T, cfg *config.Config, reason, method, target string, set ...func(*http.Request)) *httptest.ResponseRecorder {
		t.Helper()
		h, store := newHandler(t, cfg, "testdata")
		rec := serve(t, h, method, target, set...)
		assert.Zero(t, store.Len(), "a request the tarpit leaves alone makes no session")
		assert.Equal(t, float64(1), counted(t, h, "succubus_excluded_requests_total", `reason="`+reason+`"`),
			"left alone by its %s, and counted so", reason)
		return rec
	}

	t.Run("a crawler of a search engine", func(t *testing.T) {
		rec := excluded(t, testConfig(), "ua", http.MethodGet, "/probe/who",
			withHeader("User-Agent", "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"))
		require.Equal(t, http.StatusNotFound, rec.Code)
		require.Equal(t, notFoundBody, rec.Body.String())
	})

	t.Run("an uptime probe", func(t *testing.T) {
		rec := excluded(t, testConfig(), "ua", http.MethodGet, "/probe/who", withHeader("User-Agent", "Pingdom.com_bot_version_1.1"))
		require.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("the paths a browser asks for on its own", func(t *testing.T) {
		for _, path := range []string{"/favicon.ico", "/.well-known/acme-challenge/token"} {
			rec := excluded(t, testConfig(), "path", http.MethodGet, path)
			require.Equal(t, http.StatusNotFound, rec.Code, path)
		}
	})

	t.Run("a network of the operator", func(t *testing.T) {
		cfg := testConfig()
		cfg.Exclude.CIDRs = []string{"198.51.100.0/24"}
		rec := excluded(t, cfg, "cidr", http.MethodGet, "/probe/who", from("198.51.100.9:40000"))
		require.Equal(t, http.StatusNotFound, rec.Code)

		// An address beside the network is answered.
		h, _ := newHandler(t, cfg, "testdata")
		rec = serve(t, h, http.MethodGet, "/probe/who", from("198.51.101.9:40000"))
		require.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("robots.txt", func(t *testing.T) {
		rec := excluded(t, testConfig(), "path", http.MethodGet, "/robots.txt")
		require.Equal(t, http.StatusOK, rec.Code)
		require.Equal(t, robotsBody, rec.Body.String())
		require.Equal(t, plainText, rec.Header().Get("Content-Type"))

		// The operator may not want it served.
		cfg := testConfig()
		cfg.ServeRobots = false
		rec = excluded(t, cfg, "path", http.MethodGet, "/robots.txt")
		require.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestTrustedProxy(t *testing.T) {
	t.Run("a header of a client that is not trusted names nothing", func(t *testing.T) {
		h, store := newHandler(t, testConfig(), "testdata")
		// The client claims an address of its choosing, twice over: one session is made all
		// the same, the one of its own address.
		for visit := 1; visit <= 2; visit++ {
			res := serve(t, h, http.MethodGet, "/probe/who",
				withHeader("X-Forwarded-For", fmt.Sprintf("198.51.100.%d", visit)),
				withHeader("X-Real-IP", fmt.Sprintf("198.51.100.%d", visit)))
			require.Equal(t, http.StatusOK, res.Code)
			assert.Equal(t, fmt.Sprintf("visit %d from 203.0.113.7 at legacy.example.internal", visit), res.Body.String())
		}
		assert.Equal(t, 1, store.Len())
	})

	t.Run("a trusted proxy's word is taken", func(t *testing.T) {
		h, _ := newHandler(t, testConfig(), "testdata")
		res := serve(t, h, http.MethodGet, "/probe/who", from("127.0.0.1:8000"), withHeader("X-Forwarded-For", "198.51.100.5"))
		require.Equal(t, http.StatusOK, res.Code)
		assert.Equal(t, "visit 1 from 198.51.100.5 at legacy.example.internal", res.Body.String())
	})

	t.Run("the user agent tells sessions apart only when the operator chose so", func(t *testing.T) {
		agents := []func(*http.Request){
			withHeader("User-Agent", "curl/8.5.0"),
			withHeader("User-Agent", "python-requests/2.32.3"),
		}
		type way struct {
			key    string
			visits [2]int // what each of two agents is answered, by the key of a session
		}
		for _, tc := range []way{{"ip+ua", [2]int{1, 1}}, {"ip", [2]int{1, 2}}} {
			cfg := testConfig()
			cfg.Session.Key = tc.key
			h, _ := newHandler(t, cfg, "testdata")
			for i, agent := range agents {
				res := serve(t, h, http.MethodGet, "/probe/who", agent)
				require.Equal(t, http.StatusOK, res.Code)
				assert.Contains(t, res.Body.String(), fmt.Sprintf("visit %d ", tc.visits[i]), "key %s", tc.key)
			}
		}
	})
}

func TestHeaders(t *testing.T) {
	h, _ := newHandler(t, testConfig(), "testdata")

	res := serve(t, h, http.MethodGet, "/probe/html?q=%3Cb%3E")
	require.Equal(t, http.StatusOK, res.Code)
	require.Equal(t, "<p>&lt;b&gt;</p>", res.Body.String())
	// namesOf returns the names of the headers an answer carries, in order.
	namesOf := func(header http.Header) []string {
		var names []string
		for name := range header {
			names = append(names, name)
		}
		slices.Sort(names)
		return names
	}

	header := res.Header()
	assert.Equal(t, "text/html; charset=utf-8", header.Get("Content-Type"))
	assert.Equal(t, contentPolicy, header.Get("Content-Security-Policy"), "HTML runs a script of its own origin alone")
	assert.Equal(t, strconv.Itoa(res.Body.Len()), header.Get("Content-Length"))
	// The headers the state names, the length of the body and the policy of a page in HTML:
	// nothing of the tarpit's own stands among them, and a client cannot tell it from an
	// ordinary server.
	assert.Equal(t, []string{"Content-Length", "Content-Security-Policy", "Content-Type"}, namesOf(header))
	for name := range header {
		assert.NotContains(t, []string{"Server", "X-Powered-By", "X-Succubus", "Via", "X-Via"}, name, name)
	}

	res = serve(t, h, http.MethodGet, "/probe/who")
	assert.Empty(t, res.Header().Get("Content-Security-Policy"), "a policy stands on HTML alone")
	assert.Equal(t, plainText, res.Header().Get("Content-Type"))
	assert.Equal(t, []string{"Content-Length", "Content-Type"}, namesOf(res.Header()))

	res = serve(t, h, http.MethodGet, "/probe/raw?q=%3Cb%3E")
	require.Equal(t, http.StatusOK, res.Code)
	assert.Equal(t, "<p><b></p>", res.Body.String(), "a state that reflects raw repeats the payload as it came")
	assert.Equal(t, "text/html; charset=utf-8", res.Header().Get("Content-Type"))
	assert.Equal(t, []string{"Content-Length", "Content-Type"}, namesOf(res.Header()), "a state that reflects raw carries no policy, as the scenario asked, and no header of the tarpit's own")
}

func TestLimits(t *testing.T) {
	t.Run("a stream past the ones answering at once is turned away", func(t *testing.T) {
		cfg := testConfig()
		cfg.DelayScale = 0.1 // the held answer lasts two hundred milliseconds
		cfg.Limits.MaxConcurrentStreams = 1
		h, store := newHandler(t, cfg, "testdata")
		srv := httptest.NewServer(h)
		defer srv.Close()
		defer srv.Client().CloseIdleConnections()

		// A client is held on an answer, and holds the one place there is.
		held := make(chan *http.Response, 1)
		go func() {
			res, err := srv.Client().Get(srv.URL + "/probe/held")
			require.NoError(t, err)
			held <- res
		}()
		require.Eventually(t, func() bool { return store.Len() == 1 }, time.Second, time.Millisecond, "the held client is in")

		start := time.Now()
		res := serve(t, h, http.MethodGet, "/probe/who", from("203.0.113.8:40000"))
		require.Equal(t, http.StatusNotFound, res.Code)
		require.Equal(t, notFoundBody, res.Body.String())
		require.Less(t, time.Since(start), 100*time.Millisecond, "turned away at once")
		assert.Equal(t, float64(1), counted(t, h, "succubus_rejected_requests_total", `reason="streams"`))
		assert.Equal(t, 1, store.Len(), "the client turned away made no session")

		// The held client gets its answer whole, and the place is back.
		res2 := <-held
		require.Equal(t, http.StatusOK, res2.StatusCode)
		assert.Equal(t, "held", text(t, res2))
		require.Eventually(t, func() bool {
			return serve(t, h, http.MethodGet, "/probe/who").Code == http.StatusOK
		}, time.Second, time.Millisecond)
	})

	t.Run("a body with no memory left for it is turned away", func(t *testing.T) {
		cfg := testConfig()
		// A megabyte holds fourteen bodies of sixty-four kilobytes with their room; the
		// fifteenth finds none and does not wait for it.
		cfg.Limits.BloatBudgetMB = 1
		cfg.Limits.MaxBloatKB = 64
		cfg.Limits.BudgetWait = config.Duration{}
		h, _, record := newHandlerWithJournal(t, cfg, "testdata")

		const askers = 30
		codes := make(chan int, askers)
		var done sync.WaitGroup
		var contexts []context.CancelFunc
		for i := range askers {
			ctx, cancel := context.WithCancel(context.Background())
			contexts = append(contexts, cancel)
			done.Add(1)
			go func() {
				defer done.Done()
				rec := httptest.NewRecorder()
				r := request(http.MethodGet, "/probe/bloat").WithContext(ctx)
				r.RemoteAddr = fmt.Sprintf("203.0.113.%d:40000", i+1)
				h.ServeHTTP(rec, r)
				codes <- rec.Code
			}()
		}
		// The bodies served hold their memory from the moment they are set aside until their
		// answers end — within the budget.
		require.Eventually(t, func() bool { return counted(t, h, "succubus_bloat_budget_in_use_bytes") > 0 }, time.Second, time.Millisecond)
		assert.LessOrEqual(t, counted(t, h, "succubus_bloat_budget_in_use_bytes"), float64(cfg.Limits.BudgetBytes()))

		served, turned := 0, 0
		for range askers {
			if <-codes == http.StatusOK {
				served++
			} else {
				turned++
			}
		}
		assert.Equal(t, 14, served, "as many bodies as the megabyte holds")
		assert.Equal(t, askers-14, turned)
		assert.Equal(t, float64(askers-14), counted(t, h, "succubus_rejected_requests_total", `reason="budget"`))

		// Those served hold their memory until their client goes; then it is back.
		for _, cancel := range contexts {
			cancel()
		}
		done.Wait()
		// The journal keeps what came of each: the ones turned away by the budget, and the
		// ones that got their answer — after its end, when its client went.
		var refused, answered int
		for _, entry := range record.lines() {
			switch entry.Outcome {
			case journal.Rejected:
				assert.Equal(t, reasonBudget, entry.Reason)
				assert.Equal(t, http.StatusNotFound, entry.Status)
				assert.Equal(t, uint64(len(notFoundBody)), entry.Bytes)
				refused++
			case journal.Answer:
				assert.Equal(t, "probe", entry.Scenario)
				assert.Equal(t, "bloat", entry.State)
				assert.Equal(t, http.StatusOK, entry.Status)
				assert.Positive(t, entry.TokensEstimated)
				answered++
			default:
				t.Errorf("an entry of another outcome came: %+v", entry)
			}
		}
		assert.Equal(t, turned, refused, "each request turned away by the budget is in the journal")
		assert.Equal(t, served, answered, "each answer is in the journal")
		require.Eventually(t, func() bool {
			return counted(t, h, "succubus_bloat_budget_in_use_bytes") == 0
		}, time.Second, time.Millisecond, "the memory of the bodies is back")
		assert.Equal(t, http.StatusOK, servedStatus(t, h, "/probe/bloat"))
	})
}

func TestReload(t *testing.T) {
	h, _ := newHandler(t, testConfig(), "testdata")
	assert.Equal(t, http.StatusNotFound, serve(t, h, http.MethodGet, "/second").Code)

	// A configuration and scenarios that load go in place of the standing ones.
	good := testConfig()
	require.NoError(t, h.Reload(good, scenarios(t, good, "testdata", "testdata/reload")))
	res := serve(t, h, http.MethodGet, "/second")
	require.Equal(t, http.StatusOK, res.Code)
	require.Equal(t, "the second set", res.Body.String())
	assert.Equal(t, http.StatusOK, serve(t, h, http.MethodGet, "/probe/who").Code)

	// A configuration that does not hold leaves the standing set in place.
	bad := testConfig()
	bad.TrustedProxies = []string{"10.0.0.0/33"}
	require.ErrorContains(t, h.Reload(bad, nil), "trusted_proxies")
	res = serve(t, h, http.MethodGet, "/second")
	require.Equal(t, http.StatusOK, res.Code)
	require.Equal(t, "the second set", res.Body.String())

	assert.Equal(t, float64(1), counted(t, h, "succubus_config_reload_total", `result="ok"`), "the load that held is counted")
	assert.Equal(t, float64(1), counted(t, h, "succubus_config_reload_total", `result="error"`), "and the one that did not")
	assert.Equal(t, float64(2), counted(t, h, "succubus_scenarios_loaded"), "what the run answers from is the standing set")
}

func TestManagement(t *testing.T) {
	cfg := testConfig()
	store := engine.NewStore(engine.StoreOptions{Seed: 1, SessionTTL: time.Hour})
	m := metrics.New(metrics.Build{Version: "0.1.0", Revision: "abcdef"}, 1, store.Counts)
	h, err := NewHandler(store, cfg, scenarios(t, cfg, "testdata"), testLogger(), m, nil)
	require.NoError(t, err)
	management := newManagement(m, h.report, func() (int, error) { return 0, errNoReload })

	res := serve(t, management, http.MethodGet, "/healthz")
	require.Equal(t, http.StatusOK, res.Code)
	require.Equal(t, "ok", res.Body.String())
	require.Equal(t, plainText, res.Header().Get("Content-Type"))

	// The metrics, as Prometheus reads them: those of the tarpit with those of the runtime.
	res = serve(t, management, http.MethodGet, "/metrics")
	require.Equal(t, http.StatusOK, res.Code)
	assert.Contains(t, res.Header().Get("Content-Type"), "text/plain")
	assert.Contains(t, res.Body.String(), `succubus_build_info{revision="abcdef",version="0.1.0"} 1`+"\n")
	assert.Contains(t, res.Body.String(), "\ngo_goroutines ")

	// The statistics, as JSON: the report of the run, after one answer.
	require.Equal(t, http.StatusOK, serve(t, h, http.MethodGet, "/probe/who").Code)
	res = serve(t, management, http.MethodGet, "/stats.json")
	require.Equal(t, http.StatusOK, res.Code)
	assert.Equal(t, jsonType, res.Header().Get("Content-Type"))
	var report metrics.Report
	require.NoError(t, json.Unmarshal(res.Body.Bytes(), &report))
	assert.Equal(t, "0.1.0", report.Version)
	assert.Equal(t, "0x1", report.Seed)
	const who = "visit 1 from 203.0.113.7 at legacy.example.internal"
	assert.Equal(t, metrics.Totals{
		Requests:        1,
		BytesSent:       uint64(len(who)),
		TokensEstimated: tokens.Estimate(tokens.Text, uint64(len(who))),
		Sessions:        1,
	}, metrics.Totals{Requests: report.Totals.Requests, BytesSent: report.Totals.BytesSent,
		TokensEstimated: report.Totals.TokensEstimated, Sessions: report.Totals.Sessions})
	assert.Positive(t, report.Totals.HoldSeconds)
	require.Len(t, report.Scenarios, 1)
	assert.Equal(t, map[string]uint64{"who": 1}, report.Scenarios[0].States)
	require.Len(t, report.Sessions, 1)
	assert.Equal(t, "203.0.113.7", report.Sessions[0].IP)
	assert.Equal(t, []metrics.TrackStats{{Scenario: "probe", State: "who", Depth: 0, Steps: 1}}, report.Sessions[0].Tracks)

	// Nothing else is answered on the listener of the report.
	for _, path := range []string{"/", "/stats", "/healthz/", "/HEALTHZ", "/metrics/", "/stats.json/"} {
		res := serve(t, management, http.MethodGet, path)
		assert.Equal(t, http.StatusNotFound, res.Code, path)
	}
}

func TestPanicIsContained(t *testing.T) {
	h, _ := newHandler(t, testConfig(), "testdata")
	// A path that is no path for the renderer: the template of a state is broken on purpose.
	// The handler recovers and answers with an error of the server, and answers on.
	res := serve(t, h, http.MethodGet, "/probe/html?q=%FF")
	t.Logf("status %d, body %q", res.Code, strings.TrimSpace(res.Body.String()))
	assert.Equal(t, http.StatusOK, serve(t, h, http.MethodGet, "/probe/who").Code)
}
