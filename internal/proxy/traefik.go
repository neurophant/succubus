// SPDX-License-Identifier: MIT

package proxy

import (
	"io"
	"slices"
	"strings"

	"github.com/neurophant/succubus/internal/scenario"
)

// writeTraefik writes the dynamic configuration of an HTTP router: one rule that takes every
// path of the set — Path for an exact path, PathPrefix for a prefix, and PathRegexp for a
// regular expression over the path, one matcher a path, divided by or — and the service the
// router sends to: Traefik takes one value in each of the three. A route that takes any path makes the rule PathPrefix on the root. A regular
// expression over the path that cannot stand between backticks — one with a line break or a
// backtick in it — is a comment, as one over the whole request is. With no path the rule can
// take, the comments stand alone: nothing of a router can be written. Traefik reads the
// expressions in the syntax of Go, as the tarpit does, and takes between two routers that match
// a request the one with the longer rule.
func writeTraefik(w io.Writer, lines []line, upstream Upstream) error {
	exact, prefixes, regexes := matchers(lines)
	var b strings.Builder
	if len(exact)+len(prefixes)+len(regexes) == 0 {
		for _, l := range lines {
			if err := regular(&b, l); err != nil {
				return err
			}
		}
		_, err := io.WriteString(w, b.String())
		return err
	}
	b.WriteString("http:\n  routers:\n    " + Service + ":\n")
	for _, l := range lines {
		if covered(l, lines) {
			continue
		}
		var err error
		switch {
		case l.Kind == scenario.PathRegex && slices.Contains(regexes, l.Value):
			say(&b, "      # PathRegexp(`%s`): %s\n", l.Value, named(l))
		case l.Kind == scenario.Exact:
			say(&b, "      # Path(`%s`): %s\n", l.Value, named(l))
		case l.Kind == scenario.Prefix:
			say(&b, "      # PathPrefix(`%s`): %s\n", l.Value, named(l))
		case l.Kind == scenario.Any:
			say(&b, "      # PathPrefix(`/`): %s, every path\n", named(l))
		case l.Kind == scenario.Regex, l.Kind == scenario.PathRegex:
			err = regular(indented{&b, "      "}, l)
		}
		if err != nil {
			return err
		}
	}
	var rule []string
	for _, value := range exact {
		rule = append(rule, "Path(`"+value+"`)")
	}
	for _, value := range prefixes {
		rule = append(rule, "PathPrefix(`"+value+"`)")
	}
	for _, value := range regexes {
		rule = append(rule, "PathRegexp(`"+value+"`)")
	}
	say(&b, "      rule: \"%s\"\n      service: %s\n", yamlString(strings.Join(rule, " || ")), Service)
	b.WriteString("  services:\n    " + Service + ":\n      loadBalancer:\n        servers:\n")
	say(&b, "          - url: \"http://%s\"\n", upstream.Address)
	_, err := io.WriteString(w, b.String())
	return err
}

// matchers returns the values of the set for the matchers of the rule of Traefik: the exact
// paths, the prefixes — the root alone for a route that takes any path — and the regular
// expressions over the path that stand between backticks: on one line and with no backtick in
// them, and none when every path goes to the tarpit.
func matchers(lines []line) (exact, prefixes, regexes []string) {
	for _, l := range taken(lines) {
		if l.Kind == scenario.Exact {
			exact = append(exact, l.Value)
		} else {
			prefixes = append(prefixes, l.Value)
		}
	}
	if takesAny(lines) {
		exact, prefixes = nil, []string{"/"}
	} else {
		for _, l := range byPathRegex(lines) {
			if !strings.Contains(l.Value, "`") {
				regexes = append(regexes, l.Value)
			}
		}
	}
	return exact, prefixes, regexes
}

// yamlString writes a value inside the double quotes of a YAML document: a backslash and a
// double quote are escaped, and the reader of the document gets the value as it was written.
func yamlString(value string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value)
}
