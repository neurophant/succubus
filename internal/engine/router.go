// SPDX-License-Identifier: MIT

package engine

import (
	"time"

	"github.com/neurophant/succubus/internal/scenario"
)

// Route finds the scenario a request belongs to. A track the session already walks comes
// first, the most recently used before the others; then, among the scenarios the session
// does not walk, the first by priority and name whose route matches the request opens a
// track. Inside a scenario the first route in order wins, so a scenario names its
// specific paths before its general prefixes. Nil, when nothing matches: the caller then
// answers with its fallback.
func (e *Engine) Route(sess *Session, req *scenario.Request) (*Track, *scenario.Route) {
	sc, route := e.Look(sess, req)
	if sc == nil {
		return nil, nil
	}
	if track := sess.track(sc.ID); track != nil {
		return track, route
	}
	return sess.trackFor(sc.ID, Seed(sess.Seed, sc.ID), time.Now()), route
}

// Look says which scenario and which of its routes would take a request — read as Route
// reads it — and touches nothing: no track is made and none is counted as used. It lets a
// caller ask what the server would answer before sending anything.
func (e *Engine) Look(sess *Session, req *scenario.Request) (*scenario.Scenario, *scenario.Route) {
	for _, track := range sess.tracksByUse() {
		sc, known := e.byID[track.Scenario]
		if !known {
			continue
		}
		if route := matchingRoute(sc, req); route != nil {
			return sc, route
		}
	}
	for _, sc := range e.ordered {
		if sess.track(sc.ID) != nil {
			continue
		}
		if route := matchingRoute(sc, req); route != nil {
			return sc, route
		}
	}
	return nil, nil
}

// matchingRoute returns the first route of a scenario whose when matches the request, or
// nil when none does.
func matchingRoute(sc *scenario.Scenario, req *scenario.Request) *scenario.Route {
	for i := range sc.Routes {
		if sc.Routes[i].When.Match(req) {
			return &sc.Routes[i]
		}
	}
	return nil
}
