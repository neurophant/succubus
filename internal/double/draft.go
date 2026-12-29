// SPDX-License-Identifier: MIT

package double

import (
	"bytes"
	"fmt"
	"mime"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// draftHead opens the draft for the one who reads it before a network does.
const draftHead = "The draft of a double of a service: its surface as a capture shows it, with every value\n" +
	"taken out — a slot in double brackets stands where a value was. Give the draft to a network\n" +
	"with the instruction written beside it: it fills the slots and adds the weakness the double\n" +
	"advertises. The flag of a tripwire stays — a touch of the double is an alarm — and a\n" +
	"scenario with a slot in it does not load."

// Scenario writes the surface as the text of a scenario — the draft of the double, under the
// identifier given. Every route leads to a state that answers with the status and the type of
// the capture, its body a shape of slots where the answer had a shape; the scenario carries
// the flag of a tripwire. A loader refuses the draft while a slot stands in it.
func (s *Surface) Scenario(id string) ([]byte, error) {
	root := &yaml.Node{Kind: yaml.MappingNode, HeadComment: draftHead}
	field(root, "id", scalar(id))
	field(root, "name", scalar("[[name]]"))
	field(root, "description", scalar("[[description]]"))
	field(root, "tripwire", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: "true"})
	routes := &yaml.Node{Kind: yaml.SequenceNode}
	states := &yaml.Node{Kind: yaml.MappingNode}
	taken := map[string]int{}
	for _, route := range s.Routes {
		state := stateName(taken, route.Method, max(route.Path, route.Pattern))
		item := &yaml.Node{Kind: yaml.MappingNode, HeadComment: route.comment()}
		when := flow(&yaml.Node{Kind: yaml.MappingNode})
		field(when, "method", scalar(route.Method))
		if route.Pattern == "" {
			field(when, "path", scalar(route.Path))
		} else {
			field(when, "path_regex", scalar(route.Pattern))
		}
		field(item, "when", when)
		field(item, "goto", scalar(state))
		routes.Content = append(routes.Content, item)
		field(states, state, route.state())
	}
	field(root, "routes", routes)
	field(root, "states", states)

	var out bytes.Buffer
	enc := yaml.NewEncoder(&out)
	enc.SetIndent(2) // as the scenario files of the release are indented
	if err := enc.Encode(root); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// Describe writes the surface as an instruction shows it to a network: a line by route — the
// method, the path, the names of the parameters of the query and of the request, the status
// and the type of the answer — and the count of the entries of other hosts, left out.
func (s *Surface) Describe() string {
	var out strings.Builder
	fmt.Fprintf(&out, "routes: %d. Entries of the capture that went to other hosts, left out: %d.\n", len(s.Routes), s.LeftOut)
	for _, route := range s.Routes {
		path := max(route.Path, route.Pattern)
		fmt.Fprintf(&out, "%s %s", route.Method, path)
		if len(route.Query) > 0 {
			fmt.Fprintf(&out, " (query: %s)", strings.Join(route.Query, ", "))
		}
		if route.Post.Type != "" {
			fmt.Fprintf(&out, " (a body of %s", route.Post.Type)
			if len(route.Post.Parameters) > 0 {
				fmt.Fprintf(&out, " with the parameters %s", strings.Join(route.Post.Parameters, ", "))
			}
			out.WriteString(")")
		}
		if route.Redirect {
			fmt.Fprintf(&out, " — %d, to another address", route.Status)
		} else {
			fmt.Fprintf(&out, " — %d %s", route.Status, route.Type)
		}
		out.WriteByte('\n')
	}
	return out.String()
}

// comment says of a route what the request asks beyond the path: the names of the parameters
// of its query and of its body.
func (r *Route) comment() string {
	var notes []string
	if len(r.Query) > 0 {
		notes = append(notes, "asked with the parameters: "+strings.Join(r.Query, ", "))
	}
	if r.Post.Type != "" {
		note := "the request carries a body of " + r.Post.Type
		if len(r.Post.Parameters) > 0 {
			note += " with the parameters: " + strings.Join(r.Post.Parameters, ", ")
		}
		notes = append(notes, note)
	}
	return strings.Join(notes, "\n")
}

// state is the state a route leads to: the status of the capture, the type of the answer —
// and for a redirection the address it sends to, as a slot, for the capture's one is a value —
// and the shape of the answer where it has one, else an empty body.
func (r *Route) state() *yaml.Node {
	state := &yaml.Node{Kind: yaml.MappingNode}
	field(state, "status", &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: strconv.Itoa(r.Status)})
	headers := flow(&yaml.Node{Kind: yaml.MappingNode})
	if r.Type != "" {
		field(headers, "Content-Type", scalar(r.Type))
	}
	if r.Redirect {
		field(headers, "Location", scalar("[[location]]"))
	}
	if len(headers.Content) > 0 {
		field(state, "headers", headers)
	}
	field(state, "body", block(r.body()))
	return state
}

