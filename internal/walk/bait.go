// SPDX-License-Identifier: MIT

package walk

import (
	"fmt"
	"net/http"

	"github.com/neurophant/succubus/internal/scenario"
)

// baits reads the baits of the set: every path a bait names must be taken by a route of the
// set — asked of the mirror from a session that walked nothing — and a path a placeholder
// stands in is a shape the bait names, not a way: it is left alone and named.
func (w *walker) baits() (broken []Broken, shaped []string) {
	fresh := w.store.GetOrCreate(agentPrefix+"baits", address, agentPrefix+"baits")
	for _, sc := range w.set {
		for _, id := range sortedStates(sc, func(*scenario.State) bool { return true }) {
			for _, bait := range baitsOf(sc.States[id], id) {
				for _, spot := range spots(bait.text) {
					if spot.shaped {
						shaped = append(shaped, fmt.Sprintf("%s, %s: %s", sc.ID, bait.where, spot.text))
						continue
					}
					path := tidy(spot.text)
					ask := Ask{Method: http.MethodGet, URL: path}
					if track, _ := w.engine.Route(fresh, shape(ask)); track == nil {
						broken = append(broken, Broken{Labyrinth: sc.ID, State: bait.where, Path: path})
					}
				}
			}
		}
	}
	return broken, shaped
}

// baitsOf are the baits a state carries: the one of its generated document, and the ones of
// the generated documents among the messages of its stream.
func baitsOf(state *scenario.State, id string) []struct{ where, text string } {
	var baits []struct{ where, text string }
	if state.Bloat != nil {
		baits = append(baits, struct{ where, text string }{id, state.Bloat.Bait})
	}
	if state.WS != nil {
		for j, message := range state.WS.Messages {
			if message.Bloat != nil {
				baits = append(baits, struct{ where, text string }{fmt.Sprintf("%s, message %d", id, j+1), message.Bloat.Bait})
			}
		}
	}
	return baits
}
