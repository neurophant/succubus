// SPDX-License-Identifier: MIT

package engine

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/neurophant/succubus/internal/scenario"
)

// Engine walks the sessions through a set of scenarios.
type Engine struct {
	ordered []*scenario.Scenario // by priority, the highest first; then by identifier
	byID    map[string]*scenario.Scenario
	site    map[string]uint64 // the seed of the names of every labyrinth it holds
}

// New returns an engine over a set of scenarios. The seed is the one the sessions derive
// from: the names of a labyrinth derive from it and from the identifier of the labyrinth,
// and are one for the labyrinth in the set — whatever the session, the state or the visit.
func New(scenarios []*scenario.Scenario, seed uint64) *Engine {
	e := &Engine{ordered: slices.Clone(scenarios), byID: map[string]*scenario.Scenario{}, site: map[string]uint64{}}
	slices.SortFunc(e.ordered, func(a, b *scenario.Scenario) int {
		if order := cmp.Compare(b.Priority, a.Priority); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})
	for _, sc := range e.ordered {
		e.byID[sc.ID] = sc
		e.site[sc.ID] = Seed(seed, "site", sc.ID)
	}
	return e
}

// Step is what one step of a track comes to: the state that answers the request, the rule
// that let the track there — nil when none had to — this visit's number of the state, the
// number of the next visit, the seed of the response and the seed of the names of the
// labyrinth. A step is the first of its track when the session had never touched its
// scenario; a step of a double says so. The step is handed to its caller as it was taken, so
// that a response is built from its own step and not from whatever a parallel request made
// of the track since.
type Step struct {
	State     *scenario.State
	ID        string // the identifier of the state that answers
	Guard     *scenario.Guard
	Visit     int
	VisitNext int
	Seed      uint64 // the seed of the response: its own, a function of the track, the state and the visit
	SiteSeed  uint64 // the seed of the names of the labyrinth: one for the labyrinth in the set
	Deeper    int    // how many depths the track reached for the first time with this step
	First     bool   // the first touch of the scenario by the session
	Double    bool   // the scenario is a double: every touch of it counts as an alarm
}

// Step takes a track one step: a route puts it on the route's target, and a track stepped
// without one goes on from where it stands; the first transition of that state whose when
// is absent or matches the request carries it on, and the state it stands on then counts
// the visit. The step tells how many depths the track reached for the first time: from one
// past the deepest it had reached to the depth of the state that answers — a track that
// jumps counts every depth it jumped over, and a track that had been this deep counts none.
// Nothing comes of a track that stands nowhere yet or whose scenario the engine no longer
// holds.
func (e *Engine) Step(track *Track, route *scenario.Route, req *scenario.Request) *Step {
	sc, known := e.byID[track.Scenario]
	if !known {
		return nil
	}
	track.mu.Lock()
	defer track.mu.Unlock()

	at := track.state
	state, guard := sc.States[at], (*scenario.Guard)(nil)
	if route != nil {
		at, state, guard = route.Goto, sc.States[route.Goto], &route.When
	}
	if state == nil {
		return nil
	}
	at, state, guard = carry(sc, at, state, guard, req)
	if state == nil {
		return nil
	}

	visit := track.visits[at] + 1
	first := track.steps == 0
	track.state = at
	track.visits[at] = visit
	track.steps++
	track.lastUsed.Store(time.Now().UnixNano())
	deeper := max(state.Depth-track.deepest, 0)
	track.deepest = max(track.deepest, state.Depth)
	return &Step{
		State:     state,
		ID:        at,
		Guard:     guard,
		Visit:     visit,
		VisitNext: visit + 1,
		Seed:      Seed(track.Seed, at, strconv.Itoa(visit)),
		SiteSeed:  e.site[sc.ID],
		Deeper:    deeper,
		First:     first,
		Double:    sc.Tripwire,
	}
}

// WouldStep says which state would answer a request — read as Step comes to it from the
// route Route takes — and touches nothing: the state of the route, carried on by the first
// transition of that state whose when is absent or takes the request. The scenario and the
// route come with the state; the scenario is nil when no route takes the request. It lets a
// caller ask what the server would answer before sending anything.
func (e *Engine) WouldStep(sess *Session, req *scenario.Request) (*scenario.Scenario, *scenario.Route, string) {
	sc, route := e.Look(sess, req)
	if sc == nil || sc.States[route.Goto] == nil {
		return nil, nil, ""
	}
	at, state, _ := carry(sc, route.Goto, sc.States[route.Goto], &route.When, req)
	if state == nil {
		return sc, route, ""
	}
	return sc, route, at
}

// carry reads where a request carries a track on from the state it stands on: the first
// transition of the state whose when is absent or takes the request, and else the state
// itself with the guard that led to it.
func carry(sc *scenario.Scenario, at string, state *scenario.State, guard *scenario.Guard, req *scenario.Request) (string, *scenario.State, *scenario.Guard) {
	for i := range state.Next {
		if transition := &state.Next[i]; transition.When == nil || transition.When.Match(req) {
			return transition.Goto, sc.States[transition.Goto], transition.When
		}
	}
	return at, state, guard
}

// Depths returns the depth of the deepest state of each scenario the engine holds.
func (e *Engine) Depths() map[string]int {
	depths := make(map[string]int, len(e.ordered))
	for _, sc := range e.ordered {
		depths[sc.ID] = sc.MaxDepth()
	}
	return depths
}
