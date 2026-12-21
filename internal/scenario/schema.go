// SPDX-License-Identifier: MIT

// Package scenario holds the scenario format of the tarpit: its types, their loading from YAML
// files, the validation of a loaded set and the matching of requests against routes.
package scenario

import (
	"fmt"
	"regexp"

	"go.yaml.in/yaml/v3"
)

// Matcher describes a request: every field that is set must hold, all of them together.
type Matcher struct {
	Method      string `yaml:"method"`
	Path        string `yaml:"path"`
	PathPrefix  string `yaml:"path_prefix"`
	PathRegex   string `yaml:"path_regex"`
	QueryRegex  string `yaml:"query_regex"`
	Header      string `yaml:"header"`
	HeaderRegex string `yaml:"header_regex"`
	BodyRegex   string `yaml:"body_regex"`

	pathRe   *regexp.Regexp
	queryRe  *regexp.Regexp
	headerRe *regexp.Regexp
	bodyRe   *regexp.Regexp
}

// matcherFields names the fields a matcher carries, for the check of an unknown one.
var matcherFields = map[string]bool{
	"method": true, "path": true, "path_prefix": true, "path_regex": true,
	"query_regex": true, "header": true, "header_regex": true, "body_regex": true,
}

// empty reports whether the matcher carries no field.
func (m *Matcher) empty() bool {
	return m == nil || *m == Matcher{}
}

// compile compiles the regular expressions of the fields that are set; the error names the
// field and the expression that failed.
func (m *Matcher) compile() error {
	var err error
	if m.pathRe, err = compileField("path_regex", m.PathRegex); err != nil {
		return err
	}
	if m.queryRe, err = compileField("query_regex", m.QueryRegex); err != nil {
		return err
	}
	if m.headerRe, err = compileField("header_regex", m.HeaderRegex); err != nil {
		return err
	}
	m.bodyRe, err = compileField("body_regex", m.BodyRegex)
	return err
}

func compileField(field, pattern string) (*regexp.Regexp, error) {
	if pattern == "" {
		return nil, nil
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("%s %q does not compile: %v", field, pattern, err)
	}
	return re, nil
}

// Guard is a when: in its string form a regular expression over the attack surface, in its
// mapping form a matcher.
type Guard struct {
	Surface string
	M       *Matcher

	surfaceRe *regexp.Regexp
}

// UnmarshalYAML reads the two forms of a when and refuses a field a matcher does not carry.
func (g *Guard) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		g.Surface = value.Value
		return nil
	case yaml.MappingNode:
		for i := 0; i+1 < len(value.Content); i += 2 {
			key := value.Content[i]
			if !matcherFields[key.Value] {
				return fmt.Errorf("line %d: field %s not found in type scenario.Matcher", key.Line, key.Value)
			}
		}
		g.M = new(Matcher)
		return value.Decode(g.M)
	}
	return fmt.Errorf("line %d: a when is a matcher or a regular expression", value.Line)
}

// empty reports whether the when carries neither form.
func (g *Guard) empty() bool {
	return g.M == nil && g.Surface == ""
}

// compile compiles the regular expression of the string form, or the matcher's.
func (g *Guard) compile() error {
	if g.M != nil {
		return g.M.compile()
	}
	if g.Surface == "" {
		return nil
	}
	re, err := regexp.Compile(g.Surface)
	if err != nil {
		return fmt.Errorf("when %q does not compile: %v", g.Surface, err)
	}
	g.surfaceRe = re
	return nil
}

// Route leads a matching request into a state.
type Route struct {
	When Guard  `yaml:"when"`
	Goto string `yaml:"goto"`
}

// Transition moves a track from the state that carries it to another state when its when
// holds; without a when it always does.
type Transition struct {
	When *Guard `yaml:"when"`
	Goto string `yaml:"goto"`
}

// Range is a number, which is both its bounds, or a pair of them, the lower first.
type Range struct{ Min, Max int }

// UnmarshalYAML reads a range from a number or from a pair of numbers.
func (r *Range) UnmarshalYAML(value *yaml.Node) error {
	const shape = "a range is a number or a pair of numbers"
	switch value.Kind {
	case yaml.ScalarNode:
		var number int
		if err := value.Decode(&number); err != nil {
			return fmt.Errorf("line %d: %s", value.Line, shape)
		}
		r.Min, r.Max = number, number
		return nil
	case yaml.SequenceNode:
		var pair [2]int
		if len(value.Content) != 2 || value.Decode(&pair) != nil {
			return fmt.Errorf("line %d: %s", value.Line, shape)
		}
		r.Min, r.Max = pair[0], pair[1]
		return nil
	}
	return fmt.Errorf("line %d: %s", value.Line, shape)
}

// Bloat asks for a generated document: of a kind, of a size in kilobytes, carrying a bait.
type Bloat struct {
	Kind   string `yaml:"kind"`
	SizeKB Range  `yaml:"size_kb"`
	Bait   string `yaml:"bait"`
}

// Stream asks for a slow delivery: in chunks of a size, with a delay between them.
type Stream struct {
	ChunkBytes   int   `yaml:"chunk_bytes"`
	ChunkDelayMS Range `yaml:"chunk_delay_ms"`
}

// State is one answer: a status, headers, a body or a generated document, and the transitions
// away from it — or a stream of messages over a WebSocket connection in the place of all
// of them. Its depth is the one it was given or the one the load computed.
type State struct {
	Depth   int               `yaml:"depth"`
	Status  int               `yaml:"status"`
	Headers map[string]string `yaml:"headers"`
	Reflect string            `yaml:"reflect"`
	DelayMS Range             `yaml:"delay_ms"`
	Body    *string           `yaml:"body"`
	Bloat   *Bloat            `yaml:"bloat"`
	Stream  *Stream           `yaml:"stream"`
	Next    []Transition      `yaml:"next"`
	WS      *WebSocket        `yaml:"websocket"`
}

// Scenario is one file: an identifier, the routes in and the states that answer. A double
// of a real service carries the flag of a tripwire: the first touch of it by a session is an
// alarm, and every answer it gives is counted as one.
type Scenario struct {
	ID          string            `yaml:"id"`
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Priority    int               `yaml:"priority"`
	CVE         []string          `yaml:"cve"`
	Tripwire    bool              `yaml:"tripwire"`
	Routes      []Route           `yaml:"routes"`
	States      map[string]*State `yaml:"states"`

	src *site
}
