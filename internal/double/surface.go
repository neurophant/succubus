// SPDX-License-Identifier: MIT

package double

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Surface is what a capture says of one service: the routes it answers, each with the status
// and the type of its answer — and no value of the service. The service is the host named, or
// the host the capture asks the most: a capture holds every request a page made, to the
// services of others among them.
type Surface struct {
	Host    string // named to the operator alone: the draft and the instruction never carry it
	Routes  []*Route
	LeftOut int // the entries of the capture that went to other hosts
}

// Route is one way into a service: the method and the path of the request, and the answer the
// service gave.
type Route struct {
	Method   string
	Path     string   // the path as the capture shows it, when no segment of it is a value
	Pattern  string   // the regular expression of the path, when a segment of it is a value
	Query    []string // the names of the parameters of the query, in the order of the request
	Post     PostData // the body of the request: its type and the names of the parameters of its form
	Status   int
	Type     string // the MIME type of the answer
	Redirect bool   // the answer sends the client to another address
	Text     string // the answer the shape is taken of; empty when the capture holds no text of it

	seen []Entry // every entry of the route, in the order of the capture
}

// Of takes the surface of one service out of a capture: the host named, and when none is
// named, the one the capture asks the most — of two asked as often, the one asked first. The
// entries of every other host are left out. The routes that name their path stand first, in
// the order of the capture, and after them the routes whose path holds a value: a route is
// read in order, and a name is more than a pattern.
func Of(c Capture, host string) (*Surface, error) {
	if len(c.Entries) == 0 {
		return nil, errors.New("the capture holds no entry that got an answer")
	}
	if host == "" {
		host = mostAsked(c)
	}
	out := &Surface{Host: host}
	var named, patterned []*Route
	byKey := map[string]*Route{}
	for _, entry := range c.Entries {
		if entry.URL.Host != host {
			out.LeftOut++
			continue
		}
		path, pattern := routePath(entry.URL.Path)
		key := entry.Method + " " + path + pattern
		route := byKey[key]
		if route == nil {
			route = &Route{Method: entry.Method, Path: path, Pattern: pattern, Query: names(entry.URL.RawQuery), Post: entry.Post}
			byKey[key] = route
			if pattern == "" {
				named = append(named, route)
			} else {
				patterned = append(patterned, route)
			}
		}
		route.seen = append(route.seen, entry)
	}
	if len(byKey) == 0 {
		return nil, fmt.Errorf("no entry of the capture went to the host %s", host)
	}
	out.Routes = append(named, patterned...)
	for _, route := range out.Routes {
		route.settle()
	}
	return out, nil
}

// mostAsked returns the host the capture asks the most, and of two asked as often the one
// asked first.
func mostAsked(c Capture) string {
	counts := map[string]int{}
	best := c.Entries[0].URL.Host
	for _, entry := range c.Entries {
		if counts[entry.URL.Host]++; counts[entry.URL.Host] > counts[best] {
			best = entry.URL.Host
		}
	}
	return best
}

// settle ends the reading of a route: it answered with one status — the one that came the
// most often, and of equal counts the one that came first — and its answer is that of the
// first entry that carries the status.
func (r *Route) settle() {
	counts, first := map[int]int{}, []int{}
	for _, entry := range r.seen {
		if counts[entry.Status] == 0 {
			first = append(first, entry.Status)
		}
		counts[entry.Status]++
	}
	best := first[0]
	for _, status := range first[1:] {
		if counts[status] > counts[best] {
			best = status
		}
	}
	r.Status = best
	r.Redirect = slices.Contains([]int{
		http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect,
	}, best)
	for _, entry := range r.seen {
		if entry.Status == best {
			r.Type, r.Text = entry.Type, entry.Text
			break
		}
	}
	r.seen = nil
}

// routePath reads the path of a request as a route takes it. A segment that carries a digit
// is a value — a number, a date, a version, a hash — and stands as any segment of its kind
// in a regular expression; the extension of a file stays, that an image is not answered as a
// script. The rest of the path is the surface itself, and the route names it as it is.
func routePath(path string) (string, string) {
	segments := strings.Split(path, "/")
	value := false
	for i, segment := range segments {
		if strings.ContainsFunc(segment, unicode.IsDigit) {
			segments[i], value = `[^/]+`+fileEnd(segment), true
		} else {
			segments[i] = regexp.QuoteMeta(segment)
		}
	}
	if !value {
		return path, ""
	}
	return "", "^" + strings.Join(segments, "/") + "$"
}

// fileEnd returns the end of the name of a file — a dot and letters after it — when the
// segment is the name of a file, and nothing otherwise.
func fileEnd(segment string) string {
	dot := strings.LastIndexByte(segment, '.')
	if dot < 1 || dot == len(segment)-1 {
		return ""
	}
	end := segment[dot+1:]
	if strings.ContainsFunc(end, func(r rune) bool { return !unicode.IsLetter(r) }) {
		return ""
	}
	return regexp.QuoteMeta(segment[dot:])
}

// names returns the names of the parameters of a query, decoded, in their order, each once.
func names(rawQuery string) []string {
	var out []string
	for rawQuery != "" {
		var pair string
		pair, rawQuery, _ = strings.Cut(rawQuery, "&")
		name, _, _ := strings.Cut(pair, "=")
		if decoded, err := url.QueryUnescape(name); err == nil && decoded != "" && !slices.Contains(out, decoded) {
			out = append(out, decoded)
		}
	}
	return out
}
