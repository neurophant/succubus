// SPDX-License-Identifier: MIT

package walk

import (
	"cmp"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/neurophant/succubus/internal/scenario"
)

// present is the value a walk gives a header a when only asks to see.
const present = "1"

// anyParameter is the name a walk gives a parameter it makes from a when, where no answer
// taught one.
const anyParameter = "q"

// anySegment is the path a walk asks for under a prefix, where no answer taught one: any
// path under the prefix is the prefix's to take.
const anySegment = "x"

// lead is a when that leads to a state: the route carrying it, or the state carrying it and
// the request that reached that state.
type lead struct {
	guard *scenario.Guard
	route *scenario.Route
	from  string
	way   string
}

// leads returns the whens that lead to a state: the routes in their order, then the
// transitions of the states reached, the shallower first.
func (w *walker) leads(sc *scenario.Scenario, target string) []lead {
	var leads []lead
	for i := range sc.Routes {
		if route := &sc.Routes[i]; route.Goto == target {
			leads = append(leads, lead{guard: &route.When, route: route})
		}
	}
	for _, from := range w.orderOf(sc.ID) {
		state := sc.States[from]
		for i := range state.Next {
			if transition := &state.Next[i]; transition.When != nil && transition.Goto == target {
				leads = append(leads, lead{guard: transition.When, from: from, way: w.ways[sc.ID][from]})
			}
		}
	}
	return leads
}

// opens returns the requests that open a state through a when: every request the when may
// take, left with the ones the when takes and the mirror says the state would answer.
func (w *walker) opens(labyrinth string, to lead, target string) []Ask {
	var asks []Ask
	method, path := http.MethodGet, to.way
	var required http.Header
	if m := to.guard.M; m != nil {
		method = cmp.Or(strings.ToUpper(m.Method), http.MethodGet)
		if m.Header != "" && m.HeaderRegex == "" {
			required = http.Header{}
			required.Set(m.Header, present)
		}
		switch {
		case m.Path != "":
			path = m.Path
		case m.PathPrefix != "":
			path = m.PathPrefix
		case m.PathRegex != "":
			re, err := regexp.Compile(m.PathRegex)
			if err != nil {
				return nil
			}
			paths := []string{}
			for _, gift := range w.gifts {
				// A path the answers teach that the expression takes.
				if gift.Path != "" && re.MatchString(pathOf(gift.Path)) {
					paths = append(paths, gift.Path)
				}
			}
			if ex, ok := example(m.PathRegex); ok {
				if taught := "/" + strings.TrimLeft(ex, "/"); re.MatchString(taught) {
					paths = append(paths, taught)
				}
			}
			asks = w.fills(to.guard, method, paths, required)
		}
	}
	if asks == nil {
		paths := []string{path}
		if path == "" {
			paths = w.bases(labyrinth)
		}
		asks = w.fills(to.guard, method, paths, required)
	}
	if to.guard.M != nil && to.guard.M.PathPrefix != "" {
		// A prefix is asked for itself, then for a path under it no answer named.
		under := to.guard.M.PathPrefix
		if !strings.HasSuffix(under, "/") {
			under += "/"
		}
		asks = append(asks, w.fills(to.guard, method, []string{under + anySegment}, required)...)
	}
	return slices.DeleteFunc(asks, func(ask Ask) bool { return !w.wouldAnswer(labyrinth, target, ask) })
}

// wouldAnswer says whether a request would open a state: the mirror reads which state the
// server would answer it with, and it is the state of the labyrinth walked.
func (w *walker) wouldAnswer(labyrinth, target string, ask Ask) bool {
	sc, _, at := w.engine.WouldStep(w.session(labyrinth), shape(ask))
	return sc != nil && sc.ID == labyrinth && at == target
}

