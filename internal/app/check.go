// SPDX-License-Identifier: MIT

package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/neurophant/succubus/internal/config"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/walk"
)

// walkBudget is the live requests one labyrinth may spend in the walk of a check: as many as
// the task of the field trial gave an attacker — its LIMITS state at most forty requests of
// HTTP in a run — the owner's design decision.
const walkBudget = 40

// crawler is the user agent of the crawler of a search engine, as the engine documents it:
// the allowlist of a site is read with it.
const crawler = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"

// checkAgent opens the user agent of every request a check makes, as the walk makes it, and
// the moment of the check ends it: the sessions of the check are told by the two together.
const checkAgent = "succubus-check/"

// The results of a line of the check.
const (
	Pass = "pass"
	Fail = "fail"
	Warn = "warn"
	Skip = "skip"
)

// Line is one row of the check: the check, its result, the fact and the fix.
type Line struct {
	ID     string `json:"id"`
	Result string `json:"result"`
	Fact   string `json:"fact"`
	Fix    string `json:"fix"`
}

// CheckOptions are what the command line gives a check.
type CheckOptions struct {
	Options
	Progress   io.Writer // where the walk of the set says each labyrinth as it is done; nil says nothing
	Target     string    // where the site answers: a scheme, a host and a port
	Management string    // where the listener of the management answers, an address as host:port; empty takes management.listen of the configuration
	Paths      []string  // the entrances named
	ProxyIP    string    // the address a proxy comes from, when the site stands behind one
	OwnAgents  []string  // the user agents of the tools of the operator, which the tarpit must leave alone
	Touches    []string  // the paths of doubles to touch
	Deep       bool      // ask the state with the longest pause too
}

// Failed says whether the lines carry a failure: the check ends the binary with 1 then.
// A warning is no failure.
func Failed(lines []Line) bool {
	return slices.ContainsFunc(lines, func(line Line) bool { return line.Result == Fail })
}

// Check runs the checks over the site the target names and returns a line for each, in the
// order of their numbers; the walk of the set gives a line by labyrinth where it judges one.
// The configuration is read from the path given, and the set from the directory or from the
// samples embedded in the binary; without a set the checks that need one are skipped. An
// error is a misuse: a target that reads not, or a configuration or a set that does not load.
func Check(ctx context.Context, opts CheckOptions) ([]Line, error) {
	target, err := siteOf(opts.Target)
	if err != nil {
		return nil, err
	}
	cfg, err := readConfig(opts.Options)
	if err != nil {
		return nil, err
	}
	// The address named is asked as it stands: one written with a scheme — as the target is —
	// would be asked as a host of its own name. Its form is refused here by the rule of the
	// configuration, as serve and reload refuse it.
	if opts.Management != "" {
		if err := config.ListenAddress("--management", opts.Management); err != nil {
			return nil, err
		}
	}
	var standing *Standing
	if opts.Demo || opts.ScenariosDir != "" {
		if standing, err = Load(opts.Options); err != nil {
			return nil, err
		}
		cfg = standing.Config
	}
	hold := time.Duration(float64(cfg.Limits.MaxHold.Duration)*cfg.DelayScale) + cfg.Limits.BudgetWait.Duration
	// The check keeps its connections to itself and closes them once it ends: nothing of it
	// stays with the caller.
	transport := http.DefaultTransport.(*http.Transport).Clone()
	defer transport.CloseIdleConnections()
	c := &checker{
		ctx: ctx, opts: opts, cfg: cfg, standing: standing, target: target, hold: hold, moment: moment(),
		client: &http.Client{Timeout: hold, Transport: transport},
	}
	return c.run()
}

// defaultPorts are the ports the schemes serve on where an address writes none, as IANA
// assigns them to the schemes: http on 80 and https on 443.
var defaultPorts = map[string]string{"http": "80", "https": "443"}

