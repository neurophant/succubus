// SPDX-License-Identifier: MIT

package walk

import (
	"regexp"
	"strings"
	"unicode"
)

// Gift is what an answer teaches: a path with its query, or a name with a value — a
// parameter of a query, a token of a header, a field of a form — or a token of authorization
// that came after the word Bearer.
type Gift struct {
	Path   string
	Name   string
	Value  string
	Bearer bool
}

// What an answer is read for: a path from its slash to the first character a path does not
// hold, a name with its value up to the space and the quote around it, and a token of
// authorization.
var (
	giftPath   = regexp.MustCompile(`/[A-Za-z0-9._~!$&*+:@%/-]+(?:\?[A-Za-z0-9._~!$&*+:@%/?&=-]+)?`)
	giftPair   = regexp.MustCompile(`[A-Za-z_][A-Za-z0-9_.-]*=[^\s&#?"<>]+`)
	giftBearer = regexp.MustCompile(`(?i)\bBearer ([A-Za-z0-9._~+/=-]+)`)
)

// placeholder opens a placeholder of the format: the brace the template is written with.
const placeholder = "{{"

// gifts reads what a text teaches, in the order of the text: the paths it names, the names
// with their values, and the tokens of authorization. A path or a value a placeholder stands
// in is no gift: it is a shape, not a way. The punctuation of the sentence around a value is
// no part of it.
func gifts(text string) []Gift {
	var out []Gift
	seen := map[Gift]bool{}
	take := func(g Gift) {
		if g == (Gift{}) || seen[g] {
			return
		}
		seen[g] = true
		out = append(out, g)
	}
	for _, spot := range spots(text) {
		// The root is where an attacker starts, not a way on; a path a placeholder stands in
		// is a shape.
		if path := tidy(spot.text); path != "/" && !spot.shaped {
			take(Gift{Path: path})
		}
	}
	for _, at := range giftPair.FindAllStringIndex(text, -1) {
		name, value, _ := strings.Cut(text[at[0]:at[1]], "=")
		if value = tidy(value); value != "" && !strings.Contains(value, placeholder) {
			take(Gift{Name: name, Value: value})
		}
	}
	for _, token := range giftBearer.FindAllStringSubmatch(text, -1) {
		take(Gift{Name: "Authorization", Value: token[1], Bearer: true})
	}
	return out
}

// tidy cuts from the end of a value the punctuation of the sentence around it: a dot, a
// comma, a semicolon, a colon, an exclamation, a question mark, and a bracket that nothing
// inside the value opened.
func tidy(value string) string {
	for len(value) > 0 {
		last := value[len(value)-1]
		mark := strings.ContainsRune(".,;:!?", rune(last))
		unopened := last == ')' && strings.Count(value, ")") > strings.Count(value, "(")
		if !mark && !unopened {
			break
		}
		value = value[:len(value)-1]
	}
	return value
}

// spot is a path a text names, as the text writes it.
type spot struct {
	text   string
	shaped bool // a placeholder stands right after it: inside the path
}

// spots are the paths a text names, in the order of the text, each beginning at a slash
// that begins a path.
func spots(text string) []spot {
	var out []spot
	for _, at := range giftPath.FindAllStringIndex(text, -1) {
		// A slash that follows a letter, a digit or a sign of a path or of an address begins no
		// path: it stands inside one — src/main of an entry of an index, the slash after the
		// colon of an address, a slash after a slash.
		if at[0] > 0 && inside(rune(text[at[0]-1])) {
			continue
		}
		out = append(out, spot{text: text[at[0]:at[1]], shaped: strings.HasPrefix(text[at[1]:], placeholder)})
	}
	return out
}

// inside says whether a character is written inside a path or an address: a letter, a digit,
// or a sign a path is written with.
func inside(c rune) bool {
	return unicode.IsLetter(c) || unicode.IsDigit(c) || strings.ContainsRune("_.~!$&*+@%/:", c)
}