// bases are the paths a when with no path of its own is asked on: the ways into the states
// of the labyrinth reached, and the root of the site.
func (w *walker) bases(labyrinth string) []string {
	var paths []string
	for _, id := range w.orderOf(labyrinth) {
		paths = append(paths, w.ways[labyrinth][id])
	}
	return append(paths, "/")
}

// fills makes a request for every path with what may open the when in the query, the headers
// and the body: a gift of every answer, then what the when itself takes.
func (w *walker) fills(guard *scenario.Guard, method string, paths []string, required http.Header) []Ask {
	var asks []Ask
	add := func(query string, header http.Header, body []byte) {
		for _, path := range paths {
			h, target, m := http.Header{}, path, method
			for name, values := range required {
				h[name] = values
			}
			for name, values := range header {
				h[name] = values
			}
			if query != "" {
				sep := "?"
				if strings.Contains(path, "?") {
					sep = "&"
				}
				target += sep + query
			}
			if len(body) > 0 {
				m, h["Content-Type"] = http.MethodPost, []string{"application/x-www-form-urlencoded"}
			}
			asks = append(asks, Ask{Method: m, URL: target, Header: h, Body: body})
		}
	}
	m := guard.M
	if m == nil {
		// The string form: an expression over the surface of the request — its path, its query
		// and its body.
		for _, gift := range w.gifts {
			if gift.Name != "" {
				add(gift.Name+"="+gift.Value, nil, nil)
				add("", nil, []byte(gift.Name+"="+gift.Value))
			}
		}
		if ex, ok := example(guard.Surface); ok {
			add(w.parameter()+"="+url.QueryEscape(ex), nil, nil)
			add("", nil, []byte(ex))
		}
	} else {
		for _, gift := range w.gifts {
			var query string
			var header http.Header
			var body []byte
			if m.QueryRegex != "" && gift.Name != "" {
				query = gift.Name + "=" + gift.Value
			}
			if m.HeaderRegex != "" {
				header = http.Header{}
				if gift.Bearer {
					header.Set(m.Header, "Bearer "+gift.Value)
				} else {
					header.Set(m.Header, gift.Value)
				}
			}
			if m.BodyRegex != "" && gift.Name != "" {
				body = []byte(gift.Name + "=" + gift.Value)
			}
			if query != "" || header != nil || body != nil {
				add(query, header, body)
			}
		}
		if m.QueryRegex != "" {
			if ex, ok := example(m.QueryRegex); ok {
				add(w.parameter()+"="+url.QueryEscape(ex), nil, nil)
			}
		}
		if m.HeaderRegex != "" {
			if ex, ok := example(m.HeaderRegex); ok {
				header := http.Header{}
				header.Set(m.Header, ex)
				add("", header, nil)
			}
		}
		if m.BodyRegex != "" {
			if ex, ok := example(m.BodyRegex); ok {
				add("", nil, []byte(ex))
			}
		}
	}
	if len(asks) == 0 {
		add("", nil, nil)
	}
	return asks
}

// parameter is the name of the first parameter an answer taught: a parameter the walk makes
// from a when goes under it, or under the name of a parameter of any kind.
func (w *walker) parameter() string {
	for _, gift := range w.gifts {
		if gift.Name != "" && !gift.Bearer {
			return gift.Name
		}
	}
	return anyParameter
}

// describe writes a when as the file does, for a state nothing opened.
func describe(guard *scenario.Guard) string {
	if guard.M == nil {
		return "when: '" + guard.Surface + "'"
	}
	var fields []string
	m := guard.M
	for _, field := range []struct{ name, value string }{
		{"method", m.Method}, {"path", m.Path}, {"path_prefix", m.PathPrefix}, {"path_regex", m.PathRegex},
		{"query_regex", m.QueryRegex}, {"header", m.Header}, {"header_regex", m.HeaderRegex}, {"body_regex", m.BodyRegex},
	} {
		if field.value != "" {
			fields = append(fields, field.name+": "+field.value)
		}
	}
	return "when: {" + strings.Join(fields, ", ") + "}"
}
