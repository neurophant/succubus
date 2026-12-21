// SPDX-License-Identifier: MIT

package server

import (
	"maps"
	"net/http"
	"net/netip"
	"slices"
	"time"

	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/generator"
	"github.com/neurophant/succubus/internal/journal"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/tarpit"
)

// entry is the line of the journal of one request: begun when the request arrives, before
// any work, and recorded on the exit the request takes. A run that keeps no journal begins
// none, and every method on a missing entry does nothing.
type entry struct {
	journal.Entry
	started time.Time // the arrival of the request, on the clock that measures durations
}

// begin starts the line of a request with all the request says of itself and of its client.
func (h *Handler) begin(r *http.Request, s *set, ip, agent string) *entry {
	if !h.journaling {
		return nil
	}
	e := &entry{started: time.Now()}
	e.At = h.now().UTC()
	e.Method, e.Path, e.Query = r.Method, r.URL.Path, r.URL.RawQuery
	e.HTTPVersion, e.Host = r.Proto, r.Host
	e.IP, e.RemoteAddr = ip, r.RemoteAddr
	e.ClientPort = clientPort(r.RemoteAddr)
	e.Headers = headers(r.Header)
	e.Session = engine.Key(ip, agent, s.byAgent)
	return e
}

// read notes the body of a request as the pipeline read it.
func (e *entry) read(r *http.Request, req *scenario.Request) {
	if e == nil {
		return
	}
	e.Body, e.BodyRead, e.BodyLength = string(req.Body), int64(len(req.Body)), r.ContentLength
}

// extracted notes the payload of the request, as the rule that matched — or none — extracts it.
func (e *entry) extracted(guard *scenario.Guard, req *scenario.Request) {
	if e == nil {
		return
	}
	e.Payload = generator.Sanitize(scenario.Payload(guard, req))
}

// cameTo notes what came of the request and why it was left alone, turned away or failed.
func (e *entry) cameTo(outcome, reason string) {
	if e == nil {
		return
	}
	e.Outcome, e.Reason = outcome, reason
}

// answered notes what the client got from a scenario.
func (e *entry) answered(step *engine.Step, scenarioID string, status int, result tarpit.Result, estimated uint64) {
	if e == nil {
		return
	}
	e.delivered(step, scenarioID, status, result.BytesWritten, estimated, result.Held, result.Aborted)
}

// streamed notes what the client got from a state that answered over WebSocket: the
// switching of the protocol, the bytes of the messages the client took, and how long the
// connection held it.
func (e *entry) streamed(step *engine.Step, scenarioID string, bytes, estimated uint64, held time.Duration, aborted bool) {
	if e == nil {
		return
	}
	e.delivered(step, scenarioID, http.StatusSwitchingProtocols, bytes, estimated, held, aborted)
}

// delivered notes what a client took from a scenario: the state that answered, the status
// of its answer, the bytes written and their tokens, the time held, whether the client
// left before the answer was whole, and whether a double answered.
func (e *entry) delivered(step *engine.Step, scenarioID string, status int, bytes, estimated uint64, held time.Duration, aborted bool) {
	e.Scenario, e.State, e.Depth = scenarioID, step.ID, step.State.Depth
	e.Status, e.Bytes = status, bytes
	e.TokensEstimated, e.HoldMS, e.Aborted = estimated, held.Milliseconds(), aborted
	e.Tripwire = step.Double
}

// panicked notes a request the handler panicked on: it is turned away with the error of the
// server, and the line keeps what it held at that moment.
func (e *entry) panicked() {
	if e == nil {
		return
	}
	e.Outcome, e.Reason, e.Status = journal.Rejected, reasonPanic, http.StatusInternalServerError
}

// end records the line of a request; how long the request took is its last field.
func (h *Handler) end(e *entry) {
	if e == nil {
		return
	}
	e.DurationMS = time.Since(e.started).Milliseconds()
	h.journal.Record(e.Entry)
}

// headers lists the headers of a request as pairs of a name and a value. The standard
// library keeps the headers of a request by name and keeps the order only among the values
// of one name: the names stand here in alphabetical order and the repeats of a name in the
// order they came.
func headers(h http.Header) [][2]string {
	pairs := make([][2]string, 0)
	for _, name := range slices.Sorted(maps.Keys(h)) {
		for _, value := range h.Values(name) {
			pairs = append(pairs, [2]string{name, value})
		}
	}
	return pairs
}

// clientPort returns the port of the client's socket, as the listener gives it: zero when
// the address names none.
func clientPort(remoteAddr string) int {
	addr, err := netip.ParseAddrPort(remoteAddr)
	if err != nil {
		return 0
	}
	return int(addr.Port()) //nolint:gosec // a port of sixteen bits is below the range of int on every platform
}
