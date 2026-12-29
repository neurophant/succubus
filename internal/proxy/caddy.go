// SPDX-License-Identifier: MIT

package proxy

import (
	"io"
	"strings"

	"github.com/neurophant/succubus/internal/scenario"
)

// writeCaddy writes the paths a proxy takes into one named matcher of the path matcher — a
// path matches exactly, and one that ends with the wildcard matches everything that begins
// with it, as a prefix of the tarpit does — and the handle that sends what matches to the
// upstream. The regular expressions over the path stand in a second named matcher, as one
// path_regexp with the alternatives of the set: Caddy joins the lines of one matcher by and,
// and takes a path_regexp once in a matcher. A route that takes any path is a handle without
// a matcher: the site goes whole. The lines stand inside the block of a site.
func writeCaddy(w io.Writer, lines []line, upstream Upstream) error {
	var b strings.Builder
	for _, l := range lines {
		if l.Kind != scenario.Regex {
			continue
		}
		if err := regular(&b, l); err != nil {
			return err
		}
	}
	if takesAny(lines) {
		say(&b, "handle {\n\treverse_proxy %s\n}\n", upstream.Address)
		_, err := io.WriteString(w, b.String())
		return err
	}
	paths, regexes := taken(lines), byPathRegex(lines)
	for _, l := range lines {
		if l.Kind == scenario.PathRegex && !oneLine(l.Value) {
			if err := regular(&b, l); err != nil {
				return err
			}
		}
	}
	if len(paths) > 0 {
		say(&b, "@%s {\n", Service)
		for _, l := range paths {
			wildcard := ""
			if l.Kind == scenario.Prefix {
				wildcard = "*"
			}
			say(&b, "\t# %s\n\tpath %s%s\n", named(l), l.Value, wildcard)
		}
		say(&b, "}\n")
	}
	if len(regexes) > 0 {
		for _, l := range regexes {
			say(&b, "# %s: a regular expression over the path\n# %s\n", named(l), oneLineOf(l.Value))
		}
		say(&b, "@%s-%s path_regexp %s \"%s\"\n", Service, regex, Service, caddyString(alternatives(regexes)))
	}
	if len(paths) > 0 {
		say(&b, "handle @%s {\n\treverse_proxy %s\n}\n", Service, upstream.Address)
	}
	if len(regexes) > 0 {
		say(&b, "handle @%s-%s {\n\treverse_proxy %s\n}\n", Service, regex, upstream.Address)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// regex names the matcher and the handle of the regular expressions over the path, beside the
// ones of the paths.
const regex = "regex"

// alternatives joins the regular expressions over the path as the alternatives of one.
func alternatives(lines []line) string {
	values := make([]string, len(lines))
	for i, l := range lines {
		values[i] = l.Value
	}
	return strings.Join(values, "|")
}

// oneLineOf writes a value in a comment: a line break in it becomes a space.
func oneLineOf(value string) string {
	return strings.ReplaceAll(strings.ReplaceAll(value, "\r\n", " "), "\n", " ")
}

// caddyString writes a value inside the double quotes of a Caddyfile: a double quote is escaped,
// and a backslash stands as it is — the expressions of a scenario are the ones Caddy reads.
func caddyString(value string) string {
	return strings.ReplaceAll(value, `"`, `\"`)
}
