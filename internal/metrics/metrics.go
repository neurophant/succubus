// SPDX-License-Identifier: MIT

// Package metrics counts what the tarpit did — the time it held its clients and the tokens
// it delivered to them — and reports it: to Prometheus, and as the document of the
// statistics. Nothing of it is a monetary value: the tool of the attacker is unknown, and
// time and tokens are what the tarpit can honestly count.
package metrics

import (
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/tokens"
)

// Build names the build of the tarpit: its version and the revision it was built from.
type Build struct {
	Version  string
	Revision string
}

// Answer is one answer of a scenario as it ended: what the client got, and for how long it
// was held — until the last byte or until it left.
type Answer struct {
	Scenario string
	State    string
	Kind     tokens.Kind
	Depth    int           // the depth of the state that answered
	Deeper   int           // how many depths the track reached for the first time with the step
	Bytes    uint64        // the bytes of the body written to the client
	Tokens   uint64        // the estimate of the tokens in those bytes
	Held     time.Duration // the time the answer held the client
	Aborted  bool          // the client left before the end
	Tripwire bool          // the scenario that answered is a double: the answer is a touch of it
}

// Connection is one connection over WebSocket as it ended: an answer of a state that
// streams, message after message — what the client took of them, by the sort of their
// content, and for how long the connection held it, until the hold ended it or until the
// client left.
type Connection struct {
	Scenario string
	State    string
	Depth    int       // the depth of the state that answered
	Deeper   int       // how many depths the track reached for the first time with its step
	Messages []Message // what the client took of the messages, one entry for each sort of content sent
	Held     time.Duration
	Aborted  bool // the client left before the hold ended
	Tripwire bool // the scenario that answered is a double: the connection is a touch of it
}

// Message is what a client took of the messages of one sort of content in a connection: their
// bytes, and the estimate of the tokens in those bytes.
type Message struct {
	Kind   tokens.Kind
	Bytes  uint64
	Tokens uint64
}

// amount is what was sent: bytes, and the estimate of their tokens.
type amount struct {
	bytes  uint64
	tokens uint64
}

// stateTally is what a scenario counted for the answers of one of its states.
type stateTally struct {
	answered    uint64
	aborted     uint64
	connections uint64 // the answers that were a connection over WebSocket
}

// tally is what the run counted for one scenario.
type tally struct {
	requests uint64                 // the answers of its states
	aborted  uint64                 // the answers the client cut
	bytes    uint64                 // the bytes of their bodies written to the clients
	tokens   uint64                 // the estimate of the tokens in those bytes
	held     time.Duration          // the time the answers held the clients
	deepest  int                    // the deepest depth an answer came from
	tripwire uint64                 // the answers a double gave: its touches
	states   map[string]*stateTally // by state
	kinds    map[tokens.Kind]amount // by the sort of the content
	depths   map[int]uint64         // the tracks that reached the depth, by depth
}

// Metrics is the registry of the run: it counts what the tarpit did and reports it — to
// Prometheus through Handler, and as the document of the statistics through Report. What is
// counted is what happened: bytes written, time held; and the places and the memory taken
// now are read from their own counts at the moment of a report.
type Metrics struct {
	build    Build
	seed     uint64
	started  time.Time
	store    func() engine.Counts // read whenever the store of sessions is reported
	handler  http.Handler
	streams  atomic.Int64 // the places among the streams taken now
	budget   atomic.Int64 // the memory under the generated bodies now, in bytes
	reloadOK atomic.Uint64
	reloadEr atomic.Uint64
	fallback atomic.Uint64

	mu        sync.Mutex
	scenarios map[string]*tally // by identifier
	depths    map[string]int    // the depth of the deepest state of each scenario loaded
	excluded  map[string]uint64 // by what told the tarpit to leave the request alone
	rejected  map[string]uint64 // by the limit that turned the request away
}

// New returns the metrics of a run: of the build stated, from its seed, reading the counts
// of the store of sessions through the function given.
func New(build Build, seed uint64, store func() engine.Counts) *Metrics {
	m := &Metrics{
		build:     build,
		seed:      seed,
		started:   time.Now(),
		store:     store,
		scenarios: map[string]*tally{},
		depths:    map[string]int{},
		excluded:  map[string]uint64{},
		rejected:  map[string]uint64{},
	}
	registry := prometheus.NewRegistry()
	registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		m,
	)
	m.handler = promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
	return m
}