// siteOf reads where the site answers: a scheme — http where none is written — a host and a
// port, the one the scheme serves on where none is written; and nothing past them.
func siteOf(target string) (string, error) {
	if !strings.Contains(target, "://") {
		target = "http://" + target
	}
	site, err := url.Parse(target)
	if err != nil || site.Hostname() == "" {
		return "", errors.New("name the site with --target: its address, as http://127.0.0.1:8080")
	}
	port, known := defaultPorts[site.Scheme]
	if !known {
		return "", fmt.Errorf("the target %q: a site stands on http or on https", target)
	}
	if (site.Path != "" && site.Path != "/") || site.RawQuery != "" || site.Fragment != "" || site.User != nil {
		return "", fmt.Errorf("the target %q names a path, a query or a user: a site is a scheme, a host and a port", target)
	}
	if stated := site.Port(); stated != "" {
		port = stated
	}
	host := site.Hostname()
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	return site.Scheme + "://" + host + ":" + port, nil
}

// checker holds what the checks share: the command line, the configuration, the set, the
// site, the client, the moment of the check and what the walk came to.
type checker struct {
	ctx      context.Context
	opts     CheckOptions
	cfg      *config.Config
	standing *Standing
	target   string
	hold     time.Duration // the longest one answer of the run may hold the client, scaled, and the wait of a budget
	client   *http.Client
	moment   string // the moment the check began; it ends the user agent of every request the check makes, and tells the sessions of this check from the sessions of any other
	site     bool   // whether the site answered the first check
	report   walk.Report
	steps    []walk.Step // every live request of the walk, with what came of it
	lines    []Line
}

// agent is the user agent of a request of this check: the prefix of the check, a name, and
// the moment, which tells its sessions from the sessions of any other check.
func (c *checker) agent(name string) string {
	return checkAgent + name + "-" + c.moment
}

// run reads the checks in the order of their numbers.
func (c *checker) run() ([]Line, error) {
	c.siteAnswers()
	c.walks()
	c.promised()
	c.whole()
	c.stream()
	c.longest()
	c.clientAddress()
	c.allowlist()
	c.depth()
	c.tripwires()
	c.exposition()
	c.closed()
	c.realism()
	return c.lines, nil
}

// set returns the set the check was given, the doubles among them; nil without a set.
func (c *checker) set() []*scenario.Scenario {
	if c.standing == nil {
		return nil
	}
	return c.standing.Scenarios
}

// labyrinths are the set without its doubles: what is walked through the address of the site,
// for a double stands on an address of its own and the site answers its paths itself.
func (c *checker) labyrinths() []*scenario.Scenario {
	var set []*scenario.Scenario
	for _, sc := range c.set() {
		if !sc.Tripwire {
			set = append(set, sc)
		}
	}
	return set
}

// doubles are the doubles of the set, in its order.
func (c *checker) doubles() []*scenario.Scenario {
	var set []*scenario.Scenario
	for _, sc := range c.set() {
		if sc.Tripwire {
			set = append(set, sc)
		}
	}
	return set
}

// asks is what takes an ask to the site.
func (c *checker) asks() walk.Send {
	return walk.To(c.client, c.target)
}

// management is where the listener of the management answers for the check: the address
// named, else the one of the configuration; empty where neither can be known. A configuration
// that leaves the port to the system names no address: the run listens where the system said,
// and only --management can say where. C11 judges the configuration alone: the address named
// says where to ask, not where the run is bound.
func (c *checker) management() string {
	if c.opts.Management != "" {
		return c.opts.Management
	}
	if c.opts.ConfigPath == "" || strings.HasSuffix(c.cfg.Management.Listen, ":0") {
		return ""
	}
	return c.cfg.Management.Listen
}

// noManagement is the line of a check that reads the listener of the management while the
// check cannot say where it answers.
func (c *checker) noManagement(id string) {
	fact := "name the listener of the management with --management, or the configuration with --config"
	if c.opts.ConfigPath != "" {
		fact = fmt.Sprintf("management.listen of the configuration is %s: the system gives the port when the run starts — name the listener with --management",
			c.cfg.Management.Listen)
	}
	c.skipped(id, fact)
}

