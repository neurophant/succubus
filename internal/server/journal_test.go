// SPDX-License-Identifier: MIT

package server

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/journal"
	"github.com/neurophant/succubus/internal/metrics"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/tarpit"
	"github.com/neurophant/succubus/internal/tokens"
)

// agent is the user agent of the client of the tests of the journal.
const agent = "curl/8.5"

// client is a client of the tests of the journal: its address as the listener gives it and
// its user agent.
type client struct {
	address string
	agent   string
}

// theClient is the client the tests of the handler send.
var theClient = client{address: clientAddress, agent: agent}

// sent is the line of a request as it is begun: what the request says of itself, the client
// it comes from, the session it opens and the headers it carries, in the order the journal
// keeps them.
func (c client) sent(method, target string, headers ...[2]string) journal.Entry {
	parsed := httptest.NewRequest(method, target, nil).URL
	addr, err := netip.ParseAddrPort(c.address)
	if err != nil {
		return journal.Entry{}
	}
	listed := [][2]string(headers)
	if listed == nil {
		listed = [][2]string{}
	}
	return journal.Entry{
		Method: method, Path: parsed.Path, Query: parsed.RawQuery, HTTPVersion: "HTTP/1.1", Host: "legacy.example.internal",
		IP: addr.Addr().String(), RemoteAddr: c.address, ClientPort: int(addr.Port()), //nolint:gosec // a port of sixteen bits is below the range of int on every platform
		Headers: listed, Session: engine.Key(addr.Addr().String(), c.agent, true),
	}
}

// asked is an entry of the journal without the moments and the spans of time the test does
// not fix: when the request arrived, how long the answer held and how long the request took.
func asked(entry journal.Entry) journal.Entry {
	entry.At, entry.HoldMS, entry.DurationMS = time.Time{}, 0, 0
	return entry
}

// arrived checks that the moment of an entry is the arrival of its request, in UTC.
func arrived(t *testing.T, entry journal.Entry, before, after time.Time) {
	t.Helper()
	assert.Equal(t, time.UTC, entry.At.Location())
	assert.False(t, entry.At.Before(before.UTC()) || entry.At.After(after.UTC()), "the moment the request arrived: %s", entry.At)
}

// adding gives a request one more value of a header.
func adding(name, value string) func(*http.Request) {
	return func(r *http.Request) { r.Header.Add(name, value) }
}

// carrying gives a request a body and the length the client states for it.
func carrying(body string) func(*http.Request) {
	return func(r *http.Request) {
		r.Body = io.NopCloser(strings.NewReader(body))
		r.ContentLength = int64(len(body))
	}
}

// tapped is a body that counts how many times it was read.
type tapped struct{ reads int }

func (b *tapped) Read([]byte) (int, error) {
	b.reads++
	return 0, io.EOF
}

// steps is a scenario of two states: the first answers every request to its path, and the
// request that carries the query moves to the second, one transition deep.
const steps = `id: steps
name: "Two states deep"
routes:
  - when: { path: /steps/a }
    goto: a
states:
  a:
    body: "a"
    next:
      - when: { query_regex: go=1 }
        goto: b
  b:
    body: "b"
`