// Handler serves the metrics to Prometheus: those of the tarpit, with those of the Go
// runtime and of the process beside them.
func (m *Metrics) Handler() http.Handler {
	return m.handler
}

// Observe counts one answer of a scenario as it ended, and the depths its track reached for
// the first time with its step; an answer of a double is counted as a touch of it.
func (m *Metrics) Observe(a Answer) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := m.tallyOf(a.Scenario)
	t.answered(a.State, a.Depth, a.Deeper, a.Held, a.Aborted)
	t.delivered(a.Kind, a.Bytes, a.Tokens)
	if a.Tripwire {
		t.tripwire++
	}
}

// Connected counts one connection over WebSocket as it ended: an answer of its state — the
// time it held, the leaving of the client, the depths its track reached for the first time
// — one connection of that state, and what the client took of its messages, by the sort of
// their content; a connection of a double is counted as a touch of it.
func (m *Metrics) Connected(c Connection) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := m.tallyOf(c.Scenario)
	t.answered(c.State, c.Depth, c.Deeper, c.Held, c.Aborted).connections++
	for _, sent := range c.Messages {
		t.delivered(sent.Kind, sent.Bytes, sent.Tokens)
	}
	if c.Tripwire {
		t.tripwire++
	}
}

// tallyOf returns what the run counted for a scenario, counting it from now when nothing
// was counted before.
func (m *Metrics) tallyOf(scenario string) *tally {
	t, known := m.scenarios[scenario]
	if !known {
		t = &tally{
			states: map[string]*stateTally{},
			kinds:  map[tokens.Kind]amount{},
			depths: map[int]uint64{},
		}
		m.scenarios[scenario] = t
	}
	return t
}

// answered counts one answer of a state — the time it held, whether the client cut it, and
// the depths the track reached for the first time — and returns what is counted for that
// state.
func (t *tally) answered(state string, depth, deeper int, held time.Duration, aborted bool) *stateTally {
	t.requests++
	t.held += held
	t.deepest = max(t.deepest, depth)
	s, known := t.states[state]
	if !known {
		s = &stateTally{}
		t.states[state] = s
	}
	s.answered++
	if aborted {
		t.aborted++
		s.aborted++
	}
	// A track that jumped over depths reached each of them.
	for reached := depth - deeper + 1; reached <= depth; reached++ {
		t.depths[reached]++
	}
	return s
}

// delivered counts what a client was sent, by the sort of its content: the bytes, and the
// estimate of their tokens.
func (t *tally) delivered(kind tokens.Kind, bytes, estimated uint64) {
	t.bytes += bytes
	t.tokens += estimated
	sent := t.kinds[kind]
	sent.bytes += bytes
	sent.tokens += estimated
	t.kinds[kind] = sent
}

// Fallback counts a request that no route took.
func (m *Metrics) Fallback() {
	m.fallback.Add(1)
}

// Excluded counts a request the tarpit left alone, by what told it to.
func (m *Metrics) Excluded(reason string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.excluded[reason]++
}

// Rejected counts a request turned away the fast way, by the limit that did it.
func (m *Metrics) Rejected(reason string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.rejected[reason]++
}

// Reloaded counts a load of the configuration and the scenarios: what loads is ok, what
// does not is an error.
func (m *Metrics) Reloaded(err error) {
	if err == nil {
		m.reloadOK.Add(1)
		return
	}
	m.reloadEr.Add(1)
}

// Loaded states what the run answers from since a load: how many scenarios, and the depth
// of the deepest state of each.
func (m *Metrics) Loaded(depths map[string]int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.depths = depths
}

// Entered counts a place among the streams taken; Left gives it back.
func (m *Metrics) Entered() { m.streams.Add(1) }

// Left gives back the place Entered counted.
func (m *Metrics) Left() { m.streams.Add(-1) }

// SetAside counts the memory taken under a generated body; Released gives it back.
func (m *Metrics) SetAside(bytes int64) { m.budget.Add(bytes) }

