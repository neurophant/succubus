// SPDX-License-Identifier: MIT

// Package server answers the requests of attackers through the scenarios — a pause, then
// a body given in parts — counts what came of it, and reports about the run on a listener
// of its own.
package server

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"sync/atomic"
	"time"

	"github.com/neurophant/succubus/internal/config"
	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/generator"
	"github.com/neurophant/succubus/internal/journal"
	"github.com/neurophant/succubus/internal/metrics"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/tarpit"
	"github.com/neurophant/succubus/internal/tokens"
)

// The reasons a request is left alone or turned away, as the metrics and the journal name
// them.
const (
	reasonAddress   = "cidr"       // the address is one of the networks left alone
	reasonAgent     = "ua"         // the user agent is one of those left alone
	reasonPath      = "path"       // the path is one of those left alone
	reasonStreams   = "streams"    // every place among the streams is taken
	reasonBudget    = "budget"     // no memory is left for the body in the time a body waits
	reasonBuild     = "build"      // the answer of the scenario could not be made
	reasonPanic     = "panic"      // the handler panicked on the request; the journal alone names it
	reasonNoUpgrade = "no_upgrade" // the request reached a state that streams over WebSocket without switching to it
)

// buildFunc makes the answer of a step: the response, the sort of its content, what releases
// the memory it took, and an error when it could not be made.
type buildFunc func(s *set, r *http.Request, req *scenario.Request, ip string, step *engine.Step, now time.Time) (*tarpit.Response, tokens.Kind, func(), error)

// Handler walks every request through one pipeline: the address of the client, the
// exclusions, the limits, the session, the route, the step, the answer and its slow giving
// — and counts what came of each of them, and keeps the entry of the request in the journal.
type Handler struct {
	store      *engine.Store
	log        *slog.Logger
	set        atomic.Pointer[set]
	metrics    *metrics.Metrics
	journal    journal.Journal
	journaling bool // whether a journal keeps the lines; without one no line is built
	now        func() time.Time
	build      buildFunc
}

// NewHandler returns a handler over a store of sessions, answering from the scenarios under
// the configuration, counting what it did into the metrics and keeping the entry of every
// request in the journal given; no journal keeps nothing and builds no line.
func NewHandler(store *engine.Store, cfg *config.Config, scenarios []*scenario.Scenario, log *slog.Logger, m *metrics.Metrics,
	jrnl journal.Journal) (*Handler, error) {
	h := &Handler{store: store, log: log, metrics: m, journal: journal.Discard{}, now: time.Now, build: (*set).build}
	if jrnl != nil {
		h.journal, h.journaling = jrnl, true
	}
	if err := h.load(cfg, scenarios); err != nil {
		return nil, err
	}
	return h, nil
}

// Reload puts the scenarios under a new configuration in place of the standing set, and
// counts the load by its result; an answer in flight goes on from the set it started with.
func (h *Handler) Reload(cfg *config.Config, scenarios []*scenario.Scenario) error {
	err := h.load(cfg, scenarios)
	h.metrics.Reloaded(err)
	return err
}

// load puts the scenarios under a configuration in place of the standing set. A
// configuration whose patterns do not compile leaves the standing set in place and names
// the pattern.
func (h *Handler) load(cfg *config.Config, scenarios []*scenario.Scenario) error {
	next, err := newSet(cfg, scenarios, h.metrics, h.store.Seed())
	if err != nil {
		return fmt.Errorf("the set does not hold: %w", err)
	}
	h.set.Store(next)
	h.metrics.Loaded(next.engine.Depths())
	return nil
}

// report returns the statistics of the run as they stand, with the sessions of the store.
func (h *Handler) report() metrics.Report {
	return h.metrics.Report(h.now(), h.store.Sessions())
}

