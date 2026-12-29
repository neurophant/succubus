// SPDX-License-Identifier: MIT

// Package proxy writes the paths of a set in the syntax a proxy takes: what a proxy needs to
// send a request to the tarpit, and nothing of what it needs for the site around it.
package proxy

import (
	"fmt"
	"io"
	"net"
	"slices"
	"strconv"
	"strings"

	"github.com/neurophant/succubus/internal/scenario"
)

// Format is a proxy, by the name the command line takes.
type Format string

// The proxies a recipe stands for.
const (
	Nginx   Format = "nginx"
	Caddy   Format = "caddy"
	Traefik Format = "traefik"
	Apache  Format = "apache"
	Ingress Format = "ingress"
)

// formats are the proxies in the order the command line names them, each with the one that
// writes it.
var formats = []struct {
	format Format
	write  func(w io.Writer, lines []line, upstream Upstream) error
}{
	{Nginx, writeNginx},
	{Caddy, writeCaddy},
	{Traefik, writeTraefik},
	{Apache, writeApache},
	{Ingress, writeIngress},
}

// Parse returns the proxy a name names; a name no proxy goes by is an error that names them.
func Parse(name string) (Format, error) {
	for _, f := range formats {
		if name == string(f.format) {
			return f.format, nil
		}
	}
	return "", fmt.Errorf("no proxy goes by %q: %s", name, strings.Join(Names(), ", "))
}

// Names returns the names of the proxies, in the order the command line takes them.
func Names() []string {
	var names []string
	for _, f := range formats {
		names = append(names, string(f.format))
	}
	return names
}

// Service is the name of the Service that stands for the tarpit in a cluster, as the manifests
// of the repository give it: the backend an Ingress names and the router and the service a
// dynamic configuration of Traefik names.
const Service = "succubus"

// ServicePort is the port of the Service of the tarpit in a cluster, as the manifests of the
// repository give it: the port an Ingress names in its backend. Another Service, or another
// port of it, is named here and in the manifests together.
const ServicePort = 80

// Upstream is where a proxy of one machine sends what it takes: the listener of the catch-all
// of the tarpit by the address the proxy reaches it on.
type Upstream struct {
	Address string // host:port
}

// UpstreamOf returns the upstream for the listener of the catch-all: a listener bound to every
// interface is reached on the loopback of the host, where a proxy of the same host stands. The
// port is a number, for a proxy writes the address into its configuration.
func UpstreamOf(listen string) (Upstream, error) {
	host, port, err := net.SplitHostPort(listen)
	if err != nil {
		return Upstream{}, fmt.Errorf("the listener %q: %w", listen, err)
	}
	if host == "" || net.ParseIP(host).IsUnspecified() {
		host = "127.0.0.1"
	}
	if _, err := strconv.Atoi(port); err != nil {
		return Upstream{}, fmt.Errorf("the port of the listener %q: %w", port, err)
	}
	return Upstream{Address: net.JoinHostPort(host, port)}, nil
}

// Write writes the paths of a set in the syntax of a proxy: a path the proxy takes — one exact
// path, a prefix — as a directive of its configuration, sent to the upstream; a regular
// expression over the path the same way from every proxy, and a regular expression over the
// whole request as a comment always, for a proxy takes none and the agent that prepares the
// proxy names the paths it takes; and the labyrinth and the method of every path as a comment
// beside it. A path a proxy takes is written as it stands, and one that cannot stand in the
// configuration of a proxy — with a space, a quote or a brace in it — is an error that names
// its route.
func Write(w io.Writer, format Format, paths []scenario.Path, upstream Upstream) error {
	for _, path := range paths {
		if path.Kind == scenario.Exact || path.Kind == scenario.Prefix {
			if err := literal(path); err != nil {
				return err
			}
		}
	}
	for _, f := range formats {
		if f.format == format {
			return f.write(w, merged(paths), upstream)
		}
	}
	return fmt.Errorf("no proxy goes by %q", format)
}

// line is a path a proxy writes: its kind and its value, and every labyrinth that routes it
// with the methods its routes name — none, and the path goes by any method. The routes that
// share a path share a line: a proxy sends a path once, and refuses it written twice.
type line struct {
	Kind       scenario.PathKind
	Value      string
	Labyrinths []string
	Methods    []string // nil: a route of the path asks for no method, and so it takes them all
}

// merged returns the paths of a set as the lines a proxy writes, in the order of the set.
func merged(paths []scenario.Path) []line {
	var lines []line
	for _, path := range paths {
		i := slices.IndexFunc(lines, func(l line) bool { return l.Kind == path.Kind && l.Value == path.Value })
		if i < 0 {
			lines = append(lines, line{Kind: path.Kind, Value: path.Value, Methods: []string{}})
			i = len(lines) - 1
		}
		lines[i].Labyrinths = once(lines[i].Labyrinths, path.Labyrinth)
		switch {
		case path.Method == "":
			lines[i].Methods = nil
		case lines[i].Methods != nil:
			lines[i].Methods = once(lines[i].Methods, path.Method)
		}
	}
	return lines
}

