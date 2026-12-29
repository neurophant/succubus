// SPDX-License-Identifier: MIT

package server

import (
	"cmp"
	"io"
	"net/http"
	"net/netip"
	"regexp"
	"strings"
	"time"

	"github.com/neurophant/succubus/internal/config"
	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/metrics"
	"github.com/neurophant/succubus/internal/scenario"
)

// set is everything the handler answers from at one moment: the scenarios with their
// limits, whom to trust and whom to leave alone, and the metrics of the run. A reload puts
// a whole new set in place, and an answer in flight goes on from the set it started with.
type set struct {
	engine       *engine.Engine
	limits       *limits
	metrics      *metrics.Metrics
	trusted      []netip.Prefix // the proxies whose forwarded headers are believed
	excluded     []netip.Prefix // the networks left alone
	agents       []*regexp.Regexp
	paths        []string
	byAgent      bool
	bodyLimit    int64 // the most of a request's body that is read
	bodyWanted   bool  // whether a scenario of the set matches against the body of a request
	delayScale   float64
	maxHold      time.Duration // the longest one answer may hold a client
	robots       string        // the text of robots.txt: the operator's, or the factory one; empty while it is not served
	notFoundPage string        // the page of a request no route takes: the one set, or the factory one
	domains      []string      // the domains the invented hosts of an answer stand under
}

// newSet makes the set of a configuration and its scenarios, counting into the metrics; the
// names of every labyrinth derive from the seed given, the one the sessions derive from.
func newSet(cfg *config.Config, scenarios []*scenario.Scenario, m *metrics.Metrics, seed uint64) (*set, error) {
	sets, err := cfg.Sets()
	if err != nil {
		return nil, err
	}
	var robots string
	if cfg.ServeRobots {
		robots = cmp.Or(cfg.Robots, robotsBody)
	}
	return &set{
		engine:       engine.New(scenarios, seed),
		limits:       newLimits(cfg.Limits),
		metrics:      m,
		trusted:      sets.Trusted,
		excluded:     sets.Excluded,
		agents:       sets.Agents,
		paths:        sets.Paths,
		byAgent:      cfg.Session.Key == "ip+ua",
		bodyLimit:    cfg.Limits.BodyReadBytes(),
		bodyWanted:   readsBody(scenarios),
		delayScale:   cfg.DelayScale,
		maxHold:      cfg.Limits.MaxHold.Duration,
		robots:       robots,
		notFoundPage: cmp.Or(cfg.NotFoundPage, notFoundBody),
		domains:      cfg.Domains,
	}, nil
}

// readsBody says whether a scenario of the set matches against the body of a request: a
// route, or a transition, whose when looks at the body.
func readsBody(scenarios []*scenario.Scenario) bool {
	for _, sc := range scenarios {
		for i := range sc.Routes {
			if sc.Routes[i].When.ReadsBody() {
				return true
			}
		}
		for _, state := range sc.States {
			for i := range state.Next {
				when := state.Next[i].When
				if when != nil && when.ReadsBody() {
					return true
				}
			}
		}
	}
	return false
}

// leaves says whether the tarpit leaves a request alone, and by what: the address it
// comes from, the user agent it carries or the path it asks for. The empty string says it
// does not.
func (s *set) leaves(ip string, r *http.Request) string {
	if address, err := netip.ParseAddr(ip); err == nil && standsFor(s.excluded, address) {
		return reasonAddress
	}
	agent := r.UserAgent()
	for _, pattern := range s.agents {
		if pattern.MatchString(agent) {
			return reasonAgent
		}
	}
	for _, prefix := range s.paths {
		if strings.HasPrefix(r.URL.Path, prefix) {
			return reasonPath
		}
	}
	return ""
}

// shape is the form of an incoming request as the client sent it: the method, the decoded
// path and the query as it came.
func shape(r *http.Request) *scenario.Request {
	return &scenario.Request{Method: r.Method, Path: r.URL.Path, RawQuery: r.URL.RawQuery}
}

// request is the normalized shape of an incoming request; its body is read up to the limit
// only when a journal keeps the request or a scenario matches against the body.
func (s *set) request(r *http.Request, body bool) *scenario.Request {
	req := shape(r)
	req.Values, req.Header = r.URL.Query(), r.Header
	if body && r.Body != nil {
		// A body past the limit is cut, not refused: what was read is matched, and the rest
		// of the request is not waited for.
		req.Body, _ = io.ReadAll(http.MaxBytesReader(nil, r.Body, s.bodyLimit))
	}
	return req
}
