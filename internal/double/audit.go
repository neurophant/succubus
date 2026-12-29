// SPDX-License-Identifier: MIT

package double

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// Finding names a value of the capture that stands in a labyrinth.
type Finding struct {
	Value string
	Place string   // where the capture holds the value: the entry, its request or its response, and the key
	Where []string // the lines of the labyrinth that carry it: the state, the part of its answer, the line
}

// Audit names every identifying value of the capture that stands in what a labyrinth answers
// a client with — the bodies, the baits, the headers of the answers and the bodies and the
// baits of the messages of a stream — and stands not in the draft the double makes of the same
// capture, where the surface alone stands. A value stands in a text as a whole: see stands. The
// labyrinth is read as it is written and is not loaded: a draft, which carries slots and loads
// not, is audited the same way.
func Audit(labyrinth, capture []byte) ([]Finding, error) {
	values, err := walk(capture)
	if err != nil {
		return nil, err
	}
	texts, err := answers(labyrinth)
	if err != nil {
		return nil, err
	}
	surface, err := draftOf(capture)
	if err != nil {
		return nil, err
	}
	var findings []Finding
	for _, h := range values {
		if !identifying(h.Value) || stands(surface, h.Value) {
			continue
		}
		var where []string
		for _, t := range texts {
			where = append(where, t.lines(h.Value)...)
		}
		if len(where) > 0 {
			findings = append(findings, Finding{Value: h.Value, Place: h.Place, Where: where})
		}
	}
	return findings, nil
}

// identifying says whether a value names a thing of the service and so is looked for in a
// labyrinth: it holds a space or an at-sign; a letter and a digit; a sign — but not as a
// number with a fraction or an exponent is written; or it is an integer of more than three
// digits. A word of letters alone, a short integer and a fractional number are common to any
// text — a code of a status of HTTP is three digits — and looking for them would name a
// finding in every labyrinth. This is the limit of the method.
func identifying(value string) bool {
	if strings.ContainsRune(value, '@') || strings.IndexFunc(value, unicode.IsSpace) >= 0 {
		return true
	}
	if digits := integer(value); digits != "" {
		return len(digits) > 3
	}
	if _, err := strconv.ParseFloat(value, 64); err == nil {
		return false // a number with a fraction or an exponent
	}
	letter, digit, sign := classes(value)
	return letter && digit || sign
}

// draftOf is the text of the draft the double makes of the capture: a value that stands in it
// is the surface and never a finding. The identifier of the draft is a slot, which no value of
// a capture is.
func draftOf(capture []byte) (string, error) {
	c, err := Read(capture)
	if err != nil {
		return "", err
	}
	surface, err := Of(c, "")
	if err != nil {
		return "", err
	}
	text, err := surface.Scenario("[[id]]")
	if err != nil {
		return "", err
	}
	return string(text), nil
}

// stands says whether a value stands in a text as a whole: at least once not glued to the
// token of its own kind on either side — see glued. A path of the capture does not stand in a
// longer path of a labyrinth — /catalog does not stand in
// /products/.backup/catalog.part1.sql — nor in the authority of a URL — smtp://catalog@ —;
// beside a sign, a space or a mark of punctuation, at the start or at the end of the text, a
// value stands.
func stands(text, value string) bool {
	for rest := text; ; {
		at := strings.Index(rest, value)
		if at < 0 {
			return false
		}
		if !glued(value, rest[:at], rest[at+len(value):]) {
			return true
		}
		rest = rest[at+len(value):]
	}
}

// glued says whether the text right before or right after a place continues the token of the
// value. For any value a letter or a digit does. For a value that names a path — it begins with
// a slash — a slash before it does too, the scheme of a URL before its authority, and after it
// the characters that continue the name of a segment: a dot, a hyphen, an underscore.
func glued(value, before, after string) bool {
	path := strings.HasPrefix(value, "/")
	if before != "" {
		last, _ := utf8.DecodeLastRuneInString(before)
		if letterOrDigit(last) || path && last == '/' {
			return true
		}
	}
	if after != "" {
		first, _ := utf8.DecodeRuneInString(after)
		return letterOrDigit(first) || path && strings.ContainsRune(".-_", first)
	}
	return false
}

