// SPDX-License-Identifier: MIT

// Package skeleton holds the skeletons of the labyrinths: their reading, the slots of a body
// filled from a seed, and the ring that the baits of a set of labyrinths close.
package skeleton

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/neurophant/succubus/internal/scenario"
)

// A weakness as the dictionary of MITRE writes it: the prefix and the number of the entry.
var cweRe = regexp.MustCompile(`^CWE-[1-9][0-9]*$`)

// opening is the first document of a skeleton: the block under its key.
type opening struct {
	Skeleton block `yaml:"skeleton"`
}

// block is what names a skeleton and the slots of its body.
type block struct {
	ID    string          `yaml:"id"`
	CWE   cwe             `yaml:"cwe"`
	Slots map[string]slot `yaml:"slots"`
}

// slot is one place of the body that a value fills.
type slot struct {
	Choices []string `yaml:"choices"`
	Default string   `yaml:"default"`
}

// cwe is one weakness, or a list of them, as the block states the class of the skeleton.
type cwe []string

// UnmarshalYAML reads the weaknesses from one identifier or from a list of them.
func (c *cwe) UnmarshalYAML(value *yaml.Node) error {
	const shape = "a weakness is CWE-22, or a list of such identifiers"
	switch value.Kind {
	case yaml.ScalarNode:
		var one string
		if err := value.Decode(&one); err != nil {
			return fmt.Errorf("line %d: %s", value.Line, shape)
		}
		*c = cwe{one}
	case yaml.SequenceNode:
		var list []string
		if err := value.Decode(&list); err != nil {
			return fmt.Errorf("line %d: %s", value.Line, shape)
		}
		*c = list
	default:
		return fmt.Errorf("line %d: %s", value.Line, shape)
	}
	return nil
}

// errTwoDocuments refuses a file that is not made of the block and the scenario.
var errTwoDocuments = errors.New("a skeleton carries two documents: the block, then the scenario")

// Load reads the skeletons of a file system — the embedded ones — one file per skeleton; a
// file that is not a skeleton is refused with its place.
func Load(files fs.FS) ([]*Template, error) {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return nil, err
	}
	var templates []*Template
	var refused []error
	for _, entry := range entries {
		name := entry.Name()
		ext := filepath.Ext(name)
		if entry.IsDir() || (ext != ".yaml" && ext != ".yml") {
			continue
		}
		template, errs := read(files, name)
		refused = append(refused, errs...)
		if template != nil {
			templates = append(templates, template)
		}
	}
	if len(refused) > 0 {
		return nil, errors.Join(refused...)
	}
	return templates, nil
}

// Find returns the skeleton of the list by its identifier, or nil.
func Find(templates []*Template, id string) *Template {
	for _, template := range templates {
		if template.ID == id {
			return template
		}
	}
	return nil
}

