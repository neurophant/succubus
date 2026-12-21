// SPDX-License-Identifier: MIT

package scenario

// resolveDepth fills the depth of every state with the depth it was given or, otherwise, the
// fewest transitions that lead to it from a route target, which has depth zero. It warns of a
// state that nothing leads to, and of a given depth lower than the depth of a state a transition
// leads from.
func (s *site) resolveDepth(sc *Scenario) (warns []*Issue) {
	warn := func(line int, rule, format string, args ...any) {
		warns = append(warns, s.issue(line, rule, format, args...))
	}
	targets := map[string]bool{}
	for _, route := range sc.Routes {
		targets[route.Goto] = true
	}
	given := map[string]bool{}
	for id, state := range sc.States {
		given[id] = s.stateField(id, "depth") != nil
		if !given[id] {
			state.Depth = -1
			if targets[id] {
				state.Depth = 0
			}
		}
	}
	for changed := true; changed; {
		changed = false
		for _, state := range sc.States {
			if state.Depth < 0 {
				continue
			}
			for _, transition := range state.Next {
				to := sc.States[transition.Goto]
				if to == nil || given[transition.Goto] || targets[transition.Goto] {
					continue
				}
				if to.Depth < 0 || to.Depth > state.Depth+1 {
					to.Depth = state.Depth + 1
					changed = true
				}
			}
		}
	}
	for id, state := range sc.States {
		if state.Depth < 0 {
			warn(lineOf(s.state(id)), "W1", "state %s: nothing leads to it", id)
		}
	}
	for id, state := range sc.States {
		if state.Depth < 0 {
			continue
		}
		for _, transition := range state.Next {
			to := sc.States[transition.Goto]
			if to != nil && given[transition.Goto] && to.Depth < state.Depth {
				warn(lineOf(s.state(transition.Goto)), "W4", "state %s: depth %d is less than the depth %d it is led to from %s", transition.Goto, to.Depth, state.Depth, id)
			}
		}
	}
	return warns
}

// MaxDepth is the greatest depth of the states of a scenario.
func (sc *Scenario) MaxDepth() int {
	var deepest int
	for _, state := range sc.States {
		if state.Depth > deepest {
			deepest = state.Depth
		}
	}
	return deepest
}
