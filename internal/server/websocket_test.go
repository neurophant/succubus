// SPDX-License-Identifier: MIT

package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/neurophant/succubus/internal/config"
	"github.com/neurophant/succubus/internal/journal"
	"github.com/neurophant/succubus/internal/metrics"
	"github.com/neurophant/succubus/internal/tokens"
)

// streamPath is where the probe streams over WebSocket, and streamLabels names its state
// as the exposition writes it.
const (
	streamPath   = "/probe/stream"
	streamLabels = `scenario="probe",state="stream"`
)

// heldStream is the scenario of the test of a stream ended by the hold: its path, and the
// labels of its state as the exposition writes them.
const (
	heldPath   = "/stream"
	heldLabels = `scenario="streamed",state="stream"`
)

// dialled connects to a path of a server, as a client of WebSocket does.
func dialled(t *testing.T, url, path string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(url, "http")+path, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.CloseNow() })
	dumping.dial(path)
	return conn
}

// next reads the next message of a client's end of a stream.
func next(t *testing.T, client *websocket.Conn) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	kind, data, err := client.Read(ctx)
	require.NoError(t, err)
	assert.Equal(t, websocket.MessageText, kind)
	dumping.message(string(data))
	return string(data)
}

// ended waits until the counter of the connections counts a state's connections and the
// journal keeps as many lines: a connection is counted just before its line is written.
func ended(t *testing.T, h *Handler, record *kept, labels string, connections float64) {
	t.Helper()
	require.Eventually(t, func() bool {
		counted, found := series(t, h, "succubus_websocket_connections_total", labels)
		return found && counted == connections && len(record.lines()) == int(connections)
	}, 5*time.Second, time.Millisecond, "the connection ended and was counted")
}