// read reads one file as one skeleton, checked on its own. The block names an identifier of
// the format and weaknesses as the dictionary writes them; every slot carries a default that
// is one of its choices; the scenario carries no slot the block does not name. The scenario
// is read as text and not as YAML: until its slots are filled it is none — a slot inside a
// flow mapping opens a list. What the filled scenario is, the command new checks, and the
// canonical instance of every skeleton is a scenario by the test of the package.
func read(files fs.FS, file string) (*Template, []error) {
	data, err := fs.ReadFile(files, file)
	if err != nil {
		return nil, []error{err}
	}
	strict := yaml.NewDecoder(bytes.NewReader(data))
	strict.KnownFields(true)
	var first opening
	if err := strict.Decode(&first); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, []error{refusal(file, 0, errTwoDocuments)}
		}
		return nil, decoded(file, err)
	}
	body, firstLine, ok := documentText(data)
	if !ok {
		return nil, []error{refusal(file, 0, errTwoDocuments)}
	}

	head := first.Skeleton
	// The block once more as nodes, for the lines of what it names.
	var nodes yaml.Node
	if err := yaml.NewDecoder(bytes.NewReader(data)).Decode(&nodes); err != nil {
		return nil, decoded(file, err)
	}
	root := scenario.NodeAt(nodes.Content[0], "skeleton")
	var refused []error
	refuse := func(node *yaml.Node, format string, args ...any) {
		refused = append(refused, refusal(file, lineOf(node), fmt.Errorf(format, args...)))
	}
	if !scenario.ValidID(head.ID) {
		refuse(scenario.NodeAt(root, "id"), "id %q is not an identifier of the format", head.ID)
	}
	if len(head.CWE) == 0 {
		refuse(scenario.NodeAt(root, "cwe"), "cwe names the class of the skeleton")
	}
	for _, weak := range head.CWE {
		if !cweRe.MatchString(weak) {
			refuse(scenario.NodeAt(root, "cwe"), "cwe %q is not written as the dictionary writes it, CWE-22", weak)
		}
	}

	template := &Template{ID: head.ID, CWE: head.CWE, text: string(data), body: body}
	named := map[string]bool{}
	for _, slotName := range slices.Sorted(maps.Keys(head.Slots)) {
		s := head.Slots[slotName]
		at := scenario.NodeAt(root, "slots", slotName)
		if names := scenario.UnfilledSlots("[[" + slotName + "]]"); len(names) != 1 || names[0] != slotName {
			refuse(at, "slot %q is a word of letters, digits, dashes and underscores, as a scenario writes it in double brackets", slotName)
			continue
		}
		named[slotName] = true
		if s.Default == "" {
			refuse(at, "slot %s carries no default", slotName)
		}
		for i, choice := range s.Choices {
			if choice == "" {
				refuse(scenario.NodeAt(at, "choices", strconv.Itoa(i)), "slot %s carries an empty choice", slotName)
			}
		}
		if s.Default != "" && len(s.Choices) > 0 && !slices.Contains(s.Choices, s.Default) {
			refuse(scenario.NodeAt(at, "default"), "slot %s: its default %q is not one of its choices", slotName, s.Default)
		}
		template.Slots = append(template.Slots, Slot{Name: slotName, Choices: s.Choices, Default: s.Default})
	}
	for i, line := range strings.Split(body, "\n") {
		for _, name := range scenario.UnfilledSlots(line) {
			if !named[name] {
				refused = append(refused, refusal(file, firstLine+i, fmt.Errorf("the scenario carries slot [[%s]], which the block does not name", name)))
			}
		}
	}
	if len(refused) > 0 {
		return nil, refused
	}
	return template, nil
}

// refusal makes an error of the reading an issue of a file, at a line.
func refusal(file string, line int, err error) error {
	return &scenario.Issue{File: file, Line: line, Rule: "skeleton", Message: err.Error()}
}

// decoded makes the errors of a YAML decoder issues of a file, at the lines they name.
func decoded(file string, err error) []error {
	found := scenario.IssuesOf(file, err)
	list := make([]error, len(found))
	for i, issue := range found {
		list[i] = issue
	}
	return list
}

func lineOf(node *yaml.Node) int {
	if node == nil {
		return 0
	}
	return node.Line
}

// documentText returns the text of the second document of a file — what stands after the
// first line of dashes, which ends the first — and the number of its first line. A line of
// dashes opens no third document: the skeleton carries two.
func documentText(data []byte) (string, int, bool) {
	lines := strings.Split(string(data), "\n")
	for i, line := range lines {
		if !dashes(line) {
			continue
		}
		for _, later := range lines[i+1:] {
			if dashes(later) {
				return "", 0, false
			}
		}
		return strings.Join(lines[i+1:], "\n"), i + 2, true
	}
	return "", 0, false
}

// dashes reports whether a line is a document separator: three dashes at the start of it.
func dashes(line string) bool {
	return strings.HasPrefix(strings.TrimRight(line, " \t"), "---")
}
