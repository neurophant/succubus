// SPDX-License-Identifier: MIT

package double

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

// Values returns every value a capture holds of its service, each once, in the order of the
// capture: the values of a query, of a cookie, of a header, of the body of a request and of
// its parameters, of an answer of JSON, of a document of a markup, of a plain text, and the
// names of the hosts. The walk is the one the guarantee of the double was measured with and
// takes the steps the shaper takes. Inside a text a client reads — the text between tags, a
// comment, a line, a script — a value stands also as a part of the text.
func Values(data []byte) ([]string, error) {
	held, err := walk(data)
	if err != nil {
		return nil, err
	}
	values := make([]string, len(held))
	for i, h := range held {
		values[i] = h.Value
	}
	return values, nil
}

// held is a value of a capture and the place the capture holds it in.
type held struct {
	Value string
	Place string
}

// walk returns every value of the capture with the place it first stands in: entry by entry,
// the request and then the response.
func walk(data []byte) ([]held, error) {
	file, err := decode(data)
	if err != nil {
		return nil, err
	}
	c := &collector{seen: map[string]bool{}}
	for i, one := range file.Log.Entries {
		side := func(side, part string) string { return fmt.Sprintf("entry %d, %s, %s", i+1, side, part) }
		target, err := url.Parse(one.Request.URL)
		if err != nil {
			return nil, fmt.Errorf("entry %d: its url %q does not read: %w", i+1, one.Request.URL, err)
		}
		c.add(target.Hostname(), side("request", "host"))
		for _, k := range one.Request.Cookies {
			c.add(k.Value, side("request", "cookie "+k.Name))
		}
		for _, h := range one.Request.Headers {
			c.header(h, side("request", "header "+http.CanonicalHeaderKey(h.Name)))
		}
		for _, q := range one.Request.QueryString {
			c.add(q.Value, side("request", "query "+q.Name))
		}
		if post := one.Request.PostData; post != nil {
			for _, p := range post.Params {
				c.add(p.Value, side("request", "parameter "+p.Name))
			}
			c.text(post.Text, post.MimeType, side("request", "body"))
		}
		for _, h := range one.Response.Headers {
			c.header(h, side("response", "header "+http.CanonicalHeaderKey(h.Name)))
		}
		for _, k := range one.Response.Cookies {
			c.add(k.Value, side("response", "cookie "+k.Name))
		}
		content := one.Response.Content
		if content == nil || content.Text == nil || *content.Text == "" {
			continue
		}
		if content.Encoding != "" {
			// An answer the capture holds encoded stands as it is: there is no text to walk.
			c.add(*content.Text, side("response", "body"))
			continue
		}
		c.text(*content.Text, content.MimeType, side("response", "body"))
	}
	return c.held, nil
}

// collector gathers the values of a capture as they are met: each once, with the place it
// was first met in.
type collector struct {
	seen map[string]bool
	held []held
}

// add takes a value with the place it stands in. The space around a value is no part of it.
func (c *collector) add(value, place string) {
	value = strings.TrimSpace(value)
	if value == "" || c.seen[value] {
		return
	}
	c.seen[value] = true
	c.held = append(c.held, held{Value: value, Place: place})
}

// header takes the value of a header as the service writes it: a cookie of the request by its
// pairs, a cookie the answer sets by its one pair — the attributes after it are no values —
// a header that carries a moment not at all, and the rest as a text, an address in it by its
// host and its path. A moment — Date, Expires, Last-Modified — is the time of the capture or of
// the resource, no value of the service: its year stands in every dated line of a log.
func (c *collector) header(h pair, place string) {
	switch http.CanonicalHeaderKey(h.Name) {
	case "Cookie":
		for _, part := range strings.Split(h.Value, ";") {
			if key, value, found := strings.Cut(strings.TrimSpace(part), "="); found {
				c.add(value, place+", cookie "+key)
			}
		}
	case "Set-Cookie":
		first, _, _ := strings.Cut(h.Value, ";")
		if key, value, found := strings.Cut(first, "="); found {
			c.add(strings.Trim(value, `"`), place+", cookie "+strings.TrimSpace(key))
		}
	default:
		if _, err := http.ParseTime(h.Value); err == nil {
			return
		}
		c.address(h.Value, place)
		c.free(h.Value, place)
	}
}

// address takes what an absolute address carries beside itself: its host and its path.
func (c *collector) address(value, place string) {
	target, err := url.Parse(value)
	if err != nil || target.Scheme == "" || target.Host == "" {
		return
	}
	c.add(target.Hostname(), place+", host")
	if target.Path != "" && target.Path != "/" {
		c.add(target.Path, place+", path")
	}
}

// text takes the values of a body by its kind, as the double shapes it: JSON by its scalars,
// a document of a markup by its pieces, a plain text by its lines, and a body with no shape
// to keep as one text. A body that says it is JSON and is not is read as a plain text.
func (c *collector) text(text, mimeType, place string) {
	switch kindOf(mimeType) {
	case jsonBody:
		prefix, body := jsonOf(text)
		c.free(prefix, place)
		if !c.scalars(body, "", place) {
			c.lines(text, place)
		}
	case markupBody:
		c.markup(text, place)
	case plainBody:
		c.lines(text, place)
	default:
		c.free(text, place)
	}
}

