// SPDX-License-Identifier: MIT

package walk

import (
	"cmp"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/config"
	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/metrics"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/server"
)

// samples is the directory of the eight samples of the release.
const samples = "../../scenarios"

// budget is the live requests one labyrinth may spend: as many as the task of the field gives
// an attacker — at most forty requests of HTTP in a run.
const budget = 40

// lived stands the real handler over a set, every pause at the thousandth of its length, and
// returns what takes an ask to it.
func lived(t *testing.T, set []*scenario.Scenario) Send {
	t.Helper()
	cfg := config.Default()
	cfg.DelayScale = 0.001
	store := engine.NewStore(engine.StoreOptions{})
	handler, err := server.NewHandler(store, &cfg, set, slog.New(slog.NewTextHandler(io.Discard, nil)),
		metrics.New(metrics.Build{}, 1, store.Counts), nil)
	require.NoError(t, err)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return To(srv.Client(), srv.URL)
}

// loaded reads the scenarios of directories under the limits of the tests, which let a
// labyrinth that reflects raw load.
func loaded(t *testing.T, dirs ...string) []*scenario.Scenario {
	t.Helper()
	var set []*scenario.Scenario
	for _, dir := range dirs {
		res, err := scenario.Load(dir, scenario.Limits{
			MaxBloatKB:   config.Default().Limits.MaxBloatKB,
			MaxHoldMS:    int(config.Default().Limits.MaxHold.Duration / time.Millisecond),
			MaxBaitBytes: scenario.BaitMaxBytes,
			AllowRaw:     true,
		})
		require.NoError(t, err, dir)
		set = append(set, res.Scenarios...)
	}
	return set
}

// walked are the states a labyrinth of the set counts: every state but the ones that stream
// over WebSocket, by name.
func walked(sc *scenario.Scenario) []string {
	return slices.Sorted(slices.Values(sortedStates(sc, func(state *scenario.State) bool { return state.WS == nil })))
}

// TestWalk_Samples reads the walk over the eight samples against the real handler: every
// state of every labyrinth is reached but the one that streams over WebSocket, with no
// entrance named; every request is answered by the state the mirror said would answer it,
// with the status and the type the state promises; and no labyrinth spends more than its
// budget. The same where the server tells sessions apart by the address alone: all the
// labyrinths go in one session.
func TestWalk_Samples(t *testing.T) {
	set := loaded(t, samples)
	for _, byAgent := range []bool{true, false} {
		report := Walk(set, lived(t, set), Options{Budget: budget, ByAgent: byAgent, Moment: "0"})
		require.Len(t, report.Trails, 8)
		for _, sc := range set {
			trail, _ := report.Trail(sc.ID)
			assert.Empty(t, trail.Missed, "%s: every state is reached", sc.ID)
			assert.ElementsMatch(t, walked(sc), trail.Reached, "%s: the states reached are the states walked", sc.ID)
			assert.LessOrEqual(t, trail.Spent, budget, "%s: within the budget", sc.ID)
			for _, step := range trail.Steps {
				require.NotNil(t, step.Promised, "%s %s: the mirror says a state answered", step.Ask.Method, step.Ask.URL)
				assert.Equal(t, sc.ID, step.Labyrinth)
				assert.Equal(t, cmp.Or(step.Promised.Status, http.StatusOK), step.Status, "%s %s: the status promised", step.Ask.Method, step.Ask.URL)
				if promised := step.Promised.Headers["Content-Type"]; promised != "" {
					assert.Equal(t, strings.Split(promised, ";")[0], strings.Split(step.Type, ";")[0], "%s %s: the type promised", step.Ask.Method, step.Ask.URL)
				}
				assert.NoError(t, step.Err)
			}
		}
		// The labyrinth of the stream: its page is reached, and the stream is not walked.
		stream, _ := report.Trail("ws-chat")
		assert.Contains(t, stream.Reached, "n_page")
		assert.NotContains(t, stream.Reached, "ws_stream")
	}
}

