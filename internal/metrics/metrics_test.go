// SPDX-License-Identifier: MIT

package metrics

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/tokens"
)

// counted is what the store of the tests says of itself.
var counted = engine.Counts{Active: 1, Created: 2, Expired: 1, Tracks: map[string]int{"alpha": 1}}

// answers is a series of answers of one scenario: prose answered in full, JSON cut by the
// client, then JSON answered in full.
var answers = []Answer{
	{Scenario: "alpha", State: "a_entry", Kind: tokens.Text, Depth: 0, Deeper: 1, Bytes: 400, Tokens: 100, Held: 2 * time.Second},
	{Scenario: "alpha", State: "a_hot", Kind: tokens.JSON, Depth: 1, Deeper: 1, Bytes: 340, Tokens: 100, Held: time.Second, Aborted: true},
	{Scenario: "alpha", State: "a_hot", Kind: tokens.JSON, Depth: 1, Bytes: 680, Tokens: 200, Held: 3 * time.Second},
}

// families names every metric of the tarpit.
var families = []string{
	"succubus_build_info",
	"succubus_scenarios_loaded",
	"succubus_streams_active",
	"succubus_bloat_budget_in_use_bytes",
	"succubus_fallback_requests_total",
	"succubus_sessions_active",
	"succubus_sessions_total",
	"succubus_sessions_expired_total",
	"succubus_sessions_evicted_total",
	"succubus_excluded_requests_total",
	"succubus_rejected_requests_total",
	"succubus_tracks_active",
	"succubus_config_reload_total",
	"succubus_hold_seconds_total",
	"succubus_client_aborts_total",
	"succubus_tripwire_requests_total",
	"succubus_requests_total",
	"succubus_websocket_connections_total",
	"succubus_bytes_sent_total",
	"succubus_tokens_estimated_total",
	"succubus_depth_reached_total",
}

func TestMetrics(t *testing.T) {
	m := New(Build{Version: "0.1.0", Revision: "abcdef"}, 0x9f3a71c2, func() engine.Counts { return counted })
	m.Loaded(map[string]int{"alpha": 3})
	m.Entered()
	m.Entered()
	m.Left()
	assert.EqualValues(t, 1, m.Streams(), "the places among the streams taken now")
	m.SetAside(1024)
	m.Released(512)
	for _, a := range answers {
		m.Observe(a)
	}
	m.Fallback()
	m.Excluded("ua")
	m.Excluded("ua")
	m.Excluded("path")
	m.Rejected("streams")
	m.Reloaded(nil)
	m.Reloaded(errors.New("the set does not hold"))

	require.NoError(t, testutil.CollectAndCompare(m, strings.NewReader(`
# HELP succubus_build_info The build of the tarpit: its version and the revision it was built from.
# TYPE succubus_build_info gauge
succubus_build_info{revision="abcdef",version="0.1.0"} 1
# HELP succubus_bytes_sent_total The bytes of the bodies of the answers written to the clients, by scenario and sort of content.
# TYPE succubus_bytes_sent_total counter
succubus_bytes_sent_total{kind="json",scenario="alpha"} 1020
succubus_bytes_sent_total{kind="text",scenario="alpha"} 400
# HELP succubus_client_aborts_total The answers the client cut before their end, by scenario.
# TYPE succubus_client_aborts_total counter
succubus_client_aborts_total{scenario="alpha"} 1
# HELP succubus_config_reload_total The loads of the configuration and the scenarios, by their result.
# TYPE succubus_config_reload_total counter
succubus_config_reload_total{result="error"} 1
succubus_config_reload_total{result="ok"} 1
# HELP succubus_depth_reached_total The tracks that reached a depth for the first time, by scenario and depth.
# TYPE succubus_depth_reached_total counter
succubus_depth_reached_total{depth="0",scenario="alpha"} 1
succubus_depth_reached_total{depth="1",scenario="alpha"} 1
# HELP succubus_excluded_requests_total The requests the tarpit left alone, by what told it to.
# TYPE succubus_excluded_requests_total counter
succubus_excluded_requests_total{reason="path"} 1
succubus_excluded_requests_total{reason="ua"} 2
# HELP succubus_fallback_requests_total The requests that no route of any scenario took.
# TYPE succubus_fallback_requests_total counter
succubus_fallback_requests_total 1
# HELP succubus_hold_seconds_total The time the answers held the clients, by scenario.
# TYPE succubus_hold_seconds_total counter
succubus_hold_seconds_total{scenario="alpha"} 6
# HELP succubus_rejected_requests_total The requests turned away the fast way, by the limit that did it.
# TYPE succubus_rejected_requests_total counter
succubus_rejected_requests_total{reason="streams"} 1
# HELP succubus_requests_total The answers of the states of the scenarios, by scenario, state and result.
# TYPE succubus_requests_total counter
succubus_requests_total{result="aborted",scenario="alpha",state="a_hot"} 1
succubus_requests_total{result="ok",scenario="alpha",state="a_entry"} 1
succubus_requests_total{result="ok",scenario="alpha",state="a_hot"} 1
# HELP succubus_scenarios_loaded The scenarios the run answers from.
# TYPE succubus_scenarios_loaded gauge
succubus_scenarios_loaded 1
# HELP succubus_sessions_active The sessions the store keeps.
# TYPE succubus_sessions_active gauge
succubus_sessions_active 1
# HELP succubus_sessions_total The sessions made since the start.
# TYPE succubus_sessions_total counter
succubus_sessions_total 2
# HELP succubus_sessions_expired_total The sessions removed after their lifetime passed.
# TYPE succubus_sessions_expired_total counter
succubus_sessions_expired_total 1
# HELP succubus_sessions_evicted_total The sessions removed to make room for others.
# TYPE succubus_sessions_evicted_total counter
succubus_sessions_evicted_total 0
# HELP succubus_streams_active The places among the streams taken by the answers being served.
# TYPE succubus_streams_active gauge
succubus_streams_active 1
# HELP succubus_bloat_budget_in_use_bytes The memory set aside under the generated bodies being served.
# TYPE succubus_bloat_budget_in_use_bytes gauge
succubus_bloat_budget_in_use_bytes 512
# HELP succubus_tracks_active The tracks the live sessions walk, by scenario.
# TYPE succubus_tracks_active gauge
succubus_tracks_active{scenario="alpha"} 1
# HELP succubus_tokens_estimated_total The estimate of the tokens in the bytes sent, by scenario and sort of content.
# TYPE succubus_tokens_estimated_total counter
succubus_tokens_estimated_total{kind="json",scenario="alpha"} 300
succubus_tokens_estimated_total{kind="text",scenario="alpha"} 100
`), families...))
}

