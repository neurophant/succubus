// SPDX-License-Identifier: MIT

package server

import (
	"bufio"
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/coder/websocket"

	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/generator"
	"github.com/neurophant/succubus/internal/journal"
	"github.com/neurophant/succubus/internal/metrics"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/tarpit"
	"github.com/neurophant/succubus/internal/tokens"
)

// stream answers a state that streams over WebSocket: the handshake, then the messages of
// the cycle of the state, a pause before each, until the client leaves or the hold ends —
// and then the server closes the connection itself. A request that does not switch to
// WebSocket gets the fast answer, as a request that no route takes: the journal keeps it as
// a fallback that names the cause. What the client took of a connection is counted as an
// answer of the state — the messages by their sort of content, the time held, the leaving
// of the client — and as one connection of it; the journal keeps one line for it, with the
// status of the switching of the protocol. A message that could not be made ends the
// stream, and the line of the connection names the cause.
func (h *Handler) stream(w http.ResponseWriter, r *http.Request, s *set, e *entry, ip string, sess *engine.Session,
	track *engine.Track, req *scenario.Request, step *engine.Step) {
	e.extracted(step.Guard, req)
	conn, err := websocket.Accept(screened(w), r, nil)
	if err != nil {
		h.metrics.Fallback()
		e.cameTo(journal.Fallback, reasonNoUpgrade)
		h.fast(w, r, s, e)
		return
	}

	// The connection may hold the client for as long as the longest hold and no more.
	ctx, cancel := context.WithTimeout(r.Context(), s.maxHold)
	defer cancel()
	served, err := tarpit.ServeWebSocket(ctx, conn, &tarpit.WebSocket{
		Delay: window(step.State.WS.MessageDelayMS),
		Next: func(index int) (tarpit.Message, error) {
			return s.message(r, req, ip, track, step, index, h.now())
		},
	}, s.delayScale, generator.NewRNG(engine.Seed(step.Seed, "delays")))

	reason := ""
	if err != nil {
		// A message that got no memory in time is what the limits give under load, and a line
		// a request would bury a real one: the journal alone names it. Any other failure to
		// make a message is logged as an error.
		if errors.Is(err, errNoBudget) {
			h.log.Debug("build the message", "err", err, "path", req.Path)
			reason = reasonBudget
		} else {
			h.log.Error("build the message", "err", err, "path", req.Path)
			reason = reasonBuild
		}
	}

	messages := byKind(served.Sent, step.State.WS.Messages)
	var bytes, estimated uint64
	for _, message := range messages {
		bytes += message.Bytes
		estimated += message.Tokens
	}
	sess.Answered(bytes, estimated, served.Held)
	h.metrics.Connected(metrics.Connection{
		Scenario: track.Scenario,
		State:    step.ID,
		Depth:    step.State.Depth,
		Deeper:   step.Deeper,
		Messages: messages,
		Held:     served.Held,
		Aborted:  served.Aborted,
		Tripwire: step.Double,
	})
	e.cameTo(journal.Answer, reason)
	e.streamed(step, track.Scenario, bytes, estimated, served.Held, served.Aborted)
	h.end(e)
}

// message makes the message at the place of its number in the cycle of the step's stream:
// an inline body rendered from the seed of the message, or a document generated from it
// under the memory the limits give it, held until the function returned with the message
// is called. The host, the address and the payload of the request are rendered into it as
// into an answer; its moment is the moment it is made at.
func (s *set) message(r *http.Request, req *scenario.Request, ip string, track *engine.Track, step *engine.Step, number int, now time.Time) (tarpit.Message, error) {
	m := &step.State.WS.Messages[number%len(step.State.WS.Messages)]
	seed := engine.Seed(track.Seed, step.ID, "ws", strconv.Itoa(number))
	in := s.facts(r, req, ip, step, seed, now)
	renderer := generator.NewRenderer(in)
	if m.Bloat == nil {
		body, err := renderer.Render("", *m.Body)
		return tarpit.Message{Body: body}, err
	}
	br, err := documentRequest(in, renderer, m.Bloat, seed, number+1)
	if err != nil {
		return tarpit.Message{}, err
	}
	body, release, err := s.document(r.Context(), br)
	if err != nil {
		return tarpit.Message{}, err
	}
	return tarpit.Message{Body: body, Release: release}, nil
}

// byKind sums what the client took of the messages of a stream by the sort of their
// content: the bytes of each sort, and the estimate of the tokens in them — made over the
// bytes of a sort together, as it is made for the body of one answer.
func byKind(sent []tarpit.Sent, cycle []scenario.WSMessage) []metrics.Message {
	sizes := make(map[tokens.Kind]uint64, len(cycle))
	for _, taken := range sent {
		kind := streamKind(&cycle[taken.Index%len(cycle)])
		sizes[kind] += taken.Bytes
	}
	messages := make([]metrics.Message, 0, len(sizes))
	for kind, size := range sizes {
		messages = append(messages, metrics.Message{Kind: kind, Bytes: size, Tokens: tokens.Estimate(kind, size)})
	}
	return messages
}

// streamKind says of which sort of content a message of a stream is, as far as its tokens
// go: the sort of the document it generates; an inline body names no type of content, and
// is text.
func streamKind(message *scenario.WSMessage) tokens.Kind {
	if message.Bloat != nil {
		if kind, known := tokens.Parse(message.Bloat.Kind); known {
			return kind
		}
	}
	return tokens.Text
}

// screen is what the handshake of WebSocket writes through. It lets the client see the
// handshake only when it succeeds — the switching of the protocol, and the frames over the
// connection it then takes. The library answers a request it refuses with a status and a
// page naming the protocol: the screen keeps that page from the client and leaves the
// response untouched, so that the tarpit answers such a request the fast way itself.
type screen struct {
	http.ResponseWriter
	header http.Header // the headers of the handshake, apart from those of the answer that follows a refused one
}

// screened puts the screen before a response writer.
func screened(w http.ResponseWriter) *screen {
	return &screen{ResponseWriter: w, header: make(http.Header)}
}

// Header returns the headers of the handshake, kept apart from the writer's own.
func (s *screen) Header() http.Header { return s.header }

// WriteHeader writes the switching of the protocol to the client, with the headers of the
// handshake; a status of a refused handshake never reaches the client.
func (s *screen) WriteHeader(status int) {
	if status != http.StatusSwitchingProtocols {
		return
	}
	for name, values := range s.header {
		s.ResponseWriter.Header()[name] = values
	}
	s.ResponseWriter.WriteHeader(status)
}

// Write keeps the page of a refused handshake from the client and says it was written; the
// frames of a stream never come through it — they go over the connection taken at the
// handshake.
func (s *screen) Write(body []byte) (int, error) { return len(body), nil }

// Hijack hands the connection of a successful handshake over.
func (s *screen) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	return http.NewResponseController(s.ResponseWriter).Hijack()
}
