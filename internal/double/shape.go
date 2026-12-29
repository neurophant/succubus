// SPDX-License-Identifier: MIT

package double

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// shaper makes the slots of one answer: each carries a name of its own. A slot is a word in
// double square brackets, as a skeleton of the binary writes it — the loader of a scenario
// refuses it until a network of the user fills it.
type shaper struct {
	pretty bool            // the JSON of the answer stands on several lines
	indent string          // and indents a level so
	taken  map[string]bool // the names of the slots made in this answer
}

// newShaper returns the shaper of an answer whose JSON — when it carries one — is taken as
// the sample of its layout: on several lines with the indent of the text, or on one line, as
// the encoder of JSON writes a compact document. The space the answer ends with is no layout:
// a line that ends in a break is one line.
func newShaper(sample string) *shaper {
	s := &shaper{taken: map[string]bool{}}
	if _, after, found := strings.Cut(strings.TrimRightFunc(sample, unicode.IsSpace), "\n"); found {
		s.pretty = true
		s.indent = after[:len(after)-len(strings.TrimLeftFunc(after, unicode.IsSpace))]
	}
	return s
}

// slot returns a slot named as asked, under a name no slot of this answer took before: when
// the name was handed out already, a number follows it. Every name is one the format reads as
// a slot — the loader of a scenario refuses the answer until a network of the user fills it.
func (s *shaper) slot(name string) string {
	base := word(name)
	name = base
	for count := 2; s.taken[name]; count++ {
		name = base + "_" + strconv.Itoa(count)
	}
	s.taken[name] = true
	return "[[" + name + "]]"
}

// word brings a name to what a slot is made of and the format reads: the letters of ASCII in
// lower case, the digits, the dash and the underscore, and a letter the first. Everything
// before the first letter is dropped and every run of other characters after it is one
// underscore. A name that has no letter in it is a value.
func word(name string) string {
	var out strings.Builder
	under := false
	for _, r := range strings.ToLower(name) {
		if out.Len() == 0 {
			if r >= 'a' && r <= 'z' {
				out.WriteRune(r)
			}
			continue
		}
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '-', r == '_':
			out.WriteRune(r)
			under = false
		case !under:
			out.WriteByte('_')
			under = true
		}
	}
	if out.Len() == 0 {
		return "value"
	}
	return strings.TrimSuffix(out.String(), "_")
}

// json keeps the structure of a JSON text and takes its values out: a string and a number
// stand as a slot named by the keys above them, a boolean and a null stay. The layout of the
// text stays — on one line or on several — and of a run of objects that share their keys the
// first alone stays. The signature returned names the structure, for the run to be known.
func (s *shaper) json(raw, path string, depth int) (string, string, error) {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	token, err := dec.Token()
	if err != nil {
		return "", "", fmt.Errorf("not JSON: %w", err)
	}
	switch token := token.(type) {
	case json.Delim:
		switch token {
		case '{':
			return s.object(dec, path, depth)
		case '[':
			return s.array(dec, path, depth)
		}
	case string:
		return `"` + s.slot(path) + `"`, "string", nil
	case json.Number:
		return s.slot(path), "number", nil
	case bool:
		return strconv.FormatBool(token), "boolean", nil
	case nil:
		return "null", "null", nil
	}
	return "", "", fmt.Errorf("not JSON: %v stands where a value should", token)
}

// object shapes an object whose opening brace the decoder has read: every value under its
// key, in the order of the text.
func (s *shaper) object(dec *json.Decoder, path string, depth int) (string, string, error) {
	var out strings.Builder
	var keys []string
	out.WriteByte('{')
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return "", "", fmt.Errorf("not JSON: %w", err)
		}
		key, _ := token.(string)
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return "", "", fmt.Errorf("not JSON: %w", err)
		}
		value, _, err := s.json(string(raw), under(path, key), depth+1)
		if err != nil {
			return "", "", err
		}
		if len(keys) > 0 {
			out.WriteByte(',')
		}
		if s.pretty {
			out.WriteString("\n" + strings.Repeat(s.indent, depth+1))
		}
		quoted, _ := json.Marshal(key)
		out.Write(quoted)
		out.WriteByte(':')
		if s.pretty {
			out.WriteByte(' ')
		}
		out.WriteString(value)
		keys = append(keys, key)
	}
	if _, err := dec.Token(); err != nil {
		return "", "", fmt.Errorf("not JSON: %w", err)
	}
	if s.pretty && len(keys) > 0 {
		out.WriteString("\n" + strings.Repeat(s.indent, depth))
	}
	out.WriteByte('}')
	return out.String(), "{" + strings.Join(keys, ",") + "}", nil
}

