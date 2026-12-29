// SPDX-License-Identifier: MIT

package metrics

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/neurophant/succubus/internal/engine"
)

// sessionLimit is the most sessions the report names — the owner's design decision; the
// others are counted in the totals alone.
const sessionLimit = 50

// tokensNote says where the estimate of the tokens comes from.
const tokensNote = "Estimated from bytes sent using per-content-type coefficients. See docs/performance.md."

// Report is the document of the statistics: what the run counted, what it counted for each
// scenario, and its sessions that were delivered the most.
type Report struct {
	Version       string          `json:"version"`
	StartedAt     time.Time       `json:"started_at"`
	UptimeSeconds int64           `json:"uptime_seconds"`
	Seed          string          `json:"seed"`
	Totals        Totals          `json:"totals"`
	Scenarios     []ScenarioStats `json:"scenarios"`
	Sessions      []SessionStats  `json:"sessions"`
	Notes         Notes           `json:"notes"`
}

// Totals is what the run counted since its start.
type Totals struct {
	Requests        uint64  `json:"requests"`
	BytesSent       uint64  `json:"bytes_sent"`
	TokensEstimated uint64  `json:"tokens_estimated"`
	HoldSeconds     float64 `json:"hold_seconds"`
	ClientAborts    uint64  `json:"client_aborts"`
	Sessions        uint64  `json:"sessions"` // the sessions made
}

// ScenarioStats is what the run counted for one scenario.
type ScenarioStats struct {
	ID              string            `json:"id"`
	Requests        uint64            `json:"requests"`
	BytesSent       uint64            `json:"bytes_sent"`
	TokensEstimated uint64            `json:"tokens_estimated"`
	HoldSeconds     float64           `json:"hold_seconds"`
	MaxDepthReached int               `json:"max_depth_reached"`
	MaxDepth        int               `json:"max_depth"` // of the scenario's states, as last loaded
	States          map[string]uint64 `json:"states"`    // the answers of each state
}

// SessionStats is one session as it stands: what tells it apart, when it was seen, what it
// was delivered, and its tracks.
type SessionStats struct {
	IP              string       `json:"ip"`
	UserAgent       string       `json:"user_agent"`
	FirstSeen       time.Time    `json:"first_seen"`
	LastSeen        time.Time    `json:"last_seen"`
	Requests        uint64       `json:"requests"`
	BytesSent       uint64       `json:"bytes_sent"`
	TokensEstimated uint64       `json:"tokens_estimated"`
	HoldSeconds     float64      `json:"hold_seconds"`
	Tracks          []TrackStats `json:"tracks"`
}

// TrackStats is one track of a session.
type TrackStats struct {
	Scenario string `json:"scenario"`
	State    string `json:"state"` // where the track stands
	Depth    int    `json:"depth"` // the deepest the track reached
	Steps    int    `json:"steps"`
}

// Notes say how what the report counts came to be counted.
type Notes struct {
	Tokens string `json:"tokens"`
}

// Report returns the statistics as they stand at a moment, with the sessions of the store
// given: the scenarios by their identifiers, and the sessions delivered the most tokens
// first, up to the limit. Its moments are stated in UTC, whatever zone the machine keeps.
func (m *Metrics) Report(now time.Time, sessions []engine.SessionView) Report {
	counts := m.store()
	m.mu.Lock()
	defer m.mu.Unlock()

	report := Report{
		Version:       m.build.Version,
		StartedAt:     m.started.UTC(),
		UptimeSeconds: int64(now.Sub(m.started).Seconds()),
		Seed:          "0x" + strconv.FormatUint(m.seed, 16),
		Scenarios:     make([]ScenarioStats, 0, len(m.scenarios)),
		Sessions:      make([]SessionStats, 0, min(len(sessions), sessionLimit)),
		Notes:         Notes{Tokens: tokensNote},
	}
	for _, id := range slices.Sorted(maps.Keys(m.scenarios)) {
		t := m.scenarios[id]
		states := make(map[string]uint64, len(t.states))
		for state, s := range t.states {
			states[state] = s.answered
		}
		report.Scenarios = append(report.Scenarios, ScenarioStats{
			ID:              id,
			Requests:        t.requests,
			BytesSent:       t.bytes,
			TokensEstimated: t.tokens,
			HoldSeconds:     t.held.Seconds(),
			MaxDepthReached: t.deepest,
			MaxDepth:        m.depths[id],
			States:          states,
		})
		report.Totals.Requests += t.requests
		report.Totals.BytesSent += t.bytes
		report.Totals.TokensEstimated += t.tokens
		report.Totals.HoldSeconds += t.held.Seconds()
		report.Totals.ClientAborts += t.aborted
	}
	report.Totals.Sessions = counts.Created

	// The sessions delivered the most come first; of two delivered as much, the one with the
	// smaller address, and then the smaller user agent.
	ranked := slices.SortedFunc(slices.Values(sessions), func(a, b engine.SessionView) int {
		return cmp.Or(
			cmp.Compare(b.Tokens, a.Tokens),
			cmp.Compare(a.IP, b.IP),
			strings.Compare(a.Agent, b.Agent),
		)
	})
	for _, view := range ranked[:min(len(ranked), sessionLimit)] {
		s := SessionStats{
			IP:              view.IP,
			UserAgent:       view.Agent,
			FirstSeen:       view.FirstSeen.UTC(),
			LastSeen:        view.LastSeen.UTC(),
			Requests:        view.Requests,
			BytesSent:       view.Bytes,
			TokensEstimated: view.Tokens,
			HoldSeconds:     view.Held.Seconds(),
			Tracks:          make([]TrackStats, 0, len(view.Tracks)),
		}
		for _, track := range view.Tracks {
			s.Tracks = append(s.Tracks, TrackStats{Scenario: track.Scenario, State: track.State, Depth: track.Depth, Steps: track.Steps})
		}
		report.Sessions = append(report.Sessions, s)
	}
	return report
}
