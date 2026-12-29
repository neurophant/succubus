// SPDX-License-Identifier: MIT

// Package walk walks the labyrinths of a set the way an attacker does: from an entrance, by
// what the answers teach — the paths, the parameters, the tokens and the forms a body holds —
// and by what a when itself takes where nothing teaches it. A mirror of the server stands by
// the walk: it says which state would answer a request before the request is sent, and which
// answered after.
package walk

import (
	"cmp"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/scenario"
)

// agentPrefix opens the user agent of a walk: every labyrinth goes under a user agent of its
// own, made of this prefix, its identifier and the moment the check started.
const agentPrefix = "succubus-check/"

// address is where a walk comes from, as the mirror of the server sees it.
const address = "127.0.0.1"

// Options are what the walks of a set are given.
type Options struct {
	Entrances []string // the paths named as entrances; a labyrinth no plain route takes is asked them
	Budget    int      // the live requests one labyrinth may spend: as many as an attacker is given
	ByAgent   bool     // whether the server tells sessions apart by the user agent too
	Moment    string   // the moment the check started, in hexadecimal; it ends the user agent of every walk
}

// Ask is one request of a walk: where it goes, what it carries and under which user agent.
type Ask struct {
	Method string
	URL    string // the path with its query, as a client asks for it
	Header http.Header
	Body   []byte
	Agent  string
}

// key names an ask among the asks of a when: the same ask is made once.
func (a Ask) key() string {
	return fmt.Sprintf("%s %s %s %s %q", a.Method, a.URL, a.Header, a.Body, a.Agent)
}

// Answer is what came back to an ask.
type Answer struct {
	Status   int
	Type     string // the type of the content as the answer names it; empty when it names none
	Location string // where the answer sends the client, when it sends it
	Body     []byte
	Length   int64         // the length the answer names its body; below zero when it names none
	First    time.Duration // from the ask to the first byte of the answer
	Whole    bool          // the body came as long as the answer said it is
	Err      error         // why the answer never came, or came short
}

// Send takes an ask to the living server and returns what came back.
type Send func(Ask) Answer

// Step is one live request of a walk and what came of it: what the mirror says answered, and
// what the server answered.
type Step struct {
	Ask       Ask
	Labyrinth string // the labyrinth walked when the request was made
	State     string // the state the mirror says answered; empty when no route took the ask
	Promised  *scenario.State
	Status    int
	Type      string
	First     time.Duration
	Bytes     int
	Length    int64 // the length the answer names its body; below zero when it names none
	Whole     bool
	Err       error
}

// Miss is a state a walk never reached, with the whens that lead to it as the file writes
// them.
type Miss struct {
	State  string
	Guards []string
}

// Trail is what came of the walk of one labyrinth.
type Trail struct {
	Labyrinth  string
	Steps      []Step   // the live requests made for the labyrinth, in their order
	Reached    []string // the states reached, in the order of reaching
	Missed     []Miss
	Spent      int  // the live requests spent on the labyrinth
	NoEntrance bool // no route takes a plain GET of a literal path, and no entrance was named
}

// Broken is a path a bait names that no route of the set takes.
type Broken struct {
	Labyrinth string
	State     string
	Path      string
}

// Report is what came of the walks of a set.
type Report struct {
	Trails []Trail  // one by labyrinth of the set, in the order of the set
	Broken []Broken // the paths the baits name and the set takes not
	Shaped []string // the paths the baits name with a placeholder inside, as the baits write them
}

// Trail returns the walk of a labyrinth.
func (r Report) Trail(labyrinth string) (Trail, bool) {
	for _, trail := range r.Trails {
		if trail.Labyrinth == labyrinth {
			return trail, true
		}
	}
	return Trail{}, false
}

// Walk walks every labyrinth of the set against the living server. Each labyrinth goes in a
// session of its own — under a user agent of its own, where the server tells sessions apart
// by it — and enters by the first route that takes a plain GET of a literal path, or by the
// entrances named. From every answer the walk learns the paths, the parameters, the tokens
// and the forms it holds, and makes for every state not yet reached a request by each when
// that leads there. A request goes to the living server only when the mirror says the state
// would answer it, and goes once. A labyrinth stops when every state is reached, when nothing
// is left to try, or when its budget is spent. A state that streams over WebSocket is not
// walked: a plain request never opens it. The baits of the set are read at the end: a path a
// bait names must be taken by a route of the set.
func Walk(set []*scenario.Scenario, send Send, opts Options) Report {
	w := &walker{
		set:      set,
		engine:   engine.New(set, 1),
		store:    engine.NewStore(engine.StoreOptions{}),
		opts:     opts,
		send:     send,
		learned:  map[Gift]bool{},
		reached:  map[string]map[string]bool{},
		ways:     map[string]map[string]string{},
		order:    map[string][]string{},
		spent:    map[string]int{},
		trails:   map[string]*Trail{},
		sessions: map[string]*engine.Session{},
		byID:     map[string]*scenario.Scenario{},
	}
	for _, sc := range set {
		w.reached[sc.ID], w.ways[sc.ID] = map[string]bool{}, map[string]string{}
		w.trails[sc.ID], w.byID[sc.ID] = &Trail{Labyrinth: sc.ID}, sc
	}
	report := Report{}
	for _, sc := range set {
		report.Trails = append(report.Trails, *w.walk(sc))
	}
	report.Broken, report.Shaped = w.baits()
	return report
}