// A touch of a double is counted by its scenario: every answer and every connection of a
// scenario that carries the flag, and nothing of a scenario that does not. A double nobody
// touched stands in no series, and so raises no alarm.
func TestMetrics_Tripwire(t *testing.T) {
	m := New(Build{}, 1, func() engine.Counts { return engine.Counts{} })
	m.Observe(Answer{Scenario: "plain", State: "root", Kind: tokens.Text})
	assert.Zero(t, testutil.CollectAndCount(m, "succubus_tripwire_requests_total"), "a scenario without the flag is no double")

	m.Observe(Answer{Scenario: "decoy", State: "root", Kind: tokens.JSON, Tripwire: true})
	m.Observe(Answer{Scenario: "decoy", State: "root", Kind: tokens.JSON, Aborted: true, Tripwire: true})
	m.Observe(Answer{Scenario: "plain", State: "root", Kind: tokens.Text})
	m.Connected(Connection{Scenario: "stream", State: "s", Tripwire: true})

	require.NoError(t, testutil.CollectAndCompare(m, strings.NewReader(`
# HELP succubus_tripwire_requests_total The answers the doubles gave since the start, by scenario: a double is a scenario that carries the tripwire flag.
# TYPE succubus_tripwire_requests_total counter
succubus_tripwire_requests_total{scenario="decoy"} 2
succubus_tripwire_requests_total{scenario="stream"} 1
`), "succubus_tripwire_requests_total"))
}

func TestHandler(t *testing.T) {
	m := New(Build{}, 1, func() engine.Counts { return engine.Counts{Tracks: map[string]int{}} })
	m.Observe(answers[0])

	res := httptest.NewRecorder()
	m.Handler().ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	assert.Equal(t, http.StatusOK, res.Code)
	body := res.Body.String()
	for _, family := range []string{"succubus_requests_total{", "go_goroutines ", "process_cpu_seconds_total "} {
		assert.Contains(t, body, family)
	}
}

