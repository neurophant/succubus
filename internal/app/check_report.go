// SPDX-License-Identifier: MIT

package app

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"github.com/neurophant/succubus/internal/metrics"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/walk"
)

// The paths of the listener of the management a check reads.
const (
	statsPath      = "/stats.json"
	metricsPath    = "/metrics"
	tripwireSeries = "succubus_tripwire_requests_total"
)

// trusted says whether the configuration the check read names the address among the proxies
// whose forwarded headers the run believes.
func (c *checker) trusted(address string) bool {
	addr, err := netip.ParseAddr(address)
	if err != nil {
		return false
	}
	sets, err := c.cfg.Sets()
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	return slices.ContainsFunc(sets.Trusted, func(network netip.Prefix) bool { return network.Contains(addr) })
}

// local says whether an address is the loopback or stands on an interface of the host the check
// runs on: the proxy named by it may be the host of the check itself.
func local(address string) bool {
	addr, err := netip.ParseAddr(address)
	if err != nil {
		return false
	}
	if addr = addr.Unmap(); addr.IsLoopback() {
		return true
	}
	interfaces, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}
	return slices.ContainsFunc(interfaces, func(standing net.Addr) bool {
		prefix, err := netip.ParsePrefix(standing.String())
		return err == nil && prefix.Addr().Unmap() == addr
	})
}

// clientAddress reads C6: the run sees the address of the check and not the address of the
// proxy before it — which says the proxies the run trusts are not named.
func (c *checker) clientAddress() {
	if c.opts.ProxyIP == "" {
		c.skipped("C6", "name the address of the proxy with --proxy-ip")
		return
	}
	if c.management() == "" {
		c.noManagement("C6")
		return
	}
	report, err := c.stats()
	if err != nil {
		c.add("C6", Fail, c.unanswered(err), "start the run, or make the listener of the management answer")
		return
	}
	sessions := checkSessions(report, c.moment)
	if len(sessions) == 0 {
		c.skipped("C6", "the session of the check stands not among the sessions of the statistics, which name a limited number")
		return
	}
	if seen := sessions[0].IP; seen == c.opts.ProxyIP {
		// The check may stand where the proxy stands: the run then believes the proxy, and the
		// header carries the address of the check, which is the address of the proxy itself —
		// nothing tells one from the other, and the line says so.
		if c.trusted(seen) && local(seen) {
			c.add("C6", Warn, fmt.Sprintf("the run sees %s, the address of the proxy and of the check alike", seen), "run the check from another host to tell the client from the proxy")
			return
		}
		c.add("C6", Fail, fmt.Sprintf("the run sees the proxy itself, %s", seen), "name the proxy in trusted_proxies of the configuration, and reload the run")
		return
	}
	c.add("C6", Pass, fmt.Sprintf("the run sees the check at %s, and the proxy stands at %s", sessions[0].IP, c.opts.ProxyIP), "")
}

// depth reads C8: every labyrinth of the set — a double stands apart — took a step in a session of the check, and the
// check reached the depth the labyrinth promises — read over every session, for a labyrinth
// is entered from the session of another where the server tells sessions apart by the agent.
func (c *checker) depth() {
	if c.management() == "" {
		c.noManagement("C8")
		return
	}
	report, err := c.stats()
	if err != nil {
		c.add("C8", Fail, c.unanswered(err), "start the run, or make the listener of the management answer")
		return
	}
	sessions := checkSessions(report, c.moment)
	if len(sessions) == 0 {
		c.skipped("C8", "the session of the check stands not among the sessions of the statistics, which name a limited number")
		return
	}
	if c.standing == nil {
		c.skipped("C8", "name a set with --scenarios or --demo")
		return
	}
	labyrinths := c.labyrinths()
	if len(labyrinths) == 0 {
		c.skipped("C8", "the set holds a double alone: ask it with --touch on the address of its own")
		return
	}
	var faults []string
	for _, sc := range labyrinths {
		steps, reached, found := walked(sessions, sc.ID)
		deepest := deepest(walk.States(sc))
		switch {
		case !found || steps == 0:
			faults = append(faults, fmt.Sprintf("%s took no step: its route does not reach the trap", sc.ID))
		case reached < deepest:
			faults = append(faults, fmt.Sprintf("%s reached the depth %d of %d", sc.ID, reached, deepest))
		}
	}
	if len(faults) > 0 {
		c.add("C8", Fail, strings.Join(faults, "; "), "read the lines of C12 for the labyrinth: the way on is missing or cut")
		return
	}
	count := fmt.Sprintf("%d labyrinths", len(labyrinths))
	if len(labyrinths) == 1 {
		count = "1 labyrinth"
	}
	c.add("C8", Pass, count+" took a step and reached the depth promised", "")
}