// walker is the state of the walks of a set: the mirror, what the answers taught, and where
// every labyrinth stands.
type walker struct {
	set      []*scenario.Scenario
	engine   *engine.Engine
	store    *engine.Store
	opts     Options
	send     Send
	gifts    []Gift
	learned  map[Gift]bool
	reached  map[string]map[string]bool
	ways     map[string]map[string]string // by labyrinth, the request that reached each state first
	order    map[string][]string          // by labyrinth, the states in the order of reaching
	spent    map[string]int
	trails   map[string]*Trail
	sessions map[string]*engine.Session
	byID     map[string]*scenario.Scenario
}

// walk walks one labyrinth and returns its trail.
func (w *walker) walk(sc *scenario.Scenario) *Trail {
	trail := w.trails[sc.ID]
	if len(w.reached[sc.ID]) == 0 {
		entrances := []string{plainEntrance(sc)}
		if entrances[0] == "" {
			entrances = w.opts.Entrances
		}
		for _, path := range entrances {
			if !w.left(sc.ID) {
				break
			}
			w.ask(sc.ID, Ask{Method: http.MethodGet, URL: path, Agent: w.agent(sc.ID)})
		}
	}
	targets := targets(sc)
	tried := map[*scenario.Guard]map[string]bool{}
	// A round asks of every state not reached what no round asked before, and learns from
	// what came back; a round that sent nothing ends the walk.
	for w.left(sc.ID) && w.try(sc, targets, tried) > 0 {
		continue
	}
	return w.close(sc, trail, targets)
}

// try sends, for every state of the list not reached, the requests its whens take and that
// were not sent yet, and returns how many it sent. It leaves a state alone once it is
// reached, and the whole round once the budget is spent.
func (w *walker) try(sc *scenario.Scenario, targets []string, tried map[*scenario.Guard]map[string]bool) int {
	sent := 0
	for _, target := range targets {
		if w.reached[sc.ID][target] || !w.left(sc.ID) {
			continue
		}
		for _, to := range w.leads(sc, target) {
			for _, ask := range w.opens(sc.ID, to, target) {
				if tried[to.guard] == nil {
					tried[to.guard] = map[string]bool{}
				}
				key := ask.key()
				if tried[to.guard][key] {
					continue
				}
				tried[to.guard][key] = true
				ask.Agent = w.agent(sc.ID)
				w.ask(sc.ID, ask)
				sent++
				if w.reached[sc.ID][target] || !w.left(sc.ID) {
					return sent
				}
			}
		}
	}
	return sent
}

// close reads the trail of a labyrinth as its walk ended: the states reached and in their
// order, the states missed with the whens that lead to them, the requests spent, and whether
// the labyrinth had an entrance at all.
func (w *walker) close(sc *scenario.Scenario, trail *Trail, targets []string) *Trail {
	trail.Reached, trail.Spent = w.order[sc.ID], w.spent[sc.ID]
	trail.NoEntrance = plainEntrance(sc) == "" && len(w.opts.Entrances) == 0
	for _, target := range targets {
		if w.reached[sc.ID][target] {
			continue
		}
		miss := Miss{State: target}
		for _, to := range w.leads(sc, target) {
			miss.Guards = append(miss.Guards, describe(to.guard))
		}
		trail.Missed = append(trail.Missed, miss)
	}
	return trail
}

// ask sends a request to the living server, passes it through the mirror, learns what the
// answer teaches and charges the request to the labyrinth walked.
func (w *walker) ask(labyrinth string, ask Ask) Step {
	answer := w.send(ask)
	step := Step{Ask: ask, Labyrinth: labyrinth, Status: answer.Status, Type: answer.Type, First: answer.First,
		Bytes: len(answer.Body), Length: answer.Length, Whole: answer.Whole, Err: answer.Err}
	if track, taken := w.step(labyrinth, ask); taken != nil {
		step.Labyrinth, step.State, step.Promised = track.Scenario, taken.ID, taken.State
		if taken.State.WS == nil {
			w.reached[track.Scenario][taken.ID] = true
			if _, known := w.ways[track.Scenario][taken.ID]; !known {
				w.ways[track.Scenario][taken.ID] = ask.URL
				w.order[track.Scenario] = append(w.order[track.Scenario], taken.ID)
			}
		}
	}
	// What the answer teaches stands in its body and in the path it sends the client to.
	for _, gift := range append(gifts(string(answer.Body)), gifts(answer.Location)...) {
		if !w.learned[gift] {
			w.learned[gift] = true
			w.gifts = append(w.gifts, gift)
		}
	}
	w.spent[labyrinth]++
	w.trails[labyrinth].Steps = append(w.trails[labyrinth].Steps, step)
	return step
}