func TestJournal(t *testing.T) {
	t.Run("an answer of a scenario", func(t *testing.T) {
		h, _, record := newHandlerWithJournal(t, testConfig(), "testdata")
		before := time.Now()
		res := serve(t, h, http.MethodGet, "/probe/who?x=1&y=%20two", withHeader("User-Agent", agent))
		after := time.Now()
		const who = "visit 1 from 203.0.113.7 at legacy.example.internal"
		require.Equal(t, who, res.Body.String())

		lines := record.lines()
		require.Len(t, lines, 1)
		arrived(t, lines[0], before, after)
		assert.GreaterOrEqual(t, lines[0].DurationMS, lines[0].HoldMS, "the request took at least as long as the answer held")
		want := theClient.sent(http.MethodGet, "/probe/who?x=1&y=%20two", [2]string{"User-Agent", agent})
		want.Payload = "1" // the value of the first parameter of the query
		want.Outcome, want.Scenario, want.State = journal.Answer, "probe", "who"
		want.Status, want.Bytes = http.StatusOK, uint64(len(who))
		want.TokensEstimated = tokens.Estimate(tokens.Text, want.Bytes)
		assert.Equal(t, want, asked(lines[0]))
	})

	t.Run("a state one transition deep", func(t *testing.T) {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "steps.yaml"), []byte(steps), 0o600))
		h, _, record := newHandlerWithJournal(t, testConfig(), dir)

		require.Equal(t, "a", serve(t, h, http.MethodGet, "/steps/a").Body.String())
		require.Equal(t, "b", serve(t, h, http.MethodGet, "/steps/a?go=1").Body.String())
		lines := record.lines()
		require.Len(t, lines, 2)
		assert.Equal(t, journal.Answer, lines[1].Outcome)
		assert.Equal(t, "steps", lines[1].Scenario)
		assert.Equal(t, "b", lines[1].State)
		assert.Equal(t, 1, lines[1].Depth, "the depth of the state that answered")
		assert.Equal(t, 0, lines[0].Depth)
	})

	t.Run("the fallback", func(t *testing.T) {
		h, _, record := newHandlerWithJournal(t, testConfig(), "testdata")
		before := time.Now()
		serve(t, h, http.MethodPost, "/no/such/path", withHeader("User-Agent", agent))
		lines := record.lines()
		require.Len(t, lines, 1)
		arrived(t, lines[0], before, time.Now())
		want := theClient.sent(http.MethodPost, "/no/such/path", [2]string{"User-Agent", agent})
		want.Payload = "path" // the last segment of the path, the query being empty
		want.Outcome, want.Status, want.Bytes = journal.Fallback, http.StatusNotFound, uint64(len(notFoundBody))
		assert.Equal(t, want, asked(lines[0]))
	})

	t.Run("a request left alone", func(t *testing.T) {
		cfg := testConfig()
		cfg.Exclude.CIDRs = []string{"198.51.100.0/24"}
		h, _, record := newHandlerWithJournal(t, cfg, "testdata")
		const crawler = "Mozilla/5.0 (compatible; Googlebot/2.1)"
		elsewhere := client{address: "198.51.100.9:40000", agent: agent}

		serve(t, h, http.MethodGet, "/favicon.ico", withHeader("User-Agent", agent))
		serve(t, h, http.MethodGet, "/robots.txt", withHeader("User-Agent", agent))
		serve(t, h, http.MethodGet, "/probe/who", withHeader("User-Agent", crawler))
		serve(t, h, http.MethodGet, "/probe/who", withHeader("User-Agent", agent), from(elsewhere.address))

		lines := record.lines()
		require.Len(t, lines, 4)
		byPath := theClient.sent(http.MethodGet, "/favicon.ico", [2]string{"User-Agent", agent})
		byPath.Payload = "favicon.ico" // the last segment of the path, the query being empty
		byPath.Outcome, byPath.Reason, byPath.Status, byPath.Bytes = journal.Excluded, reasonPath, http.StatusNotFound, uint64(len(notFoundBody))
		assert.Equal(t, byPath, asked(lines[0]))
		robots := theClient.sent(http.MethodGet, "/robots.txt", [2]string{"User-Agent", agent})
		robots.Payload, robots.Outcome = "robots.txt", journal.Excluded
		robots.Reason, robots.Status, robots.Bytes = reasonPath, http.StatusOK, uint64(len(robotsBody))
		assert.Equal(t, robots, asked(lines[1]), "robots.txt is left alone and served, and its status is in the journal")
		byAgent := client{address: clientAddress, agent: crawler}.sent(http.MethodGet, "/probe/who", [2]string{"User-Agent", crawler})
		byAgent.Payload, byAgent.Outcome, byAgent.Reason = "who", journal.Excluded, reasonAgent
		byAgent.Status, byAgent.Bytes = http.StatusNotFound, uint64(len(notFoundBody))
		assert.Equal(t, byAgent, asked(lines[2]))
		byNetwork := elsewhere.sent(http.MethodGet, "/probe/who", [2]string{"User-Agent", agent})
		byNetwork.Payload, byNetwork.Outcome, byNetwork.Reason = "who", journal.Excluded, reasonAddress
		byNetwork.Status, byNetwork.Bytes = http.StatusNotFound, uint64(len(notFoundBody))
		assert.Equal(t, byNetwork, asked(lines[3]))
	})

	t.Run("a request turned away by the streams", func(t *testing.T) {
		cfg := testConfig()
		cfg.DelayScale = 0.1 // the held answer lasts two hundred milliseconds
		cfg.Limits.MaxConcurrentStreams = 1
		h, store, record := newHandlerWithJournal(t, cfg, "testdata")
		srv := httptest.NewServer(h)
		defer srv.Close()
		defer srv.Client().CloseIdleConnections()

		// A client holds the one place there is; a second is turned away at once, and its
		// line stands in the journal while the first answer still goes on.
		held := make(chan *http.Response, 1)
		go func() {
			res, err := srv.Client().Get(srv.URL + "/probe/held")
			require.NoError(t, err)
			held <- res
		}()
		require.Eventually(t, func() bool { return store.Len() == 1 }, time.Second, time.Millisecond, "the held client is in")
		elsewhere := client{address: "203.0.113.8:40000", agent: agent}
		res := serve(t, h, http.MethodGet, "/probe/who", from(elsewhere.address), withHeader("User-Agent", agent))
		require.Equal(t, http.StatusNotFound, res.Code)
		lines := record.lines()
		require.Len(t, lines, 1, "the answer in flight keeps no line yet")
		want := elsewhere.sent(http.MethodGet, "/probe/who", [2]string{"User-Agent", agent})
		want.Payload = "who"
		want.Outcome, want.Reason, want.Status, want.Bytes = journal.Rejected, reasonStreams, http.StatusNotFound, uint64(len(notFoundBody))
		assert.Equal(t, want, asked(lines[0]))

		// The held client gets its answer whole, and its line comes when the answer ended.
		served := <-held
		require.Equal(t, http.StatusOK, served.StatusCode)
		assert.Equal(t, "held", text(t, served))
		require.Eventually(t, func() bool { return len(record.lines()) == 2 }, time.Second, time.Millisecond)
		got := record.lines()[1]
		assert.Equal(t, journal.Answer, got.Outcome)
		assert.Equal(t, journal.Entry{Scenario: "probe", State: "held", Status: http.StatusOK, Bytes: uint64(len("held")),
			TokensEstimated: tokens.Estimate(tokens.Text, uint64(len("held")))},
			journal.Entry{Scenario: got.Scenario, State: got.State, Status: got.Status, Bytes: got.Bytes, TokensEstimated: got.TokensEstimated})
		assert.Positive(t, got.HoldMS, "the entry carries the time the answer held")
	})

	t.Run("an answer that could not be made", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			build  buildFunc
			reason string
			status int
			bytes  uint64
		}{
			{name: "no memory came in time", reason: reasonBudget, status: http.StatusNotFound, bytes: uint64(len(notFoundBody)),
				build: func(*set, *http.Request, *scenario.Request, string, *engine.Step, time.Time) (*tarpit.Response, tokens.Kind, func(), error) {
					return nil, 0, nil, errNoBudget
				}},
			{name: "the scenario did not render", reason: reasonBuild, status: http.StatusNotFound, bytes: uint64(len(notFoundBody)),
				build: func(*set, *http.Request, *scenario.Request, string, *engine.Step, time.Time) (*tarpit.Response, tokens.Kind, func(), error) {
					return nil, 0, nil, errors.New("the bait renders to no document")
				}},
			{name: "the build panicked", reason: reasonPanic, status: http.StatusInternalServerError,
				build: func(*set, *http.Request, *scenario.Request, string, *engine.Step, time.Time) (*tarpit.Response, tokens.Kind, func(), error) {
					panic("the answer cannot be made")
				}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				h, _, record := newHandlerWithJournal(t, testConfig(), "testdata")
				h.build = tc.build
				res := serve(t, h, http.MethodGet, "/probe/who", withHeader("User-Agent", agent))
				require.Equal(t, tc.status, res.Code)

				// The line was begun before the work, so it comes through every failure —
				// the panic among them, where nothing else of the request is counted.
				lines := record.lines()
				require.Len(t, lines, 1)
				want := theClient.sent(http.MethodGet, "/probe/who", [2]string{"User-Agent", agent})
				want.Payload = "who"
				want.Outcome, want.Reason, want.Status, want.Bytes = journal.Rejected, tc.reason, tc.status, tc.bytes
				assert.Equal(t, want, asked(lines[0]))
			})
		}
	})

	t.Run("every header of the request, its repeats in order and its secrets in the clear", func(t *testing.T) {
		h, _, record := newHandlerWithJournal(t, testConfig(), "testdata")
		const token = "Bearer eyJhbGciOiJIUzI1NiJ9.fake" //nolint:gosec // a made-up value of the test; the credential of nobody
		serve(t, h, http.MethodGet, "/probe/who", withHeader("User-Agent", agent), withHeader("Cookie", "session=succubus-fake"),
			withHeader("Authorization", token), adding("X-Repeated", "one"), adding("X-Repeated", "two"))

		lines := record.lines()
		require.Len(t, lines, 1)
		// The names stand in alphabetical order and the values of one name in the order they
		// came: the standard library keeps no other order of a request's headers.
		assert.Equal(t, [][2]string{{"Authorization", token}, {"Cookie", "session=succubus-fake"}, {"User-Agent", agent},
			{"X-Repeated", "one"}, {"X-Repeated", "two"}}, lines[0].Headers)
	})

	t.Run("the body of a request is in the line when a journal keeps it", func(t *testing.T) {
		h, _, record := newHandlerWithJournal(t, testConfig(), "testdata")
		const form = "user=admin&pass=succubus-fake"
		serve(t, h, http.MethodPost, "/no/such/path", withHeader("User-Agent", agent), carrying(form))

		lines := record.lines()
		require.Len(t, lines, 1)
		want := theClient.sent(http.MethodPost, "/no/such/path", [2]string{"User-Agent", agent})
		want.Body, want.BodyRead, want.BodyLength = form, int64(len(form)), int64(len(form))
		want.Payload, want.Outcome = "path", journal.Fallback
		want.Status, want.Bytes = http.StatusNotFound, uint64(len(notFoundBody))
		assert.Equal(t, want, asked(lines[0]))
	})

	t.Run("a body past the limit is cut in the line, and its stated length stands whole", func(t *testing.T) {
		// The configuration counts a kilobyte as the memory of the machine does.
		const kilobyte = 1024
		cfg := testConfig()
		cfg.Limits.MaxBodyReadKB = 1
		h, _, record := newHandlerWithJournal(t, cfg, "testdata")
		form := strings.Repeat("a", 2*kilobyte) // twice what the limit reads
		serve(t, h, http.MethodPost, "/no/such/path", withHeader("User-Agent", agent), carrying(form))

		got := record.lines()[0]
		assert.Len(t, got.Body, kilobyte, "the line keeps what was read")
		assert.Equal(t, int64(kilobyte), got.BodyRead)
		assert.Equal(t, int64(len(form)), got.BodyLength, "and what the client said it sends")
	})

	t.Run("without a journal the body is read only where a scenario matches against it", func(t *testing.T) {
		const (
			plain = `id: one
name: "One state"
routes:
  - when: { path: /one/ask }
    goto: plain
states:
  plain: { body: "plain" }
`
			byRegex = `id: one
name: "A route matching a body"
routes:
  - when: { path: /one/ask, body_regex: secret }
    goto: seen
states:
  seen: { body: "seen" }
`
			bySurface = `id: one
name: "A transition matching the surface"
routes:
  - when: { path: /one/ask }
    goto: plain
states:
  plain:
    body: "plain"
    next:
      - when: "secret"
        goto: seen
  seen: { body: "seen" }
`
		)
		for _, tc := range []struct {
			name     string
			scenario string
			read     bool
		}{
			{name: "no scenario looks at a body", scenario: plain},
			{name: "a route matches a body by a regex", scenario: byRegex, read: true},
			{name: "a transition matches the surface of a request, its body among it", scenario: bySurface, read: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				dir := t.TempDir()
				require.NoError(t, os.WriteFile(filepath.Join(dir, "one.yaml"), []byte(tc.scenario), 0o600))
				cfg := testConfig()
				store := engine.NewStore(engine.StoreOptions{Seed: 1, SessionTTL: time.Hour})
				h, err := NewHandler(store, cfg, scenarios(t, cfg, dir), testLogger(), metrics.New(metrics.Build{}, 1, store.Counts), nil)
				require.NoError(t, err)
				body := &tapped{}
				serve(t, h, http.MethodPost, "/one/ask", func(r *http.Request) { r.Body = io.NopCloser(body) })
				assert.Equal(t, tc.read, body.reads > 0)
			})
		}
	})

	t.Run("no journal given keeps nothing", func(t *testing.T) {
		store := engine.NewStore(engine.StoreOptions{Seed: 1, SessionTTL: time.Hour})
		cfg := testConfig()
		h, err := NewHandler(store, cfg, scenarios(t, cfg, "testdata"), testLogger(), metrics.New(metrics.Build{}, 1, store.Counts), nil)
		require.NoError(t, err)
		assert.False(t, h.journaling)
		assert.Equal(t, http.StatusOK, serve(t, h, http.MethodGet, "/probe/who").Code)
		assert.Equal(t, http.StatusNotFound, serve(t, h, http.MethodPost, "/no/such/path").Code)
	})

	goleak.VerifyNone(t)
}
