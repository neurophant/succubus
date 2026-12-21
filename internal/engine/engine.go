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
}

// New returns an engine over a set of scenarios.
func New(scenarios []*scenario.Scenario) *Engine {
	e := &Engine{ordered: slices.Clone(scenarios), byID: map[string]*scenario.Scenario{}}
	slices.SortFunc(e.ordered, func(a, b *scenario.Scenario) int {
		if order := cmp.Compare(b.Priority, a.Priority); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})
	for _, sc := range e.ordered {
		e.byID[sc.ID] = sc
	}
	return e
}

// Step is what one step of a track comes to: the state that answers the request, the rule
// that let the track there — nil when none had to — this visit's number of the state, the
// number of the next visit, and the seed of the response. A step is the first of its track
// when the session had never touched its scenario; a step of a double says so. The step is
// handed to its caller as it was taken, so that a response is built from its own step and
// not from whatever a parallel request made of the track since.
type Step struct {
	State     *scenario.State
	ID        string // the identifier of the state that answers
	Guard     *scenario.Guard
	Visit     int
	VisitNext int
	Seed      uint64
	Deeper    int  // how many depths the track reached for the first time with this step
	First     bool // the first touch of the scenario by the session
	Double    bool // the scenario is a double: every touch of it counts as an alarm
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
	for i := range state.Next {
		transition := &state.Next[i]
		if transition.When == nil || transition.When.Match(req) {
			at, state, guard = transition.Goto, sc.States[transition.Goto], transition.When
			break
		}
	}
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
		Deeper:    deeper,
		First:     first,
		Double:    sc.Tripwire,
	}
}

// Depths returns the depth of the deepest state of each scenario the engine holds.
func (e *Engine) Depths() map[string]int {
	depths := make(map[string]int, len(e.ordered))
	for _, sc := range e.ordered {
		depths[sc.ID] = sc.MaxDepth()
	}
	return depths
}
