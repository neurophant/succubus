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
	for _, track := range sess.tracksByUse() {
		sc, known := e.byID[track.Scenario]
		if !known {
			continue
		}
		if route := matchingRoute(sc, req); route != nil {
			return track, route
		}
	}
	for _, sc := range e.ordered {
		if sess.track(sc.ID) != nil {
			continue
		}
		if route := matchingRoute(sc, req); route != nil {
			return sess.trackFor(sc.ID, Seed(sess.Seed, sc.ID), time.Now()), route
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