// step passes an ask through the engine as the server does — the route, then the step — and
// returns the track it walked and the step taken; the step is nil when no route took the ask.
func (w *walker) step(labyrinth string, ask Ask) (*engine.Track, *engine.Step) {
	req := shape(ask)
	track, route := w.engine.Route(w.session(labyrinth), req)
	if track == nil {
		return nil, nil
	}
	return track, w.engine.Step(track, route, req)
}

// session returns the session of the mirror a labyrinth is walked in: one by labyrinth where
// the server tells sessions apart by the user agent, and one for the whole walk where it
// does not.
func (w *walker) session(labyrinth string) *engine.Session {
	agent := w.agent(labyrinth)
	key := engine.Key(address, agent, w.opts.ByAgent)
	if sess, known := w.sessions[key]; known {
		return sess
	}
	sess := w.store.GetOrCreate(key, address, agent)
	w.sessions[key] = sess
	return sess
}

// agent is the user agent a labyrinth is walked under.
func (w *walker) agent(labyrinth string) string {
	return agentPrefix + labyrinth + "-" + w.opts.Moment
}

// left says whether the labyrinth has requests left of its budget.
func (w *walker) left(labyrinth string) bool {
	return w.spent[labyrinth] < w.opts.Budget
}

// scenario returns a labyrinth of the set by its identifier.
func (w *walker) scenario(id string) *scenario.Scenario {
	return w.byID[id]
}

// orderOf returns the states of a labyrinth reached, the shallower first and by name.
func (w *walker) orderOf(labyrinth string) []string {
	sc := w.scenario(labyrinth)
	ids := slices.Clone(w.order[labyrinth])
	slices.SortFunc(ids, func(a, b string) int {
		return cmp.Or(cmp.Compare(sc.States[a].Depth, sc.States[b].Depth), strings.Compare(a, b))
	})
	return ids
}

// plainEntrance returns the path of the first route of a labyrinth that takes a plain GET of
// a literal path — a when of a method and a path alone; empty when no route does.
func plainEntrance(sc *scenario.Scenario) string {
	for i := range sc.Routes {
		m := sc.Routes[i].When.M
		if m == nil || m.Path == "" || (m.Method != "" && !strings.EqualFold(m.Method, http.MethodGet)) {
			continue
		}
		if *m == (scenario.Matcher{Method: m.Method, Path: m.Path}) {
			return m.Path
		}
	}
	return ""
}

// States returns the states of a labyrinth a walk counts — every state but the ones that
// stream over WebSocket — the shallower first and by name.
func States(sc *scenario.Scenario) []*scenario.State {
	var states []*scenario.State
	for _, id := range targets(sc) {
		states = append(states, sc.States[id])
	}
	return states
}

// Streams returns the states of a labyrinth that stream over WebSocket, the shallower first
// and by name.
func Streams(sc *scenario.Scenario) []*scenario.State {
	var states []*scenario.State
	for _, id := range sortedStates(sc, func(state *scenario.State) bool { return state.WS != nil }) {
		states = append(states, sc.States[id])
	}
	return states
}

// targets returns the identifiers of the states a walk counts — every state but the ones
// that stream over WebSocket.
func targets(sc *scenario.Scenario) []string {
	return sortedStates(sc, func(state *scenario.State) bool { return state.WS == nil })
}

// sortedStates returns the identifiers of the states of a labyrinth that keep asks for, the
// shallower first and by name.
func sortedStates(sc *scenario.Scenario, keep func(*scenario.State) bool) []string {
	var ids []string
	for id, state := range sc.States {
		if keep(state) {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b string) int {
		return cmp.Or(cmp.Compare(sc.States[a].Depth, sc.States[b].Depth), strings.Compare(a, b))
	})
	return ids
}

// shape is an ask as the engine reads a request.
func shape(ask Ask) *scenario.Request {
	req := &scenario.Request{Method: ask.Method, Header: ask.Header, Body: ask.Body}
	if u, err := url.Parse(ask.URL); err == nil {
		req.Path, req.RawQuery, req.Values = u.Path, u.RawQuery, u.Query()
	} else {
		req.Path = ask.URL
	}
	return req
}

// pathOf is the path of a way without its query.
func pathOf(way string) string {
	path, _, _ := strings.Cut(way, "?")
	return path
}