// add appends a line to the check. A fact is said on one line.
func (c *checker) add(id, result, fact, fix string) {
	c.lines = append(c.lines, Line{ID: id, Result: result, Fact: strings.ReplaceAll(strings.ReplaceAll(fact, "\r\n", " "), "\n", " "), Fix: fix})
}

// skipped appends a line the check did not judge, with what it would have needed.
func (c *checker) skipped(id, fact string) {
	c.add(id, Skip, fact, "")
}

// noSite is the line of a check that asks the site while the site does not answer.
func (c *checker) noSite(id string) {
	c.skipped(id, "the site does not answer — C1 says why")
}

// siteAnswers reads C1 and says whether the site answered: the checks that ask the site
// stand or fall with it. An answer whose body failed on the way still says the site
// answers — what came of the body is C3's to name.
func (c *checker) siteAnswers() {
	address := c.target + "/"
	answer := c.asks()(walk.Ask{Method: http.MethodGet, URL: "/", Agent: c.agent("site")})
	if answer.Err != nil && answer.Status == 0 {
		c.add("C1", Fail, fmt.Sprintf("%s does not answer: %v", address, answer.Err), "start the tarpit, or make the proxy pass the site")
		return
	}
	c.site = true
	c.add("C1", Pass, fmt.Sprintf("%s answers %d", address, answer.Status), "")
}

// allowlist reads C7: the agents the operator named and the crawler of a search engine are
// left alone — answered the page of forty-four, with no session of theirs taking a step. An
// agent of the operator held is a failure. The crawler is held the same way, but where the
// configuration given covers it by no pattern, the run holds it as that configuration asks:
// a warning, for a search crawler held is a warning of realism.
func (c *checker) allowlist() {
	if !c.site {
		c.noSite("C7")
		return
	}
	path := c.answered()
	if path == "" {
		c.skipped("C7", "no path of the set answered the walk: on any other path the fallback proves nothing")
		return
	}
	var faults []string
	defects := 0 // the faults that are the run's and not the configuration's
	for _, agent := range c.opts.OwnAgents {
		if caught, defect := c.held(path, agent); caught != "" {
			faults = append(faults, caught)
			if defect {
				defects++
			}
		}
	}
	spider, defect := c.held(path, crawler)
	if spider != "" && (c.opts.ConfigPath == "" || c.covers(crawler)) {
		faults = append(faults, spider)
		if defect {
			defects++
		}
	}
	switch {
	case len(faults) > 0:
		fix := "name the agents in exclude.user_agents of the configuration, and reload the run"
		if defects == len(faults) {
			// The fallback answered each, and a session was made all the same: no configuration says so.
			fix = "the run answers the fallback and makes a session all the same: a defect of the run"
		}
		c.add("C7", Fail, strings.Join(faults, "; "), fix)
	case spider != "":
		c.add("C7", Warn, fmt.Sprintf("%s, and %q is covered by no pattern of exclude.user_agents: the search crawler will be held", spider, crawler),
			"name a pattern for the crawler in exclude.user_agents of the configuration")
	default:
		fact := fmt.Sprintf("agents asked: %d; the fallback answered each", len(c.opts.OwnAgents)+1)
		if c.management() != "" {
			fact += ", and the run made no session of theirs"
		}
		c.add("C7", Pass, fact, "")
	}
}

// held asks the path of the set with an agent and returns what says the run did not leave it
// alone — it answered from the set, or a session under the agent took a step with the ask —
// and whether the fault is the run's own, the configuration leaving the agent alone. A
// session is read by the agent itself, before and after: a session that stood under it
// before says nothing of this ask, and a total of sessions that rose says of another client
// as well. Empty where the agent was left alone.
func (c *checker) held(path, agent string) (fault string, defect bool) {
	requests, known := c.under(agent)
	answer := c.asks()(walk.Ask{Method: http.MethodGet, URL: path, Agent: agent})
	switch {
	case answer.Err != nil && answer.Status == 0:
		return fmt.Sprintf("%q: %v", agent, answer.Err), false
	case answer.Status != http.StatusNotFound:
		return fmt.Sprintf("%q was answered %d", agent, answer.Status), false
	}
	if after, found := c.under(agent); after > requests || found && !known {
		return fmt.Sprintf("the run made a session for %q, which it was to leave alone", agent), true
	}
	return "", false
}

