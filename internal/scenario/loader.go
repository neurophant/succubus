// SPDX-License-Identifier: MIT

package scenario

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Limits bound what a scenario may ask for; the configuration supplies them. A limit left at
// zero is not applied, and the result names the rules it left unbounded.
type Limits struct {
	MaxBloatKB   int
	MaxHoldMS    int
	MaxBaitBytes int
	AllowRaw     bool // a labyrinth with a state that reflects raw loads; without it such a labyrinth is left out of the set
}

// unbounded names the rules whose limit is not given.
func (l Limits) unbounded() []string {
	var rules []string
	if l.MaxBloatKB == 0 {
		rules = append(rules, "E7")
	}
	if l.MaxHoldMS == 0 {
		rules = append(rules, "E10")
	}
	if l.MaxBaitBytes == 0 {
		rules = append(rules, "E12")
	}
	if l.MaxHoldMS == 0 {
		rules = append(rules, "E19")
	}
	return rules
}

// Issue is one finding of a load, with the place it was made at.
type Issue struct {
	File    string
	Line    int
	Rule    string
	Message string
}

// String places the issue: the file, its line, the rule and the message.
func (i *Issue) String() string {
	return fmt.Sprintf("%s:%d: %s: %s", i.File, i.Line, i.Rule, i.Message)
}

// Error makes an issue an error, placed as String writes it.
func (i *Issue) Error() string { return i.String() }

// Result is a loaded set: the scenarios, the warnings they loaded with and the rules whose
// limits were not given.
type Result struct {
	Scenarios []*Scenario
	Warnings  []*Issue
	Unbounded []string
}

// Source is a scenario file as its bytes stand, under the name its findings are placed at.
type Source struct {
	Name string
	Data []byte
}

// Load reads every YAML file of a directory, one scenario per file, validates the set and
// returns it; when the set does not load, it returns every error, each with its place.
func Load(dir string, limits Limits) (*Result, error) {
	files, err := Files(dir)
	if err != nil {
		return nil, err
	}
	var sources []Source
	var unreadable []error
	for _, file := range files {
		// The path is a file of the directory the operator named; reading it is the purpose.
		data, err := os.ReadFile(file) //nolint:gosec // see above
		if err != nil {
			unreadable = append(unreadable, &Issue{File: file, Rule: "read", Message: err.Error()})
			continue
		}
		sources = append(sources, Source{Name: file, Data: data})
	}
	res, err := Check(sources, limits)
	if len(unreadable) > 0 {
		return nil, errors.Join(append(unreadable, err)...)
	}
	return res, err
}

// Files lists the scenario files of a directory by their paths, in the order the directory
// lists them.
func Files(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range entries {
		if name := entry.Name(); !entry.IsDir() && isYAML(name) {
			files = append(files, filepath.Join(dir, name))
		}
	}
	return files, nil
}

// Check validates files given as their bytes as one set — what Load reads from a directory,
// the commands of an author hand in — and returns the set; when it does not load, it returns
// every error, each with its place.
func Check(sources []Source, limits Limits) (*Result, error) {
	res := &Result{Unbounded: limits.unbounded()}
	var errs []*Issue
	for _, source := range sources {
		sc, warnings, loadErrs := parse(source, limits)
		errs = append(errs, loadErrs...)
		res.Warnings = append(res.Warnings, warnings...)
		if sc != nil {
			res.Scenarios = append(res.Scenarios, sc)
		}
	}
	errs = append(errs, crossFile(res)...)
	if len(errs) > 0 {
		return nil, join(errs)
	}
	return res, nil
}

func isYAML(name string) bool {
	return strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")
}

// join turns issues into one error that carries each of them on its own line.
func join(issues []*Issue) error {
	list := make([]error, len(issues))
	for i, issue := range issues {
		list[i] = issue
	}
	return errors.Join(list...)
}