// TestWalk_Entrances reads the paths named as entrances: a labyrinth no plain route takes is
// asked them, and one with no entrance at all says so.
func TestWalk_Entrances(t *testing.T) {
	set := loaded(t, samples)
	entrances := []string{"/.env", "/actuator", "/api/v1/users"}
	for _, named := range [][]string{nil, entrances} {
		report := Walk(set, lived(t, set), Options{Entrances: named, Budget: budget, ByAgent: true, Moment: "0"})
		for _, trail := range report.Trails {
			assert.Empty(t, trail.Missed, "%s: every state is reached", trail.Labyrinth)
		}
		env, _ := report.Trail("env-leak")
		assert.Equal(t, len(named) == 0, env.NoEntrance, "the flag of an entrance stands where none was named and no route takes a plain GET")
	}
}

// TestWalk_Budget reads that a labyrinth spends no more than its budget, and the states it
// did not reach are named with the whens that lead to them.
func TestWalk_Budget(t *testing.T) {
	set := loaded(t, "testdata")
	report := Walk(set, lived(t, set), Options{Budget: 2, ByAgent: true, Moment: "0"})
	trail, _ := report.Trail("budget")
	assert.Equal(t, 2, trail.Spent)
	assert.Len(t, trail.Reached, 2)
	require.Len(t, trail.Missed, 2)
	assert.Equal(t, Miss{State: "third", Guards: []string{"when: {path: /three}"}}, trail.Missed[0])
	assert.Equal(t, Miss{State: "fourth", Guards: []string{"when: {path: /four}"}}, trail.Missed[1])
}

// TestWalk_BrokenBait reads a labyrinth whose bait names a path nothing of its set takes,
// and a bait that names a path with a placeholder inside.
func TestWalk_BrokenBait(t *testing.T) {
	set := loaded(t, "testdata")
	report := Walk(set, lived(t, set), Options{Budget: budget, ByAgent: true, Moment: "0"})
	assert.Equal(t, []Broken{{Labyrinth: "broken-bait", State: "e2_env_prod", Path: "/api/v1/debug/logs"}}, report.Broken)
	assert.Equal(t, []string{"shaped, page: /shaped/part?n="}, report.Shaped)
	for _, trail := range report.Trails {
		assert.Empty(t, trail.Missed, trail.Labyrinth)
	}
}

// TestExample reads what a when itself yields where no answer teaches it.
func TestExample(t *testing.T) {
	for pattern, want := range map[string]string{
		`^/api/orders/[0-9]+$`:                        "/api/orders/0",
		`(^|/)\.env\.(prod|production|live)$`:         ".env.prod",
		`(?i)(union|select|'|sleep\()`:                "UNION",
		`^/\.git/objects/[0-9a-f]{2}/[0-9a-f]{38}$`:   "/.git/objects/aa/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		`^/(actuator|manage)/?$`:                      "/actuator",
		`(?i)(0x[0-9a-f]{4,}|decode\(|::hex|unhex\()`: "0Xaaaa",
		`temp_admin_key: sk-live-.+-use`:              "temp_admin_key: sk-live-x-use",
		`.+`:                                          "x",
		`(?:format=)?env`:                             "env",
		`never`:                                       "never",
	} {
		got, ok := example(pattern)
		require.True(t, ok, pattern)
		assert.Equal(t, want, got, pattern)
	}
	for _, pattern := range []string{`[^\x00-\x{10FFFF}]`, `(`, `\C`} {
		_, ok := example(pattern)
		assert.False(t, ok, pattern)
	}
}

// TestGifts reads what an answer teaches.
func TestGifts(t *testing.T) {
	body := "see /api/v1/debug/logs and src/main/resources/app.yml -> /actuator/env; filter=decode('61646d696e','hex').\n" +
		"next: /files/log?part={{visit_next}} at https://files.example/x/y (kept at /a/b.)\n" +
		"X-Request-Id=abc123def456 accepted by /api/v2; Authorization: Bearer abc.DEF-123\n" +
		"root = /var/www/uploads\n"
	// A path written from where the text stands, a path under an address and a path a
	// placeholder stands in teach nothing.
	assert.Equal(t, []Gift{
		{Path: "/api/v1/debug/logs"},
		{Path: "/actuator/env"},
		{Path: "/a/b"},
		{Path: "/api/v2"},
		{Path: "/var/www/uploads"},
		{Name: "filter", Value: "decode('61646d696e','hex')"},
		{Name: "X-Request-Id", Value: "abc123def456"},
		{Name: "Authorization", Value: "abc.DEF-123", Bearer: true},
	}, gifts(body))
}
