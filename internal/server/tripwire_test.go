// SPDX-License-Identifier: MIT

package server

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/journal"
	"github.com/neurophant/succubus/internal/metrics"
)

// alarm is one line of the log of a touch of a double.
type alarm struct {
	Level    string `json:"level"`
	Msg      string `json:"msg"`
	Scenario string `json:"scenario"`
	IP       string `json:"ip"`
	Agent    string `json:"agent"`
}

// alarms reads the lines of the log of the handler and keeps those of a touch of a double.
func alarms(t *testing.T, written *bytes.Buffer) []alarm {
	t.Helper()
	var out []alarm
	for line := range strings.Lines(written.String()) {
		var one alarm
		require.NoError(t, json.Unmarshal([]byte(line), &one), line)
		if one.Msg == "tripwire touched" {
			out = append(out, one)
		}
	}
	return out
}

// A double is a scenario that carries the flag of a tripwire: every answer of it is counted,
// the first touch of it by a session is written to the log as an alarm with the scenario, the
// address and the agent, and the line of the journal says that a double answered.
func TestTripwire(t *testing.T) {
	t.Run("answers", func(t *testing.T) {
		defer goleak.VerifyNone(t)
		var written bytes.Buffer
		cfg := testConfig()
		store := engine.NewStore(engine.StoreOptions{Seed: 1, SessionTTL: time.Hour})
		k := &kept{}
		log := slog.New(slog.NewJSONHandler(&written, nil))
		h, err := NewHandler(store, cfg, scenarios(t, cfg, "testdata", "testdata/double"), log, metrics.New(metrics.Build{}, 1, store.Counts), k)
		require.NoError(t, err)

		// A session touches the double twice and a plain scenario once.
		serve(t, h, http.MethodGet, "/decoy", withHeader("User-Agent", agent))
		serve(t, h, http.MethodGet, "/decoy", withHeader("User-Agent", agent))
		serve(t, h, http.MethodGet, "/probe/who", withHeader("User-Agent", agent))

		assert.Equal(t, float64(2), counted(t, h, "succubus_tripwire_requests_total", `scenario="decoy"`), "every answer of the double is counted")
		_, plain := series(t, h, "succubus_tripwire_requests_total", `scenario="probe"`)
		assert.False(t, plain, "a scenario without the flag is no double")
		assert.Equal(t, []alarm{{Level: "WARN", Msg: "tripwire touched", Scenario: "decoy", IP: "203.0.113.7", Agent: agent}},
			alarms(t, &written), "the first touch of a double by a session is one line of alarm")

		lines := k.lines()
		require.Len(t, lines, 3)
		assert.True(t, lines[0].Tripwire, "the line of the journal says that a double answered")
		assert.Equal(t, "decoy", lines[0].Scenario)
		assert.True(t, lines[1].Tripwire)
		assert.False(t, lines[2].Tripwire)
		assert.Equal(t, "probe", lines[2].Scenario)

		// Another session touches the double: counted, and an alarm of its own.
		serve(t, h, http.MethodGet, "/decoy", withHeader("User-Agent", "another/1.0"))
		assert.Equal(t, float64(3), counted(t, h, "succubus_tripwire_requests_total", `scenario="decoy"`))
		touched := alarms(t, &written)
		require.Len(t, touched, 2)
		assert.Equal(t, "another/1.0", touched[1].Agent)
		assert.True(t, k.lines()[3].Tripwire)
	})

	t.Run("a stream", func(t *testing.T) {
		defer goleak.VerifyNone(t)
		var written bytes.Buffer
		cfg := testConfig()
		store := engine.NewStore(engine.StoreOptions{Seed: 1, SessionTTL: time.Hour})
		k := &kept{}
		log := slog.New(slog.NewJSONHandler(&written, nil))
		h, err := NewHandler(store, cfg, scenarios(t, cfg, "testdata/double"), log, metrics.New(metrics.Build{}, 1, store.Counts), k)
		require.NoError(t, err)
		srv := httptest.NewServer(h)
		defer srv.Close()

		client := dialled(t, srv.URL, "/decoy/stream")
		assert.True(t, strings.HasPrefix(next(t, client), "visit 1: "))
		require.NoError(t, client.Close(websocket.StatusNormalClosure, "enough"))
		ended(t, h, k, `scenario="decoy",state="stream"`, 1)

		assert.Equal(t, float64(1), counted(t, h, "succubus_tripwire_requests_total", `scenario="decoy"`), "a connection of a double is a touch of it")
		touched := alarms(t, &written)
		require.Len(t, touched, 1)
		assert.Equal(t, "decoy", touched[0].Scenario)
		assert.True(t, k.lines()[0].Tripwire)
		assert.Equal(t, journal.Answer, k.lines()[0].Outcome)
	})
}