// parse reads one file as one scenario, validated on its own; a file that carries a second
// document is refused.
func parse(source Source, limits Limits) (*Scenario, []*Issue, []*Issue) {
	path, data := source.Name, source.Data
	var root yaml.Node
	if err := yaml.NewDecoder(bytes.NewReader(data)).Decode(&root); err != nil {
		if errors.Is(err, io.EOF) {
			return nil, nil, []*Issue{{File: path, Rule: "yaml", Message: "the file is empty"}}
		}
		return nil, nil, yamlIssues(path, err)
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) != 1 || root.Content[0].Kind != yaml.MappingNode {
		return nil, nil, []*Issue{{File: path, Line: root.Line, Rule: "yaml", Message: "a scenario file is a mapping"}}
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var sc Scenario
	if err := dec.Decode(&sc); err != nil {
		return nil, nil, yamlIssues(path, err)
	}
	if err := dec.Decode(new(yaml.Node)); !errors.Is(err, io.EOF) {
		return nil, nil, []*Issue{{File: path, Line: root.Line, Rule: "yaml", Message: "a file carries one scenario"}}
	}
	s := &site{file: path, root: root.Content[0], id: sc.ID}
	errs, warnings := s.validate(&sc, limits)
	if len(errs) > 0 {
		return nil, inFileOrder(warnings), inFileOrder(errs)
	}
	if s.leftOut {
		return nil, inFileOrder(warnings), nil
	}
	warnings = append(warnings, s.resolveDepth(&sc)...)
	s.resolveDefaults(&sc)
	sc.src = s
	return &sc, inFileOrder(warnings), nil
}

// inFileOrder returns the issues of a file in the order of their lines — the issues of one
// line by their rule and their message — so that a load reports the same from run to run: the
// states of a scenario are kept by name, and a walk over them has no order of its own.
func inFileOrder(issues []*Issue) []*Issue {
	slices.SortStableFunc(issues, func(a, b *Issue) int {
		return cmp.Or(cmp.Compare(a.Line, b.Line), strings.Compare(a.Rule, b.Rule), strings.Compare(a.Message, b.Message))
	})
	return issues
}

var placeRe = regexp.MustCompile(`\A(?:yaml: )?(?:line (\d+): )?`)

// yamlIssues turns the errors of the YAML decoder into issues placed at the lines it names.
func yamlIssues(path string, err error) []*Issue {
	var typeErr *yaml.TypeError
	if !errors.As(err, &typeErr) {
		return []*Issue{placed(path, err.Error())}
	}
	var issues []*Issue
	for _, text := range typeErr.Errors {
		issues = append(issues, placed(path, text))
	}
	return issues
}

// placed makes an issue of a decoder message: the line it names stands before its text.
func placed(path, message string) *Issue {
	line := 0
	if m := placeRe.FindStringSubmatch(message); m != nil {
		line, _ = strconv.Atoi(m[1])
		message = strings.TrimPrefix(message, m[0])
	}
	rule := "yaml"
	if strings.Contains(message, "not found in type") {
		rule = "field"
	}
	return &Issue{File: path, Line: line, Rule: rule, Message: message}
}

// IssuesOf places the errors of a YAML decoder at the lines they name, for a file of the
// format that is no scenario and that another decoder reads.
func IssuesOf(file string, err error) []*Issue { return yamlIssues(file, err) }

// crossFile applies the rules that span the files: an identifier is unique across them, and a
// path two scenarios share is warned of at the later one.
func crossFile(res *Result) []*Issue {
	var errs []*Issue
	ids := map[string]bool{}
	paths := map[string]bool{}
	for _, sc := range res.Scenarios {
		if ids[sc.ID] {
			errs = append(errs, sc.src.issue(lineOf(child(sc.src.root, "id")), "E1", "id %q is already used by another file", sc.ID))
		}
		ids[sc.ID] = true
		for i := range sc.Routes {
			m := sc.Routes[i].When.M
			if m == nil {
				continue
			}
			for _, field := range []struct{ name, value string }{{"path", m.Path}, {"path_prefix", m.PathPrefix}} {
				if field.value != "" && paths[field.value] {
					res.Warnings = append(res.Warnings, sc.src.issue(sc.src.routeLine(i), "W2", "%s %q is also routed by another scenario", field.name, field.value))
				}
			}
		}
		for i := range sc.Routes {
			if m := sc.Routes[i].When.M; m != nil {
				paths[m.Path] = true
				paths[m.PathPrefix] = true
			}
		}
	}
	return errs
}

// site locates the nodes of a loaded scenario, for the lines its issues are placed at; it
// marks too a scenario the rules leave out of the set.
type site struct {
	file    string
	id      string
	root    *yaml.Node
	leftOut bool
}

func (s *site) issue(line int, rule, format string, args ...any) *Issue {
	return &Issue{File: s.file, Line: line, Rule: rule, Message: s.id + ": " + fmt.Sprintf(format, args...)}
}

func (s *site) states() *yaml.Node { return child(s.root, "states") }

func (s *site) state(id string) *yaml.Node { return child(s.states(), id) }

func (s *site) stateField(id, key string) *yaml.Node { return child(s.state(id), key) }

func (s *site) routes() *yaml.Node { return child(s.root, "routes") }

func (s *site) routeLine(i int) int { return lineOf(entry(s.routes(), i)) }

// child returns the value node under a key of a mapping, or nil.
func child(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// entry returns the node of a sequence at an index, or nil.
func entry(n *yaml.Node, i int) *yaml.Node {
	if n == nil || n.Kind != yaml.SequenceNode || i >= len(n.Content) {
		return nil
	}
	return n.Content[i]
}

func lineOf(n *yaml.Node) int {
	if n == nil {
		return 0
	}
	return n.Line
}
