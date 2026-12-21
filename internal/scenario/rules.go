// SPDX-License-Identifier: MIT

package scenario

import (
	"regexp"

	"go.yaml.in/yaml/v3"
)

// The identifier of a scenario, as the format fixes it: lowercase letters, digits and dashes.
var idRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{2,63}$`)

// ValidID reports whether an identifier is one the format gives a scenario.
func ValidID(id string) bool { return idRe.MatchString(id) }

// A CVE reference, as the format fixes it: the prefix, four digits of the year and four or more
// of the sequence.
var cveRe = regexp.MustCompile(`^CVE-\d{4}-\d{4,}$`)

// The status a state answers with. RFC 9110, Section 15, names the classes of status codes from
// Informational 1xx to Server Error 5xx; an informational code is no answer of a scenario, so
// the bounds are those of the remaining classes. The status of a state that gives none is
// 200 OK (RFC 9110, Section 15.3.1).
const (
	minStatus     = 200
	maxStatus     = 599
	defaultStatus = 200
)

// finding notes an issue of a load at the line it was made at: an error or a warning.
type finding func(line int, rule, format string, args ...any)

// validate applies the rules of one scenario to it and returns its errors and warnings; the
// regular expressions of the scenario are compiled on the way.
func (s *site) validate(sc *Scenario, limits Limits) (errs, warns []*Issue) {
	fail := func(line int, rule, format string, args ...any) {
		errs = append(errs, s.issue(line, rule, format, args...))
	}
	warn := func(line int, rule, format string, args ...any) {
		warns = append(warns, s.issue(line, rule, format, args...))
	}

	if !ValidID(sc.ID) {
		fail(lineOf(child(s.root, "id")), "E1", "id %q does not match %s", sc.ID, idRe)
	}
	if sc.Name == "" {
		fail(lineOf(child(s.root, "name")), "E2", "name is empty")
	}
	if len(sc.Routes) == 0 {
		fail(lineOf(s.routes()), "E3", "routes are empty")
	}
	if len(sc.States) == 0 {
		fail(lineOf(s.states()), "E3", "states are empty")
	}
	// A slot stands nowhere in a scenario of a run (E16): the file came from a skeleton, and
	// nobody filled the slot.
	for _, standing := range SlotsOf(s.root) {
		fail(standing.Node.Line, "E16", "slot [[%s]] is not filled: put its value in its place", standing.Name)
	}
	cves := child(s.root, "cve")
	for i, cve := range sc.CVE {
		if !cveRe.MatchString(cve) {
			fail(lineOf(entry(cves, i)), "E13", "cve %q does not match %s", cve, cveRe)
		}
	}

	targets := map[string]bool{}
	for i := range sc.Routes {
		route := &sc.Routes[i]
		node := entry(s.routes(), i)
		if err := route.When.compile(); err != nil {
			fail(lineOf(node), "E4", "route %d: %v", i+1, err)
		}
		switch {
		case route.When.empty():
			fail(lineOf(node), "E3", "route %d: when is required, a matcher with a field or a regular expression", i+1)
		case route.When.M != nil && route.When.M.empty():
			fail(lineOf(node), "E3", "route %d: the matcher carries no field", i+1)
		}
		if _, ok := sc.States[route.Goto]; ok {
			targets[route.Goto] = true
		} else {
			fail(lineOf(child(node, "goto")), "E5", "route %d: goto %q names no state", i+1, route.Goto)
		}
	}

	for id, state := range sc.States {
		node := s.state(id)
		field := func(key string) *yaml.Node { return child(node, key) }
		if state.WS != nil {
			// A stream stands in the place of the answer: its rules are its own.
			checkStream(id, state, node, limits, fail, warn)
			continue
		}
		if state.Status != 0 && (state.Status < minStatus || state.Status > maxStatus) {
			fail(lineOf(field("status")), "E9", "state %s: status %d is outside %d to %d", id, state.Status, minStatus, maxStatus)
		}
		switch {
		case state.Body != nil && state.Bloat != nil:
			fail(lineOf(field("bloat")), "E6", "state %s: body and bloat are both set; exactly one of them is allowed", id)
		case state.Body == nil && state.Bloat == nil:
			fail(lineOf(node), "E6", "state %s: neither body nor bloat is set", id)
		}
		checkBloat("state "+id, state.Bloat, field("bloat"), limits, fail, warn)
		if limits.MaxHoldMS > 0 && state.DelayMS.Max > limits.MaxHoldMS {
			fail(lineOf(field("delay_ms")), "E10", "state %s: delay_ms %d exceeds the hold limit of %d", id, state.DelayMS.Max, limits.MaxHoldMS)
		}
		if stream := state.Stream; stream != nil {
			if stream.ChunkBytes < 1 {
				fail(lineOf(child(field("stream"), "chunk_bytes")), "E10", "state %s: chunk_bytes is at least 1", id)
			}
			if limits.MaxHoldMS > 0 && stream.ChunkDelayMS.Max > limits.MaxHoldMS {
				fail(lineOf(child(field("stream"), "chunk_delay_ms")), "E10", "state %s: chunk_delay_ms %d exceeds the hold limit of %d", id, stream.ChunkDelayMS.Max, limits.MaxHoldMS)
			}
		}
		s.checkReflect(id, state, node, fail, warn)
		for _, text := range stateTexts(node, state) {
			for _, name := range UnknownPlaceholders(text.value) {
				fail(lineOf(text.node), "E11", "state %s: unknown placeholder {{%s}}", id, name)
			}
		}
		next := field("next")
		for j := range state.Next {
			transition := &state.Next[j]
			line := lineOf(entry(next, j))
			if transition.When != nil {
				if err := transition.When.compile(); err != nil {
					fail(line, "E4", "state %s: %v", id, err)
				}
				if transition.When.empty() || (transition.When.M != nil && transition.When.M.empty()) {
					fail(line, "E3", "state %s: transition %d: when is a matcher with a field or a regular expression", id, j+1)
				}
			}
			if _, ok := sc.States[transition.Goto]; !ok {
				fail(line, "E5", "state %s: transition %d: goto %q names no state", id, j+1, transition.Goto)
			}
			if transition.When == nil && targets[id] {
				fail(line, "E8", "state %s is a route target: its unconditional next would never let it answer", id)
			}
		}
	}
	return errs, warns
}

// text is a template of a state with the node it was read from.
type text struct {
	value string
	node  *yaml.Node
}

// stateTexts lists the templates a state carries: its body, its header values and its bait.
func stateTexts(node *yaml.Node, state *State) []text {
	var texts []text
	if state.Body != nil {
		texts = append(texts, text{*state.Body, child(node, "body")})
	}
	headers := child(node, "headers")
	for name, value := range state.Headers {
		texts = append(texts, text{value, child(headers, name)})
	}
	if state.Bloat != nil {
		texts = append(texts, text{state.Bloat.Bait, child(child(node, "bloat"), "bait")})
	}
	return texts
}

// resolveDefaults fills the status a state has without giving one; a stream answers with the
// switching of the protocol alone and takes no default.
func (s *site) resolveDefaults(sc *Scenario) {
	for _, state := range sc.States {
		if state.Status == 0 && state.WS == nil {
			state.Status = defaultStatus
		}
	}
}