// letterOrDigit says whether a rune is a letter or a digit.
func letterOrDigit(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// carried is a text a labyrinth answers a client with, and the line of the labyrinth its
// first line stands on.
type carried struct {
	State string
	Part  string // the body, the bait, a header of the answer, the body or the bait of a message of a stream
	Text  string
	Line  int
}

// answers returns what a labyrinth answers a client with, state by state in the order of the
// file: the body, the bait of a generated document, every header of the answer but the type of
// the content — the surface, as the double writes it — and the bodies and the baits of the
// messages of a stream. The fields a client never reads — the routes, the matchers, the
// statuses, the depths — are not read here.
func answers(labyrinth []byte) ([]carried, error) {
	var document yaml.Node
	if err := yaml.Unmarshal(labyrinth, &document); err != nil {
		return nil, fmt.Errorf("not a scenario: %w", err)
	}
	// The decoder stands the scenario in a node of a document; the file may be a document
	// already.
	root := &document
	if root.Kind == yaml.DocumentNode && len(root.Content) > 0 {
		root = root.Content[0]
	}
	states := child(root, "states")
	if states == nil || states.Kind != yaml.MappingNode {
		return nil, errors.New("not a scenario: no states stand in it")
	}
	var out []carried
	for i := 0; i+1 < len(states.Content); i += 2 {
		id, state := states.Content[i].Value, states.Content[i+1]
		if state.Kind != yaml.MappingNode {
			continue
		}
		take := func(node *yaml.Node, part string) {
			if node != nil {
				out = append(out, carried{State: id, Part: part, Text: node.Value, Line: lineOf(node)})
			}
		}
		take(child(state, "body"), "body")
		take(child(child(state, "bloat"), "bait"), "bait")
		if headers := child(state, "headers"); headers != nil {
			for j := 0; j+1 < len(headers.Content); j += 2 {
				name, value := headers.Content[j].Value, headers.Content[j+1]
				if http.CanonicalHeaderKey(name) != "Content-Type" {
					take(value, "header "+name)
				}
			}
		}
		if messages := child(child(state, "websocket"), "messages"); messages != nil && messages.Kind == yaml.SequenceNode {
			for j, message := range messages.Content {
				which := strconv.Itoa(j + 1)
				take(child(message, "body"), "message "+which+" body")
				take(child(child(message, "bloat"), "bait"), "message "+which+" bait")
			}
		}
	}
	return out, nil
}

// child returns the value a mapping holds under a key, and nothing where the mapping stands
// not or holds the key not.
func child(node *yaml.Node, key string) *yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

// lineOf returns the line of a labyrinth a text starts on: the line of its node, and for a
// block of its own lines the line after the key.
func lineOf(node *yaml.Node) int {
	if node.Style == yaml.LiteralStyle || node.Style == yaml.FoldedStyle {
		return node.Line + 1
	}
	return node.Line
}

// lines names the lines of the labyrinth that carry a value as a whole, each once, in their
// order.
func (t carried) lines(value string) []string {
	var lines []string
	for rest, seen := t.Text, 0; ; {
		at := strings.Index(rest, value)
		if at < 0 {
			return lines
		}
		if !glued(value, rest[:at], rest[at+len(value):]) {
			seen += at
			line := fmt.Sprintf("state %s, %s, line %d", t.State, t.Part, t.Line+strings.Count(t.Text[:seen], "\n"))
			if len(lines) == 0 || lines[len(lines)-1] != line {
				lines = append(lines, line)
			}
		}
		rest = rest[at+len(value):]
		seen += len(value)
	}
}
