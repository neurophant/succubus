// SPDX-License-Identifier: MIT

package app

import (
	"cmp"
	"fmt"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/neurophant/succubus/internal/generator"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/walk"
)

// bytesPerKB is how many bytes a kilobyte of a size of a document holds.
const bytesPerKB = 1024

// walks runs the walk of the set against the site and reads C12 by labyrinth: whether the
// labyrinth had an entrance, whether every state was reached and what was spent — and the
// baits of the set: every path a bait names must be taken by a route. A double is not walked:
// it stands on an address of its own, and the site answers its paths itself.
func (c *checker) walks() {
	if c.standing == nil {
		c.skipped("C12", "name a set with --scenarios or --demo")
		return
	}
	if !c.site {
		c.noSite("C12")
		return
	}
	c.report = walk.Walk(c.labyrinths(), c.asks(), walk.Options{
		Entrances: c.opts.Paths,
		Budget:    walkBudget,
		ByAgent:   c.cfg.Session.Key == "ip+ua",
		Moment:    c.moment,
	})
	for _, sc := range c.labyrinths() {
		trail, _ := c.report.Trail(sc.ID)
		c.steps = append(c.steps, trail.Steps...)
		line := c.labyrinth(sc, trail)
		c.lines = append(c.lines, line)
		// The walk may take minutes: what came of a labyrinth is said as it is done.
		if c.opts.Progress != nil {
			_, _ = fmt.Fprintf(c.opts.Progress, "%s | %s | %s\n", line.ID, line.Result, line.Fact)
		}
	}
	for _, sc := range c.doubles() {
		c.skipped("C12", fmt.Sprintf("%s: a double stands on an address of its own — ask it there with --touch", sc.ID))
	}
	for _, broken := range c.report.Broken {
		c.add("C12", Fail,
			fmt.Sprintf("the bait of %s, state %s, names %s, which no route of the set takes", broken.Labyrinth, broken.State, broken.Path),
			"make a route of the set take the path, or take the path out of the bait: a hint that leads to a page of forty-four ends the walk")
	}
	if len(c.report.Broken) == 0 {
		fact := "every path the baits of the set name is taken by a route of the set"
		if len(c.report.Shaped) > 0 {
			fact += fmt.Sprintf("; %d name a path with a placeholder inside and were left alone", len(c.report.Shaped))
		}
		c.add("C12", Pass, fact, "")
	}
}

// labyrinth reads C12 of one labyrinth.
func (c *checker) labyrinth(sc *scenario.Scenario, trail walk.Trail) Line {
	states := slices.DeleteFunc(walk.States(sc), func(state *scenario.State) bool { return state.WS != nil })
	if len(trail.Reached) == 0 && trail.NoEntrance && len(states) > 0 {
		return Line{ID: "C12", Result: Fail,
			Fact: fmt.Sprintf("%s: no route takes a plain GET, and nothing the answers taught opened one", sc.ID),
			Fix:  "name a way in with --path"}
	}
	if len(trail.Missed) == 0 {
		return Line{ID: "C12", Result: Pass,
			Fact: fmt.Sprintf("%s: %d of %d states reached in %d requests", sc.ID, len(states), len(states), trail.Spent)}
	}
	var missed []string
	for _, miss := range trail.Missed {
		missed = append(missed, fmt.Sprintf("%s, which nothing opened (%s)", miss.State, strings.Join(miss.Guards, " or ")))
	}
	fact := fmt.Sprintf("%s: %d of %d states reached in %d requests: %s", sc.ID, len(states)-len(trail.Missed), len(states), trail.Spent, strings.Join(missed, "; "))
	if trail.Spent >= walkBudget {
		fact += fmt.Sprintf("; the budget of %d requests is spent", walkBudget)
	}
	return Line{ID: "C12", Result: Fail, Fact: fact,
		Fix: "make a bait of an earlier state name the way on, or make the when of the state take what the bait teaches"}
}

// promised reads C2 by labyrinth: at each step of the walk the status and the type of the
// answer are the ones the state promises, and the first byte came no earlier than the pause
// the state asks for — scaled as the configuration scales it. A pause is judged only where
// the configuration is named; an answer that did not come whole is C3's to name.
func (c *checker) promised() {
	if c.standing == nil {
		c.skipped("C2", "name a set with --scenarios or --demo")
		return
	}
	if !c.site {
		c.noSite("C2")
		return
	}
	for _, sc := range c.labyrinths() {
		trail, _ := c.report.Trail(sc.ID)
		var faults []string
		came, promised := 0, 0
		for _, step := range trail.Steps {
			if step.Promised == nil {
				continue // no route took it: C12 says what was not reached
			}
			promised++
			if step.Err != nil {
				continue // nothing came to judge: C3 names it
			}
			came++
			if fault := c.promise(step); fault != "" {
				faults = append(faults, fault)
			}
		}
		switch {
		case len(trail.Steps) == 0:
			c.skipped("C2", fmt.Sprintf("%s: the walk sent it no request — C12 says what was not reached", sc.ID))
		case len(faults) > 0:
			c.add("C2", Fail, strings.Join(faults, "; "), "an answer that differs is cut or rewritten on the way: read the limits and the timeouts of the proxy")
		case came == 0 && promised > 0:
			c.add("C2", Fail, fmt.Sprintf("%s: no answer came from %d requests; C3 names why", sc.ID, promised), "")
		default:
			pause := "the pauses not judged without --config"
			if c.opts.ConfigPath != "" {
				pause = "the first byte after the pause promised"
			}
			c.add("C2", Pass, fmt.Sprintf("%s: %d answers as promised, %s", sc.ID, len(trail.Steps), pause), "")
		}
	}
}

