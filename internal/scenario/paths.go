// SPDX-License-Identifier: MIT

package scenario

// PathKind is how a route takes a path: one path alone, everything under a prefix, by a
// regular expression over the path, by one over the whole request, or any path at all.
type PathKind string

// The kinds of a path of a route.
const (
	Exact     PathKind = "exact"      // the path alone
	Prefix    PathKind = "prefix"     // every path that begins with the prefix
	PathRegex PathKind = "path-regex" // the paths a regular expression over the path alone takes: every proxy writes it as a path
	Regex     PathKind = "regex"      // a regular expression over the whole request: a proxy takes none
	Any       PathKind = "any"        // whatever path is asked: the route looks at the method, the query, the headers or the body alone
)

// Path is a route of a labyrinth as a proxy reads it: the labyrinth, how the route takes
// a path, the method it asks for — none, and every method — and the path, the prefix or
// the expression as the scenario states it; nothing for a route that takes any path.
type Path struct {
	Labyrinth string
	Kind      PathKind
	Method    string
	Value     string
}

// Paths returns every route of the set in its order, each by the path a proxy sends to the
// tarpit — the routes of the doubles only where doubles is set: a double stands on an address
// of its own, and the paths of the site are not sent to it. A matcher gives the path it names
// — the exact one before the prefix before the regular expression over the path — with its
// method; a when in its string form is a regular expression over the whole request; a route
// that names no path takes any path.
func Paths(scenarios []*Scenario, doubles bool) []Path {
	var paths []Path
	for _, sc := range scenarios {
		if sc.Tripwire && !doubles {
			continue
		}
		for _, route := range sc.Routes {
			paths = append(paths, pathOf(sc.ID, route.When))
		}
	}
	return paths
}

// pathOf reads one when as a path of a proxy.
func pathOf(labyrinth string, when Guard) Path {
	path := Path{Labyrinth: labyrinth, Kind: Any}
	switch {
	case when.M == nil:
		if when.Surface != "" {
			path.Kind, path.Value = Regex, when.Surface
		}
	case when.M.Path != "":
		path.Kind, path.Value, path.Method = Exact, when.M.Path, when.M.Method
	case when.M.PathPrefix != "":
		path.Kind, path.Value, path.Method = Prefix, when.M.PathPrefix, when.M.Method
	case when.M.PathRegex != "":
		path.Kind, path.Value, path.Method = PathRegex, when.M.PathRegex, when.M.Method
	default:
		path.Method = when.M.Method
	}
	return path
}