// Released gives back the memory SetAside counted.
func (m *Metrics) Released(bytes int64) { m.budget.Add(-bytes) }

// Streams returns the places among the streams taken now.
func (m *Metrics) Streams() int64 { return m.streams.Load() }

// Describe sends the descriptors of the metrics of the tarpit.
func (m *Metrics) Describe(ch chan<- *prometheus.Desc) {
	for _, desc := range descriptors {
		ch <- desc
	}
}

// Collect sends the metrics of the tarpit as they stand at the moment of the call.
func (m *Metrics) Collect(ch chan<- prometheus.Metric) {
	counts := m.store()
	m.mu.Lock()
	defer m.mu.Unlock()

	send(ch, buildDesc, prometheus.GaugeValue, 1, m.build.Version, m.build.Revision)
	send(ch, scenariosLoadedDesc, prometheus.GaugeValue, float64(len(m.depths)))
	send(ch, streamsActiveDesc, prometheus.GaugeValue, float64(m.streams.Load()))
	send(ch, budgetDesc, prometheus.GaugeValue, float64(m.budget.Load()))
	send(ch, fallbackDesc, prometheus.CounterValue, float64(m.fallback.Load()))
	send(ch, sessionsActiveDesc, prometheus.GaugeValue, float64(counts.Active))
	send(ch, sessionsDesc, prometheus.CounterValue, float64(counts.Created))
	send(ch, sessionsExpiredDesc, prometheus.CounterValue, float64(counts.Expired))
	send(ch, sessionsEvictedDesc, prometheus.CounterValue, float64(counts.Evicted))
	for reason, n := range m.excluded {
		send(ch, excludedDesc, prometheus.CounterValue, float64(n), reason)
	}
	for reason, n := range m.rejected {
		send(ch, rejectedDesc, prometheus.CounterValue, float64(n), reason)
	}
	for scenario, tracks := range counts.Tracks {
		send(ch, tracksActiveDesc, prometheus.GaugeValue, float64(tracks), scenario)
	}
	if n := m.reloadOK.Load(); n > 0 {
		send(ch, reloadDesc, prometheus.CounterValue, float64(n), "ok")
	}
	if n := m.reloadEr.Load(); n > 0 {
		send(ch, reloadDesc, prometheus.CounterValue, float64(n), "error")
	}
	for id, t := range m.scenarios {
		send(ch, holdDesc, prometheus.CounterValue, t.held.Seconds(), id)
		if t.aborted > 0 {
			send(ch, abortsDesc, prometheus.CounterValue, float64(t.aborted), id)
		}
		if t.tripwire > 0 {
			send(ch, tripwireDesc, prometheus.CounterValue, float64(t.tripwire), id)
		}
		for state, s := range t.states {
			if ended := s.answered - s.aborted; ended > 0 {
				send(ch, requestsDesc, prometheus.CounterValue, float64(ended), id, state, "ok")
			}
			if s.aborted > 0 {
				send(ch, requestsDesc, prometheus.CounterValue, float64(s.aborted), id, state, "aborted")
			}
			if s.connections > 0 {
				send(ch, connectionsDesc, prometheus.CounterValue, float64(s.connections), id, state)
			}
		}
		for kind, sent := range t.kinds {
			send(ch, bytesDesc, prometheus.CounterValue, float64(sent.bytes), id, kind.String())
			send(ch, tokensDesc, prometheus.CounterValue, float64(sent.tokens), id, kind.String())
		}
		for depth, tracks := range t.depths {
			send(ch, depthDesc, prometheus.CounterValue, float64(tracks), id, strconv.Itoa(depth))
		}
	}
}

// send hands one metric of the tarpit to the channel.
func send(ch chan<- prometheus.Metric, desc *prometheus.Desc, valueType prometheus.ValueType, value float64, labelValues ...string) {
	ch <- prometheus.MustNewConstMetric(desc, valueType, value, labelValues...)
}

// descriptors describes the metrics of the tarpit, in the order they are collected.
var descriptors = []*prometheus.Desc{
	buildDesc,
	scenariosLoadedDesc,
	streamsActiveDesc,
	budgetDesc,
	fallbackDesc,
	sessionsActiveDesc,
	sessionsDesc,
	sessionsExpiredDesc,
	sessionsEvictedDesc,
	excludedDesc,
	rejectedDesc,
	tracksActiveDesc,
	reloadDesc,
	holdDesc,
	abortsDesc,
	tripwireDesc,
	requestsDesc,
	connectionsDesc,
	bytesDesc,
	tokensDesc,
	depthDesc,
}