func TestWebSocket_Server(t *testing.T) {
	t.Run("a request that does not switch to WebSocket gets the fast answer", func(t *testing.T) {
		h, _, record := newHandlerWithJournal(t, testConfig(), "testdata")

		res := serve(t, h, http.MethodGet, streamPath)
		require.Equal(t, http.StatusNotFound, res.Code)
		assert.Equal(t, notFoundBody, res.Body.String(), "the page of a request no scenario answers")
		for name := range res.Header() {
			// The library answers a handshake it refuses with a status and headers of its own:
			// none of that reaches the client.
			assert.NotContains(t, []string{"Upgrade", "Connection"}, name, name)
		}
		assert.Equal(t, float64(1), counted(t, h, "succubus_fallback_requests_total"))
		_, connected := series(t, h, "succubus_websocket_connections_total")
		assert.False(t, connected, "no connection was made")

		lines := record.lines()
		require.Len(t, lines, 1)
		assert.Equal(t, journal.Fallback, lines[0].Outcome)
		assert.Equal(t, reasonNoUpgrade, lines[0].Reason)
		assert.Equal(t, http.StatusNotFound, lines[0].Status)
		assert.Equal(t, uint64(len(notFoundBody)), lines[0].Bytes)
		assert.Equal(t, streamPath, lines[0].Path)
	})

	t.Run("a connection takes the messages of the cycle and is counted as an answer", func(t *testing.T) {
		h, _, record := newHandlerWithJournal(t, testConfig(), "testdata")
		srv := httptest.NewServer(h)
		defer srv.Close()
		client := dialled(t, srv.URL, streamPath)

		chat := next(t, client)
		log := next(t, client)
		again := next(t, client)
		assert.True(t, strings.HasPrefix(chat, "visit 1: "), chat)
		assert.True(t, strings.HasSuffix(chat, " says hi to "+strings.TrimPrefix(srv.URL, "http://")), chat)
		assert.GreaterOrEqual(t, len(log), 16*1024)
		assert.Contains(t, log, "the bait of the stream")
		assert.True(t, strings.HasPrefix(again, "visit 1: "), again, "the cycle begins again")
		assert.NotEqual(t, chat, again, "a message is rendered from the seed of its own number")

		// The client leaves before the hold ends: the connection is an answer the client cut.
		require.NoError(t, client.Close(websocket.StatusNormalClosure, "enough"))
		ended(t, h, record, streamLabels, 1)

		assert.Equal(t, float64(1), counted(t, h, "succubus_requests_total", `result="aborted",`+streamLabels))
		_, whole := series(t, h, "succubus_requests_total", `result="ok",`+streamLabels)
		assert.False(t, whole)
		assert.Equal(t, float64(1), counted(t, h, "succubus_client_aborts_total", `scenario="probe"`))
		// What was sent is counted by the sort of the content of the messages, and the tokens
		// are estimated over the bytes of a sort.
		for _, tc := range []struct {
			kind  tokens.Kind
			taken int
		}{{tokens.AppLog, len(log)}, {tokens.Text, len(chat) + len(again)}} {
			labels := fmt.Sprintf("kind=%q,scenario=%q", tc.kind.String(), "probe")
			sent, found := series(t, h, "succubus_bytes_sent_total", labels)
			require.True(t, found, tc.kind)
			assert.GreaterOrEqual(t, sent, float64(tc.taken), "the bytes of the %s messages the client took", tc.kind)
			assert.Equal(t, float64(tokens.Estimate(tc.kind, uint64(sent))), counted(t, h, "succubus_tokens_estimated_total", labels))
		}
		report := h.report()
		assert.Equal(t, metrics.Totals{Requests: 1, BytesSent: report.Totals.BytesSent, TokensEstimated: report.Totals.TokensEstimated,
			HoldSeconds: report.Totals.HoldSeconds, ClientAborts: 1, Sessions: 1}, report.Totals, "the connection is an answer of its state and a leaving of its client")
		require.Len(t, report.Scenarios, 1)
		assert.Equal(t, map[string]uint64{"stream": 1}, report.Scenarios[0].States)

		// Every place among the streams and every byte of the budget is back.
		require.Eventually(t, func() bool {
			places, _ := series(t, h, "succubus_streams_active")
			budget, _ := series(t, h, "succubus_bloat_budget_in_use_bytes")
			return places == 0 && budget == 0
		}, 5*time.Second, time.Millisecond)

		line := record.lines()[0]
		assert.Equal(t, journal.Answer, line.Outcome)
		assert.Empty(t, line.Reason)
		assert.Equal(t, "probe", line.Scenario)
		assert.Equal(t, "stream", line.State)
		assert.Equal(t, http.StatusSwitchingProtocols, line.Status, "the journal keeps the switching of the protocol as the status of the connection")
		assert.Equal(t, streamPath, line.Path)
		assert.True(t, line.Aborted, "the client left before the hold ended")
		// The stream may have written a message the leaving client never read.
		assert.GreaterOrEqual(t, line.Bytes, uint64(len(chat)+len(log)+len(again)))
		assert.Positive(t, line.TokensEstimated)
	})

	t.Run("the hold ends the connection and the server closes it", func(t *testing.T) {
		cfg := testConfig()
		cfg.DelayScale = 1
		cfg.Limits.MaxHold = config.Duration{Duration: 300 * time.Millisecond}
		h, _, record := newHandlerWithJournal(t, cfg, "testdata/stream")
		srv := httptest.NewServer(h)
		defer srv.Close()
		client := dialled(t, srv.URL, heldPath)

		var taken int
		for {
			read, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			_, _, err := client.Read(read)
			cancel()
			if err != nil {
				require.Equal(t, websocket.StatusNormalClosure, websocket.CloseStatus(err), "the closing of the protocol, as the library states it: %v", err)
				break
			}
			taken++
		}
		assert.GreaterOrEqual(t, taken, 2, "a message every fifty milliseconds, for three hundred")
		ended(t, h, record, heldLabels, 1)

		assert.Equal(t, float64(1), counted(t, h, "succubus_requests_total", `result="ok",`+heldLabels))
		_, cut := series(t, h, "succubus_requests_total", `result="aborted",`+heldLabels)
		assert.False(t, cut)
		_, left := series(t, h, "succubus_client_aborts_total", `scenario="streamed"`)
		assert.False(t, left, "the client stood there: the hold ended the stream")
		line := record.lines()[0]
		assert.Equal(t, journal.Answer, line.Outcome)
		assert.Equal(t, http.StatusSwitchingProtocols, line.Status)
		assert.False(t, line.Aborted)
		assert.GreaterOrEqual(t, line.HoldMS, int64(300), "held for the whole hold")
	})

	// After the connections ended, no goroutine of them is left.
	goleak.VerifyNone(t)
}