// array shapes an array whose opening bracket the decoder has read. Every element stays in
// its place but an object that follows an object of the same keys: of such a run the first
// alone stays, for the rest say nothing the first did not.
func (s *shaper) array(dec *json.Decoder, path string, depth int) (string, string, error) {
	var out strings.Builder
	out.WriteByte('[')
	last := ""
	count := 0
	for dec.More() {
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return "", "", fmt.Errorf("not JSON: %w", err)
		}
		if keys, object := objectKeys(string(raw)); object {
			signature := "{" + strings.Join(keys, ",") + "}"
			if signature == last {
				continue
			}
			last = signature
			value, _, err := s.json(string(raw), path, depth+1)
			if err != nil {
				return "", "", err
			}
			s.element(&out, value, count, depth)
			count++
			continue
		}
		last = ""
		value, _, err := s.json(string(raw), under(path, strconv.Itoa(count)), depth+1)
		if err != nil {
			return "", "", err
		}
		s.element(&out, value, count, depth)
		count++
	}
	if _, err := dec.Token(); err != nil {
		return "", "", fmt.Errorf("not JSON: %w", err)
	}
	if s.pretty && count > 0 {
		out.WriteString("\n" + strings.Repeat(s.indent, depth))
	}
	out.WriteByte(']')
	return out.String(), "array", nil
}

// element writes one kept element of an array, after the comma an earlier one asks for.
func (s *shaper) element(out *strings.Builder, value string, count, depth int) {
	if count > 0 {
		out.WriteByte(',')
	}
	if s.pretty {
		out.WriteString("\n" + strings.Repeat(s.indent, depth+1))
	}
	out.WriteString(value)
}

// objectKeys returns the keys of an object's top level, in the order of the text, and whether
// the text is an object at all.
func objectKeys(raw string) ([]string, bool) {
	dec := json.NewDecoder(strings.NewReader(raw))
	if token, err := dec.Token(); err != nil || token != json.Delim('{') {
		return nil, false
	}
	var keys []string
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return nil, false
		}
		key, _ := token.(string)
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, false
		}
		keys = append(keys, key)
	}
	return keys, true
}

// under joins the path of a value with its key; a value under nothing is named by its key
// alone.
func under(path, key string) string {
	if path == "" {
		return key
	}
	return path + "_" + key
}

// piece is one of the parts a document of a markup is cut into: the text between tags, the
// inside of a comment, a tag as it is written, or a bracket that opens no tag — a character
// of the text, that says nothing.
type piece struct {
	text    string
	comment bool
	tag     bool
	plain   bool
}

// pieces cuts a document of a markup as the double walks it — the shaper to take its values
// out, the audit of a leak to find them — into the text between tags, the inside of a comment
// and every tag, in the order of the document. A bracket that opens no tag is a character of
// the text. A comment that never closes and a tag that never closes end the document.
func pieces(text string) func(yield func(piece) bool) {
	return func(yield func(piece) bool) {
		for rest := text; rest != ""; {
			next := strings.IndexByte(rest, '<')
			if next < 0 {
				yield(piece{text: rest})
				return
			}
			if next > 0 && !yield(piece{text: rest[:next]}) {
				return
			}
			rest = rest[next:]
			if after, found := strings.CutPrefix(rest, "<!--"); found {
				// A comment ends where its two dashes and its bracket stand, not at the first bracket.
				end := strings.Index(after, "-->")
				if end < 0 {
					return
				}
				if end > 0 && !yield(piece{text: after[:end], comment: true}) {
					return
				}
				rest = after[end+len("-->"):]
				continue
			}
			if !startsTag(rest) {
				if !yield(piece{text: "<", plain: true}) {
					return
				}
				rest = rest[1:]
				continue
			}
			end := tagEnd(rest)
			if end < 0 {
				return
			}
			if !yield(piece{text: rest[:end], tag: true}) {
				return
			}
			rest = rest[end:]
		}
	}
}

// html keeps the tags of an HTML text and takes its values out: the text between tags and
// the value of every attribute stand as slots. A comment is dropped: it may hold a value and
// holds no shape. A tag is kept as it is written, its names included.
func (s *shaper) html(text string) string {
	var out strings.Builder
	for p := range pieces(text) {
		switch {
		case p.plain:
			out.WriteString(p.text)
		case p.tag:
			s.tag(&out, p.text)
		case p.comment:
		default:
			s.run(&out, p.text)
		}
	}
	return out.String()
}

// startsTag reports whether a text that begins with a bracket opens a tag.
func startsTag(text string) bool {
	if len(text) < 2 {
		return false
	}
	return text[1] == '!' || text[1] == '?' || text[1] == '/' || unicode.IsLetter(rune(text[1]))
}

// tagEnd returns where the tag that opens a text ends — after its closing bracket, a bracket
// inside quotes not counted — and below zero when it never closes.
func tagEnd(tag string) int {
	quote := byte(0)
	for i := 1; i < len(tag); i++ {
		switch c := tag[i]; {
		case quote != 0 && c == quote:
			quote = 0
		case quote == 0 && (c == '"' || c == '\''):
			quote = c
		case quote == 0 && c == '>':
			return i + 1
		}
	}
	return -1
}