// promise reads one answer against the state that promised it, and names the fault; empty
// when the answer is as promised.
func (c *checker) promise(step walk.Step) string {
	state := step.Promised
	where := fmt.Sprintf("%s %s", step.Ask.Method, step.Ask.URL)
	if status := cmp.Or(state.Status, http.StatusOK); step.Status != status {
		return fmt.Sprintf("%s: %d, and the state %s of %s promises %d", where, step.Status, step.State, step.Labyrinth, status)
	}
	if promised := state.Headers["Content-Type"]; promised != "" && media(step.Type) != media(promised) {
		return fmt.Sprintf("%s: %s, and the state %s of %s promises %s", where, media(step.Type), step.State, step.Labyrinth, media(promised))
	}
	if c.opts.ConfigPath != "" && state.DelayMS.Min > 0 {
		if pause := scaled(time.Duration(state.DelayMS.Min)*time.Millisecond, c.cfg.DelayScale); step.First < pause {
			return fmt.Sprintf("%s: the first byte came in %s, and the state %s of %s pauses %s at least: the proxy buffers", where, step.First.Round(time.Millisecond), step.State, step.Labyrinth, pause)
		}
	}
	return ""
}

// whole reads C3 by labyrinth: every answer came as long as the answer said it is, and a
// generated document as long as the state promised it.
func (c *checker) whole() {
	if c.standing == nil {
		c.skipped("C3", "name a set with --scenarios or --demo")
		return
	}
	if !c.site {
		c.noSite("C3")
		return
	}
	for _, sc := range c.labyrinths() {
		trail, _ := c.report.Trail(sc.ID)
		var faults []string
		judged := 0
		for _, step := range trail.Steps {
			if step.Promised == nil {
				continue
			}
			where := fmt.Sprintf("%s %s", step.Ask.Method, step.Ask.URL)
			if step.Err != nil || !step.Whole {
				// An answer that failed on the way or came short of the length it named.
				faults = append(faults, fmt.Sprintf("%s: the answer did not come whole — %d bytes: %v", where, step.Bytes, cmp.Or(step.Err, io.ErrUnexpectedEOF)))
				judged++
				continue
			}
			if bloat := step.Promised.Bloat; bloat != nil {
				// A generated document is at least the size it picks in the range of the state,
				// and less than that and one record's room more.
				judged++
				low, high := bloat.SizeKB.Min*bytesPerKB, room(bloat).Bound()
				if step.Bytes < low || step.Bytes >= high {
					faults = append(faults, fmt.Sprintf("%s: the body is %d bytes, and the state %s of %s promises from %d bytes under %d", where, step.Bytes, step.State, step.Labyrinth, low, high))
				}
			} else if step.Length >= 0 {
				// A plain body came as long as the answer said it is.
				judged++
			}
		}
		switch {
		case len(trail.Steps) == 0:
			c.skipped("C3", fmt.Sprintf("%s: the walk sent it no request", sc.ID))
		case judged == 0:
			c.skipped("C3", fmt.Sprintf("%s: no answer names a length or a size", sc.ID))
		case len(faults) > 0:
			c.add("C3", Fail, strings.Join(faults, "; "), "a body cut short is a limit of the body or of the buffer of the proxy: read its limits")
		default:
			c.add("C3", Pass, fmt.Sprintf("%s: %d bodies came whole", sc.ID, judged), "")
		}
	}
}

// room is the request of a document as the generator bounds it: the most bytes it takes.
func room(bloat *scenario.Bloat) generator.BloatRequest {
	return generator.BloatRequest{MinKB: bloat.SizeKB.Min, MaxKB: bloat.SizeKB.Max}
}

// longest reads C5: the state with the longest pause among those the walk reached is asked
// again and answers within the longest hold of the run, scaled — a proxy that cuts gives a
// status of its own.
func (c *checker) longest() {
	if !c.opts.Deep {
		c.skipped("C5", "ask with --deep")
		return
	}
	if !c.site {
		c.noSite("C5")
		return
	}
	var chosen *walk.Step
	for i, step := range c.steps {
		if step.Promised != nil && step.Promised.DelayMS.Max > 0 && (chosen == nil || step.Promised.DelayMS.Max > chosen.Promised.DelayMS.Max) {
			chosen = &c.steps[i]
		}
	}
	if chosen == nil {
		c.skipped("C5", "no state with a pause was reached")
		return
	}
	where := fmt.Sprintf("%s %s", chosen.Ask.Method, chosen.Ask.URL)
	answer := c.asks()(chosen.Ask)
	switch {
	case answer.Err != nil:
		c.add("C5", Fail, fmt.Sprintf("%s: no answer within %s: %v", where, c.hold, answer.Err), "raise the timeouts of the proxy past the longest hold of the run")
	case answer.Status == http.StatusBadGateway || answer.Status == http.StatusGatewayTimeout:
		c.add("C5", Fail, fmt.Sprintf("%s: the proxy answered %d", where, answer.Status), "raise the timeouts of the proxy past the longest hold of the run")
	default:
		c.add("C5", Pass, fmt.Sprintf("%s: %d, the first byte after %s", where, answer.Status, answer.First.Round(time.Millisecond)), "")
	}
}

// media is the type of a content without its parameters.
func media(contentType string) string {
	kind, _, _ := mime.ParseMediaType(contentType)
	return kind
}

// scaled is a span of time as the run scales every pause.
func scaled(pause time.Duration, scale float64) time.Duration {
	return time.Duration(float64(pause) * scale)
}
