// SPDX-License-Identifier: MIT

package skeleton

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/neurophant/succubus/internal/scenario"
)

// wayOn is the line the bait of a labyrinth of a ring ends with: the entrance of the next one.
const wayOn = "; next: "

// Chain is a ring of labyrinths closed over the scenarios it was built from: the files to
// write, the lines that close the ring, the scenarios that stood out of it, and the ring as
// it loads — its scenarios and the warnings they loaded with.
type Chain struct {
	Files   []scenario.Source
	Links   []Link
	Skipped []string
	Set     *scenario.Result
}

// Link is one line of a ring: the bait of a state of one labyrinth names the entrance of the next.
type Link struct {
	Scenario string // the labyrinth whose bait carries the line
	State    string // the state whose document carries the bait
	To       string // the labyrinth the line names
	Entry    string // the path the line names
}

var errNoneToChain = errors.New("no scenario of the list can stand in a ring")

// Ring closes a ring over scenarios given as their bytes. The bait of the deepest document
// of each labyrinth — and of equal depth, the one that stands last in the file — receives the
// line that names the entrance of the next labyrinth, and the last names the first: an agent
// that follows the baits walks the ring without end. A labyrinth that carries no bait to lead
// on from, no route that names a path, or that the limits leave out of the set, stands out of
// the ring and is named among the skips. The identifiers stay; the bytes given stay. The ring
// is checked as one set before it returns — a bait that grew past the limit of the format
// refuses the ring — and a file that is no scenario of its own refuses it at once.
func Ring(sources []scenario.Source, limits scenario.Limits) (*Chain, error) {
	var members []*member
	chain := &Chain{}
	for _, source := range sources {
		res, err := scenario.Check([]scenario.Source{source}, limits)
		if err != nil {
			return nil, fmt.Errorf("%s stands in no ring, it is no scenario of its own: %w", source.Name, err)
		}
		if len(res.Scenarios) == 0 {
			// The check left the labyrinth out of the set and said why: one that reflects raw
			// where the limits forbid it stands in no ring.
			reasons := make([]string, len(res.Warnings))
			for i, warning := range res.Warnings {
				reasons[i] = warning.String()
			}
			chain.Skipped = append(chain.Skipped, fmt.Sprintf("%s: the limits leave it out of the set, and it stands out of the ring: %s",
				source.Name, strings.Join(reasons, "; ")))
			continue
		}
		sc := res.Scenarios[0]
		state, bait := deepestBait(sc)
		if bait == nil {
			chain.Skipped = append(chain.Skipped, fmt.Sprintf("%s: no state carries a document with a bait to lead on from; it stands out of the ring", sc.ID))
			continue
		}
		entry := entrance(sc)
		if entry == "" {
			chain.Skipped = append(chain.Skipped, fmt.Sprintf("%s: no route names a path to enter by; it stands out of the ring", sc.ID))
			continue
		}
		members = append(members, &member{source: source, sc: sc, state: state, bait: bait, entry: entry})
	}
	if len(members) == 0 {
		return nil, errNoneToChain
	}
	for i, from := range members {
		to := members[(i+1)%len(members)]
		text, err := scenario.ReplaceScalar(from.source.Data, from.bait, from.bait.Value+wayOn+to.entry)
		if err != nil {
			return nil, fmt.Errorf("%s, the bait of %s: %w", from.source.Name, from.state, err)
		}
		chain.Files = append(chain.Files, scenario.Source{Name: from.source.Name, Data: text})
		chain.Links = append(chain.Links, Link{Scenario: from.sc.ID, State: from.state, To: to.sc.ID, Entry: to.entry})
	}
	res, err := scenario.Check(chain.Files, limits)
	if err != nil {
		return nil, fmt.Errorf("the ring does not load: %w", err)
	}
	chain.Set = res
	return chain, nil
}

// member is a labyrinth of a ring: what it gives and where it is entered.
type member struct {
	source scenario.Source
	sc     *scenario.Scenario
	state  string
	bait   *yaml.Node
	entry  string
}

// deepestBait returns the state whose document carries the way on — the deepest one, and of
// equal depth the one that stands last in the file — with the node of its bait. A stream
// leads on from the first of its messages that carries a bait.
func deepestBait(sc *scenario.Scenario) (string, *yaml.Node) {
	states := sc.Node("states")
	if states == nil {
		return "", nil
	}
	var best string
	var bait *yaml.Node
	depth := -1
	for i := 0; i+1 < len(states.Content); i += 2 {
		id := states.Content[i].Value
		state := sc.States[id]
		if state == nil {
			continue
		}
		for _, at := range baitNodes(sc, id, state) {
			if at != nil && state.Depth >= depth {
				best, bait, depth = id, at, state.Depth
			}
		}
	}
	return best, bait
}

// baitNodes lists the nodes of the baits a state carries: the bait of its document, and the
// bait of the first document of its stream.
func baitNodes(sc *scenario.Scenario, id string, state *scenario.State) []*yaml.Node {
	var nodes []*yaml.Node
	if state.Bloat != nil && state.Bloat.Bait != "" {
		nodes = append(nodes, sc.Node("states", id, "bloat", "bait"))
	}
	if state.WS != nil {
		for j, message := range state.WS.Messages {
			if message.Bloat != nil && message.Bloat.Bait != "" {
				nodes = append(nodes, sc.Node("states", id, "websocket", "messages", strconv.Itoa(j), "bloat", "bait"))
				break
			}
		}
	}
	return nodes
}

// entrance is the path a labyrinth is entered by: the path of its first route that names
// one, or its prefix; a route that matches by a regular expression names no path.
func entrance(sc *scenario.Scenario) string {
	for _, route := range sc.Routes {
		if route.When.M == nil {
			continue
		}
		switch {
		case route.When.M.Path != "":
			return route.When.M.Path
		case route.When.M.PathPrefix != "":
			return route.When.M.PathPrefix
		}
	}
	return ""
}
