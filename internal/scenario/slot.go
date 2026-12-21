// SPDX-License-Identifier: MIT

package scenario

import (
	"regexp"
	"strconv"

	"go.yaml.in/yaml/v3"
)

// A slot, as a skeleton leaves it in the body of a scenario: a name in double square brackets.
// The name is a word of letters, digits, dashes and underscores, so that a list inside a list
// of a JSON document is never taken for a slot.
var slotRe = regexp.MustCompile(`\[\[([A-Za-z][A-Za-z0-9_-]*)\]\]`)

// UnfilledSlots lists, in the order of the text, the slots a text carries.
func UnfilledSlots(text string) []string {
	var names []string
	for _, match := range slotRe.FindAllStringSubmatch(text, -1) {
		names = append(names, match[1])
	}
	return names
}

// Standing is a slot a document carries, with the node it stands in.
type Standing struct {
	Name string
	Node *yaml.Node
}

// SlotsOf lists the slots a document carries — its keys and its values alike — in the order
// of the document.
func SlotsOf(root *yaml.Node) []Standing {
	var standing []Standing
	for _, node := range scalars(root) {
		for _, name := range UnfilledSlots(node.Value) {
			standing = append(standing, Standing{Name: name, Node: node})
		}
	}
	return standing
}

// scalars lists every scalar of a document, its keys and its values alike, in the order of
// the document.
func scalars(node *yaml.Node) []*yaml.Node {
	var found []*yaml.Node
	var walk func(*yaml.Node)
	walk = func(n *yaml.Node) {
		if n == nil {
			return
		}
		if n.Kind == yaml.ScalarNode {
			found = append(found, n)
			return
		}
		for _, inner := range n.Content {
			walk(inner)
		}
	}
	walk(node)
	return found
}

// Node returns the node of the file a loaded scenario was read from, under a path from its
// root. It returns nil where the path names nothing — the place an edit of the text needs, or
// the absence of it.
func (sc *Scenario) Node(path ...string) *yaml.Node {
	return NodeAt(sc.src.root, path...)
}

// NodeAt returns the node under a path from a node — the root of a document or one below it:
// a key of a mapping, or the index of a sequence.
func NodeAt(node *yaml.Node, path ...string) *yaml.Node {
	if node != nil && node.Kind == yaml.DocumentNode {
		if len(node.Content) == 0 {
			return nil
		}
		node = node.Content[0]
	}
	for _, step := range path {
		if node == nil {
			return nil
		}
		switch node.Kind {
		case yaml.MappingNode:
			node = child(node, step)
		case yaml.SequenceNode:
			index, err := strconv.Atoi(step)
			if err != nil {
				return nil
			}
			node = entry(node, index)
		default:
			return nil
		}
	}
	return node
}
