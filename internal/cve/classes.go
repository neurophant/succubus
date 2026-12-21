// SPDX-License-Identifier: MIT

package cve

import (
	"fmt"
	"maps"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/neurophant/succubus/internal/scenario"
)

// Classes names the skeletons that imitate a weakness, by the identifier of the weakness in
// the dictionary of weaknesses: the table of the classes, data the binary carries beside its
// skeletons.
type Classes map[string][]string

// ParseClasses reads the table of the classes: a weakness to the skeletons that imitate it,
// the first of them the one an instruction takes.
func ParseClasses(data []byte) (Classes, error) {
	var table map[string][]string
	if err := yaml.Unmarshal(data, &table); err != nil {
		return nil, fmt.Errorf("the table of the classes does not read as YAML: %w", err)
	}
	classes := Classes{}
	for weakness, skeletons := range table {
		if !ValidWeakness(weakness) {
			return nil, fmt.Errorf("the table of the classes names %q, which is no identifier of the dictionary", weakness)
		}
		if len(skeletons) == 0 {
			return nil, fmt.Errorf("the table of the classes names no skeleton for %s", weakness)
		}
		for i, id := range skeletons {
			if !scenario.ValidID(id) {
				return nil, fmt.Errorf("the table of the classes names %q for %s, which is no identifier of a skeleton", id, weakness)
			}
			if slices.Contains(skeletons[:i], id) {
				return nil, fmt.Errorf("the table of the classes names %s twice for %s", id, weakness)
			}
		}
		classes[weakness] = slices.Clone(skeletons)
	}
	return classes, nil
}

// OfEach returns the skeletons that imitate any of the weaknesses, distinct, in the order of
// the weaknesses and of the table. None when the table names none of them.
func (c Classes) OfEach(weaknesses []string) []string {
	var out []string
	for _, weakness := range weaknesses {
		for _, id := range c[weakness] {
			out = appendDistinct(out, id)
		}
	}
	return out
}

// Lead returns the first weakness of a list that the table names, with its skeletons; when
// the table names none of them, the weakness is empty and the list nil.
func (c Classes) Lead(weaknesses []string) (string, []string) {
	for _, weakness := range weaknesses {
		if skeletons := c[weakness]; len(skeletons) > 0 {
			return weakness, skeletons
		}
	}
	return "", nil
}

// Named lists every skeleton the table names, distinct, in the order of the alphabet.
func (c Classes) Named() []string {
	named := map[string]bool{}
	for _, skeletons := range c {
		for _, id := range skeletons {
			named[id] = true
		}
	}
	return slices.Sorted(maps.Keys(named))
}

// Weaknesses lists every weakness the table names, distinct, in the order of the alphabet.
func (c Classes) Weaknesses() []string {
	return slices.Sorted(maps.Keys(c))
}
