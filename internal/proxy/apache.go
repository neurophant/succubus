// SPDX-License-Identifier: MIT

package proxy

import (
	"io"
	"regexp"
	"strings"

	"github.com/neurophant/succubus/internal/scenario"
)

// writeApache writes a ProxyPass a path: the rules are checked in the order of the
// configuration and the first that matches wins. The exact paths — as ProxyPassMatch on the
// whole path — and the regular expressions over the path — as ProxyPassMatch — come in the
// order of the set, and the prefixes follow as ProxyPass, the longest first. A route that takes any path is
// the root. The target of a prefix carries the prefix itself, and the request goes on with
// the path the client sent. The stream over WebSocket needs upgrade=websocket, a parameter of
// the worker of httpd — and one target is one worker. httpd keeps the parameter of the first
// rule that names a worker and, on a rule after the first, ignores it and writes AH01146 at the
// start: the exact paths and the expressions share their worker, carry no parameter, and a
// ProxySet after them sets it on the worker once. A prefix and the root are workers of their
// own and carry it on the rule. A regular expression over the path that holds a line break
// cannot be written on a line: it stands as a comment. The lines stand in the server or the
// virtual host of the site.
func writeApache(w io.Writer, lines []line, upstream Upstream) error {
	var b strings.Builder
	target := "http://" + upstream.Address
	shared := false
	for _, l := range lines {
		if covered(l, lines) {
			continue
		}
		var err error
		switch {
		case l.Kind == scenario.Exact:
			shared = true
			say(&b, "# %s\nProxyPassMatch \"^%s$\" \"%s\"\n", named(l), regexp.QuoteMeta(l.Value), target)
		case l.Kind == scenario.PathRegex && oneLine(l.Value):
			shared = true
			say(&b, "# %s: a regular expression over the path\nProxyPassMatch \"%s\" \"%s\"\n", named(l), apacheString(l.Value), target)
		case l.Kind == scenario.Any:
			say(&b, "# %s: every path\nProxyPass \"/\" \"%s/\" upgrade=websocket\n", named(l), target)
		case l.Kind == scenario.Regex, l.Kind == scenario.PathRegex:
			err = regular(&b, l)
		}
		if err != nil {
			return err
		}
	}
	for _, l := range longestFirst(taken(lines)) {
		if l.Kind == scenario.Prefix && !covered(l, lines) {
			say(&b, "# %s\nProxyPass \"%s\" \"%s%s\" upgrade=websocket\n", named(l), l.Value, target, l.Value)
		}
	}
	if shared {
		say(&b, "# The switching of the protocol for the stream over WebSocket, set once on the worker the exact\n"+
			"# paths and the expressions share: httpd ignores it on a rule after the first that names the worker.\n"+
			"ProxySet \"%s\" upgrade=websocket\n", target)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// apacheString writes a regular expression inside the double quotes of the configuration of
// Apache httpd: a double quote is escaped, and a backslash stands as it is — the expression
// is the one httpd reads.
func apacheString(value string) string {
	return strings.ReplaceAll(value, `"`, `\"`)
}
