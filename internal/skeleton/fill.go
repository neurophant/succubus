// SPDX-License-Identifier: MIT

package skeleton

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/neurophant/succubus/internal/scenario"
)

// Template is a skeleton: the block that names it and its slots, and the text of the scenario
// whose slots wait to be filled.
type Template struct {
	ID    string
	CWE   []string
	Slots []Slot // by name, in the order of the alphabet — the order the seed draws in

	text string // the file as it stands: the block, then the scenario
	body string // the scenario alone, its slots unfilled
}

// Slot is one place of the body of a skeleton that a value fills: the one set by its name,
// else a choice of the slot drawn from the seed, else the default of the slot.
type Slot struct {
	Name    string
	Choices []string
	Default string
}

// Text returns the skeleton as its file carries it: the block, then the scenario with its
// slots unfilled.
func (t *Template) Text() string { return t.text }

// Slot returns the slot of the template by its name, or nil when the template carries none
// of that name.
func (t *Template) Slot(name string) *Slot {
	for i := range t.Slots {
		if t.Slots[i].Name == name {
			return &t.Slots[i]
		}
	}
	return nil
}

// Names lists the slots of the template, in the order of the alphabet.
func (t *Template) Names() []string {
	names := make([]string, len(t.Slots))
	for i, s := range t.Slots {
		names[i] = s.Name
	}
	return names
}

// Fill returns the scenario of the template with every slot filled: with the value set by its
// name, else with a choice of the slot drawn from the seed, else with the default of the
// slot. A value set by a name the block does not name is refused, and so is an empty value.
// The same seed fills the slots the same way.
func (t *Template) Fill(sets map[string]string, seed uint64) ([]byte, error) {
	for name, value := range sets {
		if s := t.Slot(name); s == nil {
			return nil, fmt.Errorf("slot %q is not one of the skeleton %s: its slots are %s", name, t.ID, strings.Join(t.Names(), ", "))
		} else if value == "" {
			return nil, fmt.Errorf("the value of slot %q is empty", name)
		}
	}
	values := make(map[string]string, len(t.Slots))
	draws := rand.New(rand.NewPCG(seed, seed))
	for _, s := range t.Slots {
		switch value, set := sets[s.Name]; {
		case set:
			values[s.Name] = value
		case len(s.Choices) > 0:
			values[s.Name] = s.Choices[draws.IntN(len(s.Choices))]
		default:
			values[s.Name] = s.Default
		}
	}
	return []byte(t.filled(values)), nil
}

// Canonical returns the scenario of the template with every slot at its default: the instance
// that proves the skeleton a scenario.
func (t *Template) Canonical() []byte {
	values := make(map[string]string, len(t.Slots))
	for _, s := range t.Slots {
		values[s.Name] = s.Default
	}
	return []byte(t.filled(values))
}

// filled writes the values in the places of the slots of the body.
func (t *Template) filled(values map[string]string) string {
	body := t.body
	for _, s := range t.Slots {
		body = strings.ReplaceAll(body, "[["+s.Name+"]]", values[s.Name])
	}
	return body
}

// WithID returns the scenario's text with another identifier in the place of its own: the
// one the command line names.
func WithID(text []byte, id string) ([]byte, error) {
	node, err := idNode(text)
	if err != nil {
		return nil, err
	}
	return scenario.ReplaceScalar(text, node, id)
}

// IDOf returns the identifier a scenario's text names.
func IDOf(text []byte) (string, error) {
	node, err := idNode(text)
	if err != nil {
		return "", err
	}
	return node.Value, nil
}

// idNode returns the node of the identifier of a scenario's text.
func idNode(text []byte) (*yaml.Node, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(text, &document); err != nil {
		return nil, fmt.Errorf("the scenario of the skeleton does not read as YAML: %w", err)
	}
	node := scenario.NodeAt(&document, "id")
	if node == nil {
		return nil, errors.New("the scenario of the skeleton names no id")
	}
	return node, nil
}