// once appends a value to a list that lacks it and returns the list.
func once(list []string, value string) []string {
	if slices.Contains(list, value) {
		return list
	}
	return append(list, value)
}

// literal says whether a path a proxy takes can be written as it stands in the configuration
// of every proxy: it begins with a slash and holds letters, digits and -._~/ alone. Anything
// else — a space, a quote, a brace, a dollar, a percent — means something to one proxy or
// another; the route then stands by path_regex, and the agent names its paths for the proxy.
func literal(path scenario.Path) error {
	labyrinths := strings.Join(merged([]scenario.Path{path})[0].Labyrinths, ", ")
	if !strings.HasPrefix(path.Value, "/") {
		return fmt.Errorf("the %s path %q of %s does not begin with a slash", path.Kind, path.Value, labyrinths)
	}
	for _, c := range path.Value {
		if !plain(c) {
			return fmt.Errorf("the %s path %q of %s cannot be written for a proxy as it stands: it holds %q; route it by path_regex and name its paths for the proxy", path.Kind, path.Value, labyrinths, c)
		}
	}
	return nil
}

// plain says whether a character stands in the configuration of every proxy as it is: a
// letter, a digit, or one of -._~/.
func plain(c rune) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-._~/", c)
}

// taken returns the lines a proxy takes, in the order of the set: an exact path or a prefix.
func taken(lines []line) []line {
	var kept []line
	for _, l := range lines {
		if l.Kind == scenario.Exact || l.Kind == scenario.Prefix {
			kept = append(kept, l)
		}
	}
	return kept
}

// byPathRegex returns the lines that stand by a regular expression over the path alone and can
// be written on a line of the configuration of a proxy, in the order of the set. One that holds
// a line break cannot: it stands as a comment, as a regular expression over the whole request
// does.
func byPathRegex(lines []line) []line {
	var kept []line
	for _, l := range lines {
		if l.Kind == scenario.PathRegex && oneLine(l.Value) {
			kept = append(kept, l)
		}
	}
	return kept
}

// oneLine says whether a value holds no line break.
func oneLine(value string) bool {
	return !strings.ContainsAny(value, "\r\n")
}

// longestFirst returns the lines in the order a proxy checks them by the length of their
// value, the longest first.
func longestFirst(lines []line) []line {
	kept := slices.Clone(lines)
	slices.SortStableFunc(kept, func(a, b line) int { return len(b.Value) - len(a.Value) })
	return kept
}

// takesAny says whether a line takes any path: then every request goes to the tarpit.
func takesAny(lines []line) bool {
	return slices.ContainsFunc(lines, func(l line) bool { return l.Kind == scenario.Any })
}

// covered says whether a line needs no line of its own: a line takes any path, and the proxy
// then sends the whole site, whatever else the set routes.
func covered(l line, lines []line) bool {
	return l.Kind != scenario.Any && l.Kind != scenario.Regex && takesAny(lines)
}

// named is how a comment names a line: every labyrinth that routes the path, and the methods
// its routes ask for when they name any. A comment holds one line: a line break in any
// becomes a space.
func named(l line) string {
	one := func(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", " "), "\n", " ") }
	names := make([]string, len(l.Labyrinths))
	for i, name := range l.Labyrinths {
		names[i] = one(name)
	}
	name := strings.Join(names, ", ")
	if len(l.Methods) > 0 {
		name += ", " + one(strings.Join(l.Methods, ", "))
	}
	return name
}

// regular writes a comment for a line by a regular expression the proxy takes not: the
// labyrinths, the methods and the expression, a line of the expression to a line.
func regular(w io.Writer, l line) error {
	return regularWhy(w, l, "")
}

// regularWhy writes the comment of regular with why the proxy takes the expression not, when it
// is more than its being a regular expression.
func regularWhy(w io.Writer, l line, why string) error {
	if _, err := fmt.Fprintf(w, "# %s: a regular expression the proxy takes not%s\n", named(l), why); err != nil {
		return err
	}
	value := strings.ReplaceAll(l.Value, "\r\n", "\n")
	for _, line := range strings.Split(strings.ReplaceAll(value, "\r", "\n"), "\n") {
		if _, err := fmt.Fprintf(w, "# %s\n", line); err != nil {
			return err
		}
	}
	return nil
}

// say writes a line to a builder: a strings.Builder fails at nothing.
func say(b *strings.Builder, format string, args ...any) {
	_, _ = fmt.Fprintf(b, format, args...)
}

// indented writes every line a text of one line a time gives at the depth given: a comment
// stands at the depth of the line it stands beside.
type indented struct {
	w     io.Writer
	depth string
}

func (i indented) Write(p []byte) (int, error) {
	var written int
	for _, line := range strings.Split(strings.TrimSuffix(string(p), "\n"), "\n") {
		n, err := io.WriteString(i.w, i.depth+line+"\n")
		if err != nil {
			return written, err
		}
		written += n
	}
	return len(p), nil
}