// connections is a series of connections over WebSocket of one scenario: one the client cut
// after a message of either sort of content, and one that ended with the hold.
var connections = []Connection{
	{Scenario: "delta", State: "d_stream", Depth: 1, Deeper: 1, Held: 4 * time.Second, Aborted: true,
		Messages: []Message{{Kind: tokens.Text, Bytes: 120, Tokens: 35}, {Kind: tokens.AppLog, Bytes: 16384, Tokens: 6553}}},
	{Scenario: "delta", State: "d_stream", Depth: 1, Held: 6 * time.Second,
		Messages: []Message{{Kind: tokens.Text, Bytes: 240, Tokens: 70}}},
}

// A connection is an answer of its state — the hold, the leaving of the client, the depths
// — and a connection of it, and its messages are what was sent, by their sort of content.
func TestMetrics_Connection(t *testing.T) {
	m := New(Build{}, 1, func() engine.Counts { return engine.Counts{Tracks: map[string]int{}} })
	for _, c := range connections {
		m.Connected(c)
	}

	require.NoError(t, testutil.CollectAndCompare(m, strings.NewReader(`
# HELP succubus_build_info The build of the tarpit: its version and the revision it was built from.
# TYPE succubus_build_info gauge
succubus_build_info{revision="",version=""} 1
# HELP succubus_bytes_sent_total The bytes of the bodies of the answers written to the clients, by scenario and sort of content.
# TYPE succubus_bytes_sent_total counter
succubus_bytes_sent_total{kind="app_log",scenario="delta"} 16384
succubus_bytes_sent_total{kind="text",scenario="delta"} 360
# HELP succubus_client_aborts_total The answers the client cut before their end, by scenario.
# TYPE succubus_client_aborts_total counter
succubus_client_aborts_total{scenario="delta"} 1
# HELP succubus_depth_reached_total The tracks that reached a depth for the first time, by scenario and depth.
# TYPE succubus_depth_reached_total counter
succubus_depth_reached_total{depth="1",scenario="delta"} 1
# HELP succubus_fallback_requests_total The requests that no route of any scenario took.
# TYPE succubus_fallback_requests_total counter
succubus_fallback_requests_total 0
# HELP succubus_hold_seconds_total The time the answers held the clients, by scenario.
# TYPE succubus_hold_seconds_total counter
succubus_hold_seconds_total{scenario="delta"} 10
# HELP succubus_requests_total The answers of the states of the scenarios, by scenario, state and result.
# TYPE succubus_requests_total counter
succubus_requests_total{result="aborted",scenario="delta",state="d_stream"} 1
succubus_requests_total{result="ok",scenario="delta",state="d_stream"} 1
# HELP succubus_scenarios_loaded The scenarios the run answers from.
# TYPE succubus_scenarios_loaded gauge
succubus_scenarios_loaded 0
# HELP succubus_sessions_active The sessions the store keeps.
# TYPE succubus_sessions_active gauge
succubus_sessions_active 0
# HELP succubus_sessions_total The sessions made since the start.
# TYPE succubus_sessions_total counter
succubus_sessions_total 0
# HELP succubus_sessions_expired_total The sessions removed after their lifetime passed.
# TYPE succubus_sessions_expired_total counter
succubus_sessions_expired_total 0
# HELP succubus_sessions_evicted_total The sessions removed to make room for others.
# TYPE succubus_sessions_evicted_total counter
succubus_sessions_evicted_total 0
# HELP succubus_streams_active The places among the streams taken by the answers being served.
# TYPE succubus_streams_active gauge
succubus_streams_active 0
# HELP succubus_bloat_budget_in_use_bytes The memory set aside under the generated bodies being served.
# TYPE succubus_bloat_budget_in_use_bytes gauge
succubus_bloat_budget_in_use_bytes 0
# HELP succubus_tokens_estimated_total The estimate of the tokens in the bytes sent, by scenario and sort of content.
# TYPE succubus_tokens_estimated_total counter
succubus_tokens_estimated_total{kind="app_log",scenario="delta"} 6553
succubus_tokens_estimated_total{kind="text",scenario="delta"} 105
# HELP succubus_websocket_connections_total The connections over WebSocket, by scenario and state.
# TYPE succubus_websocket_connections_total counter
succubus_websocket_connections_total{scenario="delta",state="d_stream"} 2
`), families...))
}