// attribute is one attribute of a tag as the tag writes it: the name from where it starts to
// where it ends, and the value — between its quotes or bare — from where it stands to where
// it ends; the two are the same place when the attribute has no value.
type attribute struct {
	name       string
	value      string
	start, end int  // the name in the tag
	vStart     int  // the opening quote of the value, or its first character when it is bare
	vEnd       int  // after the value, past its closing quote
	quote      byte // the quote around the value; zero when the value is bare
}

// tag writes a tag with the value of every attribute as a slot named by the attribute. A
// declaration is written as it stands: it carries no value.
func (s *shaper) tag(out *strings.Builder, tag string) {
	if tag[1] == '!' || tag[1] == '?' {
		out.WriteString(tag)
		return
	}
	_, after := tagName(tag)
	out.WriteString(tag[:after])
	for _, a := range attributes(tag) {
		out.WriteString(tag[after:a.vStart])
		if a.vStart < a.vEnd {
			if a.quote != 0 {
				out.WriteByte(a.quote)
			}
			out.WriteString(s.slot(a.name))
			if a.quote != 0 {
				out.WriteByte(a.quote)
			}
		}
		after = a.vEnd
	}
	out.WriteString(tag[after:])
}

// tagName returns the name of a tag, with the slash of a closing tag before it, and the
// place in the tag where it ends.
func tagName(tag string) (string, int) {
	last := len(tag) - 1 // the closing bracket
	i := 1
	if tag[i] == '/' {
		i++
	}
	for i < last && !isSpace(tag[i]) {
		i++
	}
	return tag[:i], i
}

// attributes returns the attributes of a tag after its name, in the order of the tag, as
// the tag writes them.
func attributes(tag string) []attribute {
	last := len(tag) - 1 // the closing bracket
	spaces := func(from int) int {
		for from < last && isSpace(tag[from]) {
			from++
		}
		return from
	}
	_, i := tagName(tag)
	var out []attribute
	for {
		if i = spaces(i); i >= last {
			return out
		}
		if tag[i] == '/' {
			return out // the slash that closes an empty tag
		}
		a := attribute{start: i}
		for i < last && !isSpace(tag[i]) && tag[i] != '=' {
			i++
		}
		a.name, a.end, a.vStart, a.vEnd = tag[a.start:i], i, i, i
		if i = spaces(i); i >= last || tag[i] != '=' {
			out = append(out, a) // an attribute with no value
			continue
		}
		if i = spaces(i + 1); i < last && (tag[i] == '"' || tag[i] == '\'') {
			end := i + 1 + strings.IndexByte(tag[i+1:], tag[i])
			a.value, a.vStart, a.vEnd, a.quote = tag[i+1:end], i, end+1, tag[i]
			i = end + 1
		} else {
			a.vStart = i
			for i < last && !isSpace(tag[i]) {
				i++
			}
			a.value, a.vEnd = tag[a.vStart:i], i
		}
		out = append(out, a)
	}
}

// run writes a text between tags: as it is when it says nothing but space, and with what it
// says as a slot otherwise, the space around it kept.
func (s *shaper) run(out *strings.Builder, text string) {
	said := strings.TrimSpace(text)
	if said == "" {
		out.WriteString(text)
		return
	}
	lead := text[:len(text)-len(strings.TrimLeftFunc(text, unicode.IsSpace))]
	trail := text[len(strings.TrimRightFunc(text, unicode.IsSpace)):]
	out.WriteString(lead)
	out.WriteString(s.slot("text"))
	out.WriteString(trail)
}

// lines keeps the lines of a text and takes what each says out: a slot stands in the place
// of the words, the space around them and the empty lines kept.
func (s *shaper) lines(text string) string {
	var out strings.Builder
	for line := range strings.Lines(text) {
		said := strings.TrimSpace(line)
		if said == "" {
			out.WriteString(line)
			continue
		}
		lead := line[:len(line)-len(strings.TrimLeftFunc(line, unicode.IsSpace))]
		trail := line[len(strings.TrimRightFunc(line, unicode.IsSpace)):]
		out.WriteString(lead)
		out.WriteString(s.slot("line"))
		out.WriteString(trail)
	}
	return out.String()
}

// lineEnd is the space at the end of a line, before its break.
var lineEnd = regexp.MustCompile(`[ \t]+\n`)

// tidy brings the line breaks of a shaped answer to one form and takes the space from the end
// of its lines: a body is written in a block of its own lines, and a space before a line
// break would keep the block from being written.
func tidy(text string) string {
	text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	return lineEnd.ReplaceAllString(text, "\n")
}

// isSpace reports whether a byte is the space of a markup: the characters HTML calls white
// space.
func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}