// ServeHTTP answers one request: a request the tarpit leaves alone, or one that no route
// takes, or one that finds no place among the streams, gets the fast answer; every other
// is walked through its scenario and held on its answer. The line of the request is begun
// before any work and goes into the journal on the exit the request takes — the panic of
// the handler among them, with the error of the server; the log keeps the error itself.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s := h.set.Load()
	ip, agent := clientIP(r, s.trusted), r.UserAgent()
	e := h.begin(r, s, ip, agent)
	defer func() {
		// A panic in the handler costs the one request and never the server.
		if p := recover(); p != nil {
			h.log.Error("panic in the handler", "panic", p, "stack", string(debug.Stack()))
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			e.panicked()
			h.end(e)
		}
	}()

	if reason := s.leaves(ip, r); reason != "" {
		h.metrics.Excluded(reason)
		e.extracted(nil, shape(r))
		e.cameTo(journal.Excluded, reason)
		h.fast(w, r, s, e)
		return
	}
	if !s.limits.enter() {
		h.metrics.Rejected(reasonStreams)
		e.extracted(nil, shape(r))
		e.cameTo(journal.Rejected, reasonStreams)
		h.fast(w, r, s, e)
		return
	}
	h.metrics.Entered()
	defer h.metrics.Left()
	defer s.limits.leave()

	// A journal keeps the body of every request it takes; without one the body is read only
	// where a scenario matches against it.
	req := s.request(r, h.journaling || s.bodyWanted)
	e.read(r, req)
	sess := h.store.GetOrCreate(engine.Key(ip, agent, s.byAgent), ip, agent)
	track, route := s.engine.Route(sess, req)
	if track == nil {
		h.metrics.Fallback()
		e.extracted(nil, req)
		e.cameTo(journal.Fallback, "")
		h.fast(w, r, s, e)
		return
	}
	step := s.engine.Step(track, route, req)
	if step == nil {
		h.metrics.Fallback()
		e.extracted(nil, req)
		e.cameTo(journal.Fallback, "")
		h.fast(w, r, s, e)
		return
	}
	// A double is touched: the first touch of it by a session is an alarm, written at once —
	// whatever comes of the answer — with the scenario, the address and the agent.
	if step.Double && step.First {
		h.log.Warn("tripwire touched", "scenario", track.Scenario, "ip", ip, "agent", agent)
	}
	if step.State.WS != nil {
		h.stream(w, r, s, e, ip, sess, track, req, step)
		return
	}
	h.hold(w, r, s, e, ip, sess, track, req, step)
}

// fast answers a request that gets the fast answer — no scenario answered it — and ends
// its line in the journal.
func (h *Handler) fast(w http.ResponseWriter, r *http.Request, s *set, e *entry) {
	if e == nil {
		notFound(w, r, s.robots, s.notFoundPage)
		return
	}
	e.Status, e.Bytes = notFound(w, r, s.robots, s.notFoundPage)
	h.end(e)
}

// hold builds the answer of a step, gives it slowly to the client, and counts what came of
// it: into the metrics, into the session and into the journal.
func (h *Handler) hold(w http.ResponseWriter, r *http.Request, s *set, e *entry, ip string, sess *engine.Session,
	track *engine.Track, req *scenario.Request, step *engine.Step) {
	e.extracted(step.Guard, req)
	resp, kind, release, err := h.build(s, r, req, ip, step, h.now())
	if release != nil {
		defer release()
	}
	if err != nil {
		// An answer that got no memory in time is what the limits give under load, and the
		// counter carries it: logged as an error, a line a request would bury a real one.
		// The journal alone keeps the answer that could not be made for another reason.
		if errors.Is(err, errNoBudget) {
			h.metrics.Rejected(reasonBudget)
			h.log.Debug("build the answer", "err", err, "path", req.Path)
			e.cameTo(journal.Rejected, reasonBudget)
		} else {
			h.log.Error("build the answer", "err", err, "path", req.Path)
			e.cameTo(journal.Rejected, reasonBuild)
		}
		h.fast(w, r, s, e)
		return
	}

	// The answer may hold the client for as long as the longest hold and no more; the
	// deadline is the connection's and is taken off when the answer ended.
	controller := http.NewResponseController(w)
	_ = controller.SetWriteDeadline(h.now().Add(s.maxHold))
	defer func() { _ = controller.SetWriteDeadline(time.Time{}) }()
	result := tarpit.Serve(r.Context(), w, resp, s.delayScale, generator.NewRNG(engine.Seed(step.Seed, "delays")))

	estimated := tokens.Estimate(kind, result.BytesWritten)
	sess.Answered(result.BytesWritten, estimated, result.Held)
	h.metrics.Observe(metrics.Answer{
		Scenario: track.Scenario,
		State:    step.ID,
		Kind:     kind,
		Depth:    step.State.Depth,
		Deeper:   step.Deeper,
		Bytes:    result.BytesWritten,
		Tokens:   estimated,
		Held:     result.Held,
		Aborted:  result.Aborted,
		Tripwire: step.Double,
	})
	e.cameTo(journal.Answer, "")
	e.answered(step, track.Scenario, resp.Status, result, estimated)
	h.end(e)
}