// The metrics of the tarpit: what each counts, and by what it is told apart.
var (
	buildDesc = prometheus.NewDesc(
		"succubus_build_info",
		"The build of the tarpit: its version and the revision it was built from.",
		[]string{"version", "revision"}, nil)
	scenariosLoadedDesc = prometheus.NewDesc(
		"succubus_scenarios_loaded",
		"The scenarios the run answers from.",
		nil, nil)
	streamsActiveDesc = prometheus.NewDesc(
		"succubus_streams_active",
		"The places among the streams taken by the answers being served.",
		nil, nil)
	budgetDesc = prometheus.NewDesc(
		"succubus_bloat_budget_in_use_bytes",
		"The memory set aside under the generated bodies being served.",
		nil, nil)
	fallbackDesc = prometheus.NewDesc(
		"succubus_fallback_requests_total",
		"The requests that no route of any scenario took.",
		nil, nil)
	sessionsActiveDesc = prometheus.NewDesc(
		"succubus_sessions_active",
		"The sessions the store keeps.",
		nil, nil)
	sessionsDesc = prometheus.NewDesc(
		"succubus_sessions_total",
		"The sessions made since the start.",
		nil, nil)
	sessionsExpiredDesc = prometheus.NewDesc(
		"succubus_sessions_expired_total",
		"The sessions removed after their lifetime passed.",
		nil, nil)
	sessionsEvictedDesc = prometheus.NewDesc(
		"succubus_sessions_evicted_total",
		"The sessions removed to make room for others.",
		nil, nil)
	excludedDesc = prometheus.NewDesc(
		"succubus_excluded_requests_total",
		"The requests the tarpit left alone, by what told it to.",
		[]string{"reason"}, nil)
	rejectedDesc = prometheus.NewDesc(
		"succubus_rejected_requests_total",
		"The requests turned away the fast way, by the limit that did it.",
		[]string{"reason"}, nil)
	tracksActiveDesc = prometheus.NewDesc(
		"succubus_tracks_active",
		"The tracks the live sessions walk, by scenario.",
		[]string{"scenario"}, nil)
	reloadDesc = prometheus.NewDesc(
		"succubus_config_reload_total",
		"The loads of the configuration and the scenarios, by their result.",
		[]string{"result"}, nil)
	holdDesc = prometheus.NewDesc(
		"succubus_hold_seconds_total",
		"The time the answers held the clients, by scenario.",
		[]string{"scenario"}, nil)
	abortsDesc = prometheus.NewDesc(
		"succubus_client_aborts_total",
		"The answers the client cut before their end, by scenario.",
		[]string{"scenario"}, nil)
	tripwireDesc = prometheus.NewDesc(
		"succubus_tripwire_requests_total",
		"The answers the doubles gave since the start, by scenario: a double is a scenario that carries the tripwire flag.",
		[]string{"scenario"}, nil)
	requestsDesc = prometheus.NewDesc(
		"succubus_requests_total",
		"The answers of the states of the scenarios, by scenario, state and result.",
		[]string{"scenario", "state", "result"}, nil)
	connectionsDesc = prometheus.NewDesc(
		"succubus_websocket_connections_total",
		"The connections over WebSocket, by scenario and state.",
		[]string{"scenario", "state"}, nil)
	bytesDesc = prometheus.NewDesc(
		"succubus_bytes_sent_total",
		"The bytes of the bodies of the answers written to the clients, by scenario and sort of content.",
		[]string{"scenario", "kind"}, nil)
	tokensDesc = prometheus.NewDesc(
		"succubus_tokens_estimated_total",
		"The estimate of the tokens in the bytes sent, by scenario and sort of content.",
		[]string{"scenario", "kind"}, nil)
	depthDesc = prometheus.NewDesc(
		"succubus_depth_reached_total",
		"The tracks that reached a depth for the first time, by scenario and depth.",
		[]string{"scenario", "depth"}, nil)
)
