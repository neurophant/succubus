// SPDX-License-Identifier: MIT

package proxy

import (
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/neurophant/succubus/internal/scenario"
)

// writeIngress writes the paths of an Ingress: an exact path as pathType Exact, a prefix as
// pathType Prefix, the root as a Prefix for a route that takes any path, and a regular
// expression over the path as pathType ImplementationSpecific — each with the Service of the
// tarpit as its backend. The controller reads a path of that type as an expression when the
// Ingress carries use-regex — and then reads every path of its host as a case-insensitive
// expression from its start, whatever its type. So where the set routes by an expression, an
// exact path is written as an expression that ends where the path ends, and stays exact; a set
// that routes by no expression takes no annotation and keeps its literal paths. An expression
// goes as the path ingressPath makes of it, in the double quotes of YAML; one that cannot be a
// path is a comment that says why, as a regular expression over the whole request is a comment,
// and one over the path that holds a line break. The lines are the list of paths under http of
// a rule, written at the depth they take there; with no path an Ingress takes, the comments
// stand alone.
func writeIngress(w io.Writer, lines []line, _ Upstream) error {
	var b strings.Builder
	at := ""
	if len(taken(lines)) > 0 || takesAny(lines) || byExpression(lines) {
		at = "        "
		b.WriteString(at + "paths:\n")
	}
	item := at
	if at != "" {
		item += "  "
	}
	for _, l := range lines {
		if covered(l, lines) {
			continue
		}
		w := indented{&b, item}
		var err error
		switch {
		case l.Kind == scenario.Regex, l.Kind == scenario.PathRegex && !oneLine(l.Value):
			err = regular(w, l)
		case l.Kind == scenario.PathRegex:
			err = writeExpression(w, l)
		case l.Kind == scenario.Prefix:
			err = writePath(w, l, "", l.Value, "Prefix")
		case l.Kind == scenario.Any:
			err = writePath(w, l, ": every path", "/", "Prefix")
		case byExpression(lines):
			err = writePath(w, l, ": an exact path, as an expression",
				quoted(regexp.QuoteMeta(l.Value)+"$"), "ImplementationSpecific")
		default:
			err = writePath(w, l, "", l.Value, "Exact")
		}
		if err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// writePath writes a path of the list: the comment above it, the path, its type and the Service
// of the tarpit on the port of the manifests.
func writePath(w io.Writer, l line, comment, value, pathType string) error {
	_, err := fmt.Fprintf(w, "# %s%s\n- path: %s\n  pathType: %s\n  backend:\n    service:\n      name: %s\n      port:\n        number: %d\n",
		named(l), comment, value, pathType, Service, ServicePort)
	return err
}

// writeExpression writes a line by a regular expression over the path: as a path when
// ingressPath makes one of it, and as a comment that says why when it cannot.
func writeExpression(w io.Writer, l line) error {
	expression, fromStart, ok := ingressPath(l.Value)
	if !ok {
		return regularWhy(w, l, ": the Ingress reads a path from its start and takes one that begins with "+
			"^/, with (^|/) or with a slash alone")
	}
	return writePath(w, l, ": a regular expression over the path"+fromStart, quoted(expression), "ImplementationSpecific")
}

// byExpression says whether the set routes by an expression over the path the Ingress takes: then
// use-regex stands on the Ingress, and every literal path is read as an expression.
func byExpression(lines []line) bool {
	return slices.ContainsFunc(lines, func(l line) bool {
		_, _, ok := ingressPath(l.Value)
		return ok && l.Kind == scenario.PathRegex && oneLine(l.Value) && !covered(l, lines)
	})
}

// ingressPath makes the path of an Ingress out of an expression over the path, and says when the
// Ingress reads it from the start of the path alone. The API server takes a path that begins
// with a slash, and the controller puts a start before every path. An expression that names its
// own start loses it: the start of the controller is the same. One that begins with (^|/) — the
// start or a slash — goes with the slash of the start alone: the controller reads from the
// start, and a path at depth stays with the site. One that begins with a slash goes as it is,
// read from the start the same way. An expression that begins with anything else cannot be a
// path.
func ingressPath(expression string) (path string, fromStart string, ok bool) {
	const atDepth = ", read from the start of the path alone"
	switch {
	case strings.HasPrefix(expression, "^/"):
		return expression[1:], "", true
	case strings.HasPrefix(expression, "(^|/)"):
		return "/" + expression[len("(^|/)"):], atDepth, true
	case strings.HasPrefix(expression, "/"):
		return expression, atDepth, true
	}
	return "", "", false
}

// quoted writes an expression as a scalar of YAML in double quotes: the controller reads the
// path back as it was written, whatever the expression holds.
func quoted(expression string) string {
	return `"` + yamlString(expression) + `"`
}