// scalars takes the scalars of a text of JSON with the decoder, as the shaper walks it: a
// string, a number as written, a boolean and a null, each under the keys above it. It says
// whether the text is JSON.
func (c *collector) scalars(raw, path, place string) bool {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.UseNumber()
	token, err := dec.Token()
	if err != nil {
		return false
	}
	switch token := token.(type) {
	case json.Delim:
		switch token {
		case '{':
			return c.object(dec, path, place)
		case '[':
			return c.array(dec, path, place)
		}
	case string:
		c.free(token, under(place, path))
	case json.Number:
		c.add(token.String(), under(place, path))
	case bool:
		c.add(strconv.FormatBool(token), under(place, path))
	case nil:
		c.add("null", under(place, path))
	}
	return true
}

// object takes the scalars of an object whose opening brace the decoder has read, each under
// its key. It says whether the object is JSON.
func (c *collector) object(dec *json.Decoder, path, place string) bool {
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return false
		}
		key, _ := token.(string)
		var raw json.RawMessage
		if dec.Decode(&raw) != nil || !c.scalars(string(raw), under(path, key), place) {
			return false
		}
	}
	_, err := dec.Token()
	return err == nil
}

// array takes the scalars of an array whose opening bracket the decoder has read, each under
// the name of the array. It says whether the array is JSON.
func (c *collector) array(dec *json.Decoder, path, place string) bool {
	for dec.More() {
		var raw json.RawMessage
		if dec.Decode(&raw) != nil || !c.scalars(string(raw), path, place) {
			return false
		}
	}
	_, err := dec.Token()
	return err == nil
}

// markup takes the values of a document of a markup by the pieces the shaper cuts it into:
// the text between tags, the inside of a comment, and the value of every attribute of a tag.
// A declaration and a bracket that opens no tag say nothing.
func (c *collector) markup(text, place string) {
	for p := range pieces(text) {
		switch {
		case p.plain:
		case p.tag:
			if p.text[1] == '!' || p.text[1] == '?' {
				continue
			}
			for _, a := range attributes(p.text) {
				if a.vStart < a.vEnd {
					c.free(a.value, place+", attribute "+a.name)
				}
			}
		case p.comment:
			c.free(p.text, place+", comment")
		default:
			c.free(p.text, place)
		}
	}
}

// lines takes the values of a plain text, a line at a time.
func (c *collector) lines(text, place string) {
	for line := range strings.Lines(text) {
		c.free(line, place)
	}
}

// quoted is a text in double quotes on one line, or in single quotes with no space in it —
// an apostrophe of the text stands alone.
var quoted = regexp.MustCompile(`"([^"\n]*)"|'([^'\n ]*)'`)

// token is a word of a text — the letters, the digits and the signs a name, a key, an
// address and a path are written with — and a path of such words.
var token = regexp.MustCompile(`[A-Za-z0-9_@.+-]+(?:/[A-Za-z0-9_@.+-]+)*`)

// capital is a name written in capitals: two words or more, each from a capital.
var capital = regexp.MustCompile(`\p{Lu}[\p{L}'’-]*(?:\s+\p{Lu}[\p{L}'’-]*)+`)

// wordEnd is what runs a word on past the last letter of a name: a digit, or a sign a value
// is written with.
const wordEnd = "0123456789_-@.+/"

// free takes the values of a text a client reads: all that it says, and inside it what
// stands out as a value of the service — a text in quotes, a word that names a thing, a path
// with such a word in it, and a name written in capitals.
func (c *collector) free(text, place string) {
	c.add(text, place)
	for _, q := range quoted.FindAllStringSubmatch(text, -1) {
		c.add(q[1]+q[2], place)
	}
	for _, t := range token.FindAllString(text, -1) {
		if part(t) {
			c.add(t, place)
		}
		for _, segment := range strings.Split(t, "/") {
			if part(segment) {
				c.add(segment, place)
			}
		}
	}
	// A name is whole words: one that runs on into a digit or a sign is a number of an order,
	// not a name.
	for _, at := range capital.FindAllStringIndex(text, -1) {
		if at[1] == len(text) || !strings.ContainsRune(wordEnd, rune(text[at[1]])) {
			c.add(text[at[0]:at[1]], place)
		}
	}
}

// part says whether a word inside a text names a thing of the service and so is looked for:
// an address, a word with a sign among a letter and a digit — a key, a number of an order, a
// name of a file — or an integer of more than three digits. A word with a sign and no digit
// is the punctuation of the text or the code of a page, and a word of a letter and a digit
// with no sign is a version, a format or an architecture; neither names a thing.
func part(word string) bool {
	if strings.ContainsRune(word, '@') {
		return true
	}
	if digits := integer(word); digits != "" {
		return len(digits) > 3
	}
	if _, err := strconv.ParseFloat(word, 64); err == nil {
		return false
	}
	letter, digit, sign := classes(word)
	return letter && digit && sign
}

// integer returns the digits of a value written as an integer, with a sign before them or
// without, and nothing when the value is none.
func integer(value string) string {
	digits := strings.TrimLeft(value, "+-")
	if digits == "" || strings.IndexFunc(digits, func(r rune) bool { return r < '0' || r > '9' }) >= 0 {
		return ""
	}
	return digits
}

// classes says what a value is written of: whether it holds a letter, a digit, and a sign —
// anything but a letter, a digit and the space.
func classes(value string) (letter, digit, sign bool) {
	for _, r := range value {
		switch {
		case unicode.IsLetter(r):
			letter = true
		case unicode.IsDigit(r):
			digit = true
		case !unicode.IsSpace(r):
			sign = true
		}
	}
	return letter, digit, sign
}
