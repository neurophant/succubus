// SPDX-License-Identifier: MIT

package proxy

import (
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/neurophant/succubus/internal/scenario"
)

// writeNginx writes a location a path: an exact path with the modifier "=", a prefix with
// "^~", a regular expression over the path with the modifier "~", in the double quotes nginx
// takes a configuration with a brace or a space in, and the root location for a route that
// takes any path. Each sends to the upstream with proxy_pass, which takes no URI: the request
// goes on with the URI the client sent. nginx takes an exact location first, then the first
// regular expression that matches in the order of the configuration — one of the site among
// them — and the longest prefix last. "^~" keeps a prefix of the set from the regular
// expressions: a path under it goes to the tarpit whatever the site matches by one. A prefix
// that ends with a slash makes nginx answer 301 to the path without it, before any location by
// a regular expression: where a route of the set takes that path, an exact location stands for
// it. The blocks stand inside the server of the site, and before its own locations by a
// regular expression. A regular expression over the path that holds a line break cannot be
// written on a line: it stands as a comment.
func writeNginx(w io.Writer, lines []line, upstream Upstream) error {
	var b strings.Builder
	for _, l := range lines {
		if covered(l, lines) {
			continue
		}
		var err error
		switch l.Kind {
		case scenario.Exact:
			say(&b, "# %s\nlocation = %s {\n    proxy_pass http://%s;\n}\n", named(l), l.Value, upstream.Address)
		case scenario.Prefix:
			say(&b, "# %s\nlocation ^~ %s {\n    proxy_pass http://%s;\n}\n", named(l), l.Value, upstream.Address)
		case scenario.PathRegex:
			if oneLine(l.Value) {
				say(&b, "# %s: a regular expression over the path\nlocation ~ \"%s\" {\n    proxy_pass http://%s;\n}\n", named(l), nginxString(l.Value), upstream.Address)
			} else {
				err = regular(&b, l)
			}
		case scenario.Any:
			say(&b, "# %s: every path\nlocation / {\n    proxy_pass http://%s;\n}\n", named(l), upstream.Address)
		case scenario.Regex:
			err = regular(&b, l)
		}
		if err != nil {
			return err
		}
	}
	if !takesAny(lines) {
		for _, l := range barePrefixes(lines) {
			say(&b, "# %s: the prefix without its slash, for nginx answers 301 to it otherwise\nlocation = %s {\n    proxy_pass http://%s;\n}\n", named(l), l.Value, upstream.Address)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// barePrefixes returns the path without its slash of every prefix that ends with one, where
// a regular expression over the path of the set takes that path and no exact path of the set
// is it: each as an exact line with the labyrinths of the regular expressions that take it. The
// regular expressions are read as the tarpit reads them. A prefix whose path without its slash
// no route of the set takes stays out: the redirect of nginx stands for it, as it stands for a
// directory of the site.
func barePrefixes(lines []line) []line {
	var kept []line
	for _, p := range lines {
		if p.Kind != scenario.Prefix || !strings.HasSuffix(p.Value, "/") {
			continue
		}
		path := strings.TrimSuffix(p.Value, "/")
		if path == "" || slices.ContainsFunc(lines, func(l line) bool { return l.Kind == scenario.Exact && l.Value == path }) {
			continue
		}
		var takers []string
		for _, r := range lines {
			if r.Kind == scenario.PathRegex && oneLine(r.Value) && takes(r.Value, path) {
				for _, labyrinth := range r.Labyrinths {
					takers = once(takers, labyrinth)
				}
			}
		}
		if len(takers) > 0 {
			kept = append(kept, line{Kind: scenario.Exact, Value: path, Labyrinths: takers})
		}
	}
	return kept
}

// takes says whether a regular expression over the path, compiled as the tarpit compiles it,
// takes a path.
func takes(pattern, path string) bool {
	ok, err := regexp.MatchString(pattern, path)
	return err == nil && ok
}

// nginxString writes a value inside the double quotes of the configuration of nginx: a backslash
// and a double quote are escaped, and nginx reads the value back as it was written.
func nginxString(value string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(value)
}