// bodyKind is what a body is by the type it says it is, as the double reads it.
type bodyKind int

// The kinds of a body.
const (
	otherBody  bodyKind = iota // an image, whatever its format, a script, a style sheet: no shape to keep
	jsonBody                   // JSON keeps its structure
	markupBody                 // a document of a markup — a page, a feed, a site map — keeps its tags
	plainBody                  // a plain text keeps its lines
)

// kindOf says what a body is by the type it says it is.
func kindOf(mimeType string) bodyKind {
	kind, _, _ := mime.ParseMediaType(mimeType)
	switch {
	case strings.HasPrefix(kind, "image/"):
		return otherBody
	case strings.HasSuffix(kind, "+json"), kind == "application/json":
		return jsonBody
	case strings.HasSuffix(kind, "+xml"), kind == "text/html", kind == "application/xhtml+xml", kind == "application/xml", kind == "text/xml":
		return markupBody
	case kind == "text/plain":
		return plainBody
	}
	return otherBody
}

// body shapes the answer by its kind: the shape of its values taken out, or nothing for a
// body with no shape to keep.
func (r *Route) body() string {
	if r.Text == "" {
		return ""
	}
	switch kindOf(r.Type) {
	case jsonBody:
		return tidy(jsonShape(r.Text))
	case markupBody:
		return tidy(newShaper("").html(r.Text))
	case plainBody:
		return tidy(newShaper("").lines(r.Text))
	}
	return ""
}

// jsonShape shapes an answer of JSON. An answer that opens with the line `)]}'` — put there
// against the hijacking of JSON, as some services write it — keeps the line and has the JSON
// after it shaped. An answer that says it is JSON and is not is shaped as a text.
func jsonShape(text string) string {
	prefix, body := jsonOf(text)
	shaped, _, err := newShaper(body).json(body, "", 0)
	if err != nil {
		return newShaper("").lines(text)
	}
	return prefix + shaped + trailing(body)
}

// jsonOf splits a body of JSON that opens with the line `)]}'` — put there against the
// hijacking of JSON, as some services write it — into that line and the JSON after it; any
// other body is all JSON.
func jsonOf(text string) (prefix, body string) {
	if after, found := strings.CutPrefix(text, ")]}'"); found {
		if newline := strings.IndexByte(after, '\n'); newline >= 0 {
			return text[:len(text)-len(after)+newline+1], after[newline+1:]
		}
	}
	return "", text
}

// trailing returns the space an answer ends with: the decoder of JSON leaves it out, and the
// answer keeps it.
func trailing(text string) string {
	trimmed := strings.TrimRightFunc(text, func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' })
	return text[len(trimmed):]
}

// stateName names the state a route leads to — its method and the words of its path, a
// segment that was a value as x — once among the states of the draft.
func stateName(taken map[string]int, method, path string) string {
	var parts []string
	// A segment that was a value stands as any segment in a pattern: it is named x. The root
	// and the anchors of the pattern name nothing.
	for _, segment := range strings.Split(strings.ReplaceAll(path, "[^/]+", "x"), "/") {
		if named := word(segment); named != "value" {
			parts = append(parts, named)
		}
	}
	name := strings.ToLower(method)
	if len(parts) > 0 {
		name += "_" + strings.Join(parts, "_")
	}
	if taken[name]++; taken[name] > 1 {
		name += "_" + strconv.Itoa(taken[name])
	}
	return name
}

// field adds to a mapping a key with its value, as the next line of it.
func field(mapping *yaml.Node, key string, value *yaml.Node) {
	mapping.Content = append(mapping.Content, scalar(key), value)
}

// flow makes a mapping stand on one line, in braces.
func flow(mapping *yaml.Node) *yaml.Node {
	mapping.Style = yaml.FlowStyle
	return mapping
}

// scalar is a text as a plain scalar of YAML, quoted where the emitter finds it must be.
func scalar(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value}
}

// block is a text as a block of its own lines: a body stands in it as the service wrote it.
func block(value string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value, Style: yaml.LiteralStyle}
}