// under is what the statistics say of an agent: how many requests the sessions standing under
// it took, and whether any stands.
func (c *checker) under(agent string) (requests uint64, found bool) {
	report, err := c.stats()
	if err != nil || report == nil {
		return 0, false
	}
	for _, session := range report.Sessions {
		if session.UserAgent == agent {
			found = true
			requests += session.Requests
		}
	}
	return requests, found
}

// answered is the first path of the set the walk was answered from with the status of
// success; empty when there is none.
func (c *checker) answered() string {
	for _, trail := range c.report.Trails {
		for _, step := range trail.Steps {
			if step.Promised != nil && step.Status == http.StatusOK {
				return step.Ask.URL
			}
		}
	}
	return ""
}

// covers says whether a pattern of the user agents left alone takes an agent.
func (c *checker) covers(agent string) bool {
	sets, err := c.cfg.Sets()
	return err == nil && slices.ContainsFunc(sets.Agents, func(pattern *regexp.Regexp) bool { return pattern.MatchString(agent) })
}

// closed reads C11: the listener of the management stands on the loopback of its host, closed
// from the outside.
func (c *checker) closed() {
	if c.opts.ConfigPath == "" {
		c.skipped("C11", "name the configuration with --config")
		return
	}
	host, _, err := net.SplitHostPort(c.cfg.Management.Listen)
	ip := net.ParseIP(host)
	if err != nil || (host != "localhost" && (ip == nil || !ip.IsLoopback())) {
		c.add("C11", Fail, fmt.Sprintf("management.listen is %s: open from the outside", c.cfg.Management.Listen),
			"bind the listener of the management to the loopback, as the configuration of compose does")
		return
	}
	c.add("C11", Pass, fmt.Sprintf("management.listen is %s, on the loopback", c.cfg.Management.Listen), "")
}

// realism reads C13: the warnings of realism of the configuration and of the set it loads.
// None is a failure; each says what a deployment in the field would regret. The set is read
// under the configuration given, as the run reads it: without a configuration the warnings of
// a set would speak of the check's own reading and not of the run.
func (c *checker) realism() {
	if c.opts.ConfigPath == "" {
		c.skipped("C13", "name the configuration with --config")
		return
	}
	var lines []Line
	warn := func(fact, fix string) { lines = append(lines, Line{ID: "C13", Result: Warn, Fact: fact, Fix: fix}) }
	if len(c.cfg.Domains) == 0 {
		warn("domains are not set: the invented hosts stand under zones that are not delegated", "set domains in the configuration")
	}
	if c.cfg.ServeRobots && c.cfg.Robots == "" {
		warn("robots.txt is the text of the factory", "set robots in the configuration")
	}
	if c.cfg.Log.RequestsFile == "" {
		warn("the journal is off: no line of the requests is kept", "set log.requests_file in the configuration")
	}
	if c.cfg.RawReflection && c.opts.ProxyIP != "" {
		warn("a labyrinth that reflects raw stands in the set behind a proxy", "set raw_reflection: false, or keep the site off a proxy")
	}
	if c.standing != nil {
		for _, issue := range c.standing.Warnings {
			if issue.Rule == "W6" {
				warn(issue.Message, "set raw_reflection: true in the configuration, or take the labyrinth out of the directory")
			}
		}
	}
	if len(lines) == 0 {
		c.add("C13", Pass, "the configuration and the set raise no warning of realism", "")
		return
	}
	c.lines = append(c.lines, lines...)
}

// moment is the moment a walk started, in hexadecimal: it ends the user agent of its walks.
func moment() string {
	return strconv.FormatInt(time.Now().UnixNano(), 16)
}

// readBody returns the body of a response, closed behind.
func readBody(res *http.Response) ([]byte, error) {
	body, err := io.ReadAll(res.Body)
	return body, errors.Join(err, res.Body.Close())
}