// tripwires reads C9 by path: the counter of the answers of the doubles rose after the path
// was asked.
func (c *checker) tripwires() {
	if len(c.opts.Touches) == 0 {
		c.skipped("C9", "name the path of a double with --touch")
		return
	}
	if c.management() == "" {
		c.noManagement("C9")
		return
	}
	for _, path := range c.opts.Touches {
		before, err := c.counted()
		if err != nil {
			c.add("C9", Fail, c.unanswered(err), "start the run, or make the listener of the management answer")
			continue
		}
		answer := c.asks()(walk.Ask{Method: http.MethodGet, URL: path, Agent: c.agent("touch")})
		after, err := c.counted()
		if err != nil {
			c.add("C9", Fail, c.unanswered(err), "start the run, or make the listener of the management answer")
			continue
		}
		if after <= before {
			c.add("C9", Fail, fmt.Sprintf("%s: %s did not rise — %d, the answer was %d", path, tripwireSeries, after, answer.Status),
				"the double is not in the set, or the path is not its route: read the lines of the validate of the set")
			continue
		}
		c.add("C9", Pass, fmt.Sprintf("%s: %s rose from %d to %d", path, tripwireSeries, before, after), "")
	}
}

// exposition reads C10: the listener of the management gives the exposition of Prometheus
// with the series of the tarpit.
func (c *checker) exposition() {
	if c.management() == "" {
		c.noManagement("C10")
		return
	}
	body, err := c.get("http://" + c.management() + metricsPath)
	if err != nil {
		c.add("C10", Fail, c.unanswered(err), "start the run, or make the listener of the management answer")
		return
	}
	series := 0
	for line := range strings.Lines(string(body)) {
		if strings.HasPrefix(line, "succubus_") {
			series++
		}
	}
	if series == 0 {
		c.add("C10", Fail, "the exposition carries no series succubus_", "the listener answers with something else: read what stands before the tarpit")
		return
	}
	c.add("C10", Pass, fmt.Sprintf("the exposition carries %d lines of the series succubus_", series), "")
}

// stats reads the statistics of the run from the listener of the management; nil where the
// check names none.
func (c *checker) stats() (*metrics.Report, error) {
	if c.management() == "" {
		return nil, nil
	}
	body, err := c.get("http://" + c.management() + statsPath)
	if err != nil {
		return nil, err
	}
	var report metrics.Report
	if err := json.Unmarshal(body, &report); err != nil {
		return nil, fmt.Errorf("%s: %w", statsPath, err)
	}
	return &report, nil
}

// counted sums the counter of the answers of the doubles over every series of it.
func (c *checker) counted() (uint64, error) {
	body, err := c.get("http://" + c.management() + metricsPath)
	if err != nil {
		return 0, err
	}
	var total uint64
	for line := range strings.Lines(string(body)) {
		_, value, found := strings.Cut(line, "} ")
		if !found || !strings.HasPrefix(line, tripwireSeries+"{") {
			continue
		}
		if count, err := strconv.ParseUint(strings.Fields(value)[0], 10, 64); err == nil {
			total += count
		}
	}
	return total, nil
}

// get sends a GET to an address of the listener of the management and returns the body of
// its answer.
func (c *checker) get(address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(c.ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	res, err := c.client.Do(req) //nolint:gosec // the address is the operator's own: the command line or the configuration
	if err != nil {
		return nil, err
	}
	body, err := readBody(res)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("it answers %d", res.StatusCode)
	}
	return body, nil
}

// unanswered is the fact of a listener of the management that answered not.
func (c *checker) unanswered(err error) string {
	return fmt.Sprintf("the listener of the management at %s answers not: %v", c.management(), err)
}

// checkSessions are the sessions of the statistics this check made: every request of a check
// ends its user agent with the moment of the check, which tells its sessions from the sessions
// of any other check over the same run.
func checkSessions(report *metrics.Report, moment string) []metrics.SessionStats {
	return slices.DeleteFunc(slices.Clone(report.Sessions), func(s metrics.SessionStats) bool {
		return !strings.HasPrefix(s.UserAgent, checkAgent) || !strings.HasSuffix(s.UserAgent, "-"+moment)
	})
}

// walked is how far the sessions walked a labyrinth: its steps taken together, and the
// deepest depth any of their tracks reached.
func walked(sessions []metrics.SessionStats, labyrinth string) (steps, depth int, found bool) {
	for i := range sessions {
		for j := range sessions[i].Tracks {
			if track := &sessions[i].Tracks[j]; track.Scenario == labyrinth {
				found = true
				steps += track.Steps
				depth = max(depth, track.Depth)
			}
		}
	}
	return steps, depth, found
}

// deepest is the depth of the deepest state of a labyrinth a walk counts.
func deepest(states []*scenario.State) int {
	var depth int
	for _, state := range states {
		depth = max(depth, state.Depth)
	}
	return depth
}