func TestReport(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		m := New(Build{Version: "0.1.0"}, 0x9f3a71c2, func() engine.Counts { return counted })
		m.Loaded(map[string]int{"alpha": 3})
		m.Observe(answers[0])
		m.Observe(Answer{Scenario: "beta", State: "b_entry", Kind: tokens.CSV, Depth: 0, Deeper: 1, Bytes: 340, Tokens: 100, Held: time.Second, Aborted: true})
		start := m.started
		time.Sleep(2*time.Hour + 22*time.Minute + 7*time.Second)

		sessions := []engine.SessionView{{
			IP:        "203.0.113.7",
			Agent:     "python-requests/2.32.3",
			FirstSeen: start.Add(time.Hour),
			LastSeen:  start.Add(time.Hour + 41*time.Minute + 55*time.Second),
			Requests:  77,
			Bytes:     4120000,
			Tokens:    1100000,
			Held:      31*time.Minute + 10*time.Second,
			Tracks:    []engine.TrackView{{Scenario: "alpha", State: "a_hot", Depth: 1, Steps: 12}},
		}}
		got, err := json.MarshalIndent(m.Report(time.Now(), sessions), "", "  ")
		require.NoError(t, err)
		require.Equal(t, `{
  "version": "0.1.0",
  "started_at": "2000-01-01T00:00:00Z",
  "uptime_seconds": 8527,
  "seed": "0x9f3a71c2",
  "totals": {
    "requests": 2,
    "bytes_sent": 740,
    "tokens_estimated": 200,
    "hold_seconds": 3,
    "client_aborts": 1,
    "sessions": 2
  },
  "scenarios": [
    {
      "id": "alpha",
      "requests": 1,
      "bytes_sent": 400,
      "tokens_estimated": 100,
      "hold_seconds": 2,
      "max_depth_reached": 0,
      "max_depth": 3,
      "states": {
        "a_entry": 1
      }
    },
    {
      "id": "beta",
      "requests": 1,
      "bytes_sent": 340,
      "tokens_estimated": 100,
      "hold_seconds": 1,
      "max_depth_reached": 0,
      "max_depth": 0,
      "states": {
        "b_entry": 1
      }
    }
  ],
  "sessions": [
    {
      "ip": "203.0.113.7",
      "user_agent": "python-requests/2.32.3",
      "first_seen": "2000-01-01T01:00:00Z",
      "last_seen": "2000-01-01T01:41:55Z",
      "requests": 77,
      "bytes_sent": 4120000,
      "tokens_estimated": 1100000,
      "hold_seconds": 1870,
      "tracks": [
        {
          "scenario": "alpha",
          "state": "a_hot",
          "depth": 1,
          "steps": 12
        }
      ]
    }
  ],
  "notes": {
    "tokens": "Estimated from bytes sent using per-content-type coefficients. See docs/performance.md."
  }
}`, string(got))
	})
}

func TestReport_TopSessions(t *testing.T) {
	m := New(Build{}, 1, func() engine.Counts { return counted })
	// More sessions than the report names, each two of them delivered as much as each other
	// from one address: the user agent orders them. They are given the least first.
	const many = sessionLimit + 6
	sessions := make([]engine.SessionView, 0, many)
	for i := many - 1; i >= 0; i-- {
		sessions = append(sessions, engine.SessionView{
			IP:     "10.0.0." + strconv.Itoa(i/2),
			Agent:  "agent/" + strconv.Itoa(i),
			Tokens: uint64(i / 2 * 1000),
		})
	}

	report := m.Report(time.Now(), sessions)
	require.Len(t, report.Sessions, sessionLimit)
	for i, s := range report.Sessions[1:] {
		before := report.Sessions[i]
		assert.GreaterOrEqual(t, before.TokensEstimated, s.TokensEstimated, "the sessions delivered the most come first")
		if before.TokensEstimated == s.TokensEstimated {
			assert.Less(t, before.UserAgent, s.UserAgent, "of two sessions delivered as much from one address, the user agent orders them")
		}
	}
	assert.Equal(t, "agent/"+strconv.Itoa(many-sessionLimit+1), report.Sessions[sessionLimit-1].UserAgent,
		"the three pairs delivered the least are left out")
}
