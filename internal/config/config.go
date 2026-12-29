// SPDX-License-Identifier: MIT

// Package config holds what the operator sets: where the tarpit listens, how long it
// holds a client, whom it leaves alone and what a scenario may ask for.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"net"
	"net/netip"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"
)

// bytesPerKB is how many bytes a kilobyte of a size in the configuration holds, and
// kilobytesPerMB how many of them a megabyte holds.
const (
	bytesPerKB     = 1024
	kilobytesPerMB = 1024
)

// The bounds of a name of a host are what RFC 1035, section 2.3.4, states for them: a
// label is sixty-three octets at most, and a name two hundred and fifty-five octets on the
// wire. The wire form counts a byte of length before every label and the empty root label,
// which takes two octets of the name: its text is two hundred and fifty-three characters
// at most.
const (
	maxDomainLabel = 63
	maxDomainName  = 253
)

// Duration is a span of time written as the time package reads it: 30m, 2s.
type Duration struct{ time.Duration }

// UnmarshalYAML reads a span of time from the text of its node.
func (d *Duration) UnmarshalYAML(value *yaml.Node) error {
	var text string
	if err := value.Decode(&text); err != nil {
		return err
	}
	parsed, err := time.ParseDuration(text)
	if err != nil {
		return fmt.Errorf("line %d: a span of time as the time package reads it, like 30m or 2s, and not %q", value.Line, text)
	}
	d.Duration = parsed
	return nil
}

// Config is the whole configuration of a run; every field has its default.
type Config struct {
	Listen         string     `yaml:"listen"`
	Management     Management `yaml:"management"`
	Seed           uint64     `yaml:"seed"`
	Session        Session    `yaml:"session"`
	Limits         Limits     `yaml:"limits"`
	DelayScale     float64    `yaml:"delay_scale"`
	Fallback       string     `yaml:"fallback"`
	TrustedProxies []string   `yaml:"trusted_proxies"`
	Domains        []string   `yaml:"domains"`        // the domains the invented hosts stand under; empty keeps zones that are not delegated
	RawReflection  bool       `yaml:"raw_reflection"` // a labyrinth with a state that reflects raw loads; off, such a labyrinth is left out of the set
	Exclude        Exclude    `yaml:"exclude"`
	Dashboard      Dashboard  `yaml:"dashboard"`
	Log            Log        `yaml:"log"`
	ServeRobots    bool       `yaml:"serve_robots"`
	Robots         string     `yaml:"robots"`         // the text of robots.txt; empty keeps the factory one
	NotFoundPage   string     `yaml:"not_found_page"` // the page of a request no route takes; empty keeps the factory one
}

// Management is the listener that reports about the tarpit and is not opened to the world.
type Management struct {
	Listen string `yaml:"listen"`
}

// Session is how clients are told apart and how long the tarpit remembers one.
type Session struct {
	Key string   `yaml:"key"` // ip, or ip+ua
	TTL Duration `yaml:"ttl"`
	Max int      `yaml:"max"`
}

// Limits bound what a run spends on its attackers.
type Limits struct {
	MaxConcurrentStreams int      `yaml:"max_concurrent_streams"`
	BloatBudgetMB        int      `yaml:"bloat_budget_mb"`
	BudgetWait           Duration `yaml:"budget_wait"`
	MaxHold              Duration `yaml:"max_hold"`
	MaxBodyReadKB        int      `yaml:"max_body_read_kb"`
	MaxBloatKB           int      `yaml:"max_bloat_kb"`
}

// BudgetBytes returns the memory set aside under the generated bodies, in bytes.
func (l Limits) BudgetBytes() int64 {
	return int64(l.BloatBudgetMB) * kilobytesPerMB * bytesPerKB
}

// BodyReadBytes returns the most of a request's body that is read, in bytes.
func (l Limits) BodyReadBytes() int64 {
	return int64(l.MaxBodyReadKB) * bytesPerKB
}

// Exclude names whom the tarpit leaves alone: search engines, uptime checks, its own
// operator's networks, the paths a browser asks for on its own.
type Exclude struct {
	UserAgents []string `yaml:"user_agents"`
	Paths      []string `yaml:"paths"`
	CIDRs      []string `yaml:"cidrs"`
}

// Dashboard is the table of the standing the tarpit prints while it runs.
type Dashboard struct {
	Enabled  bool     `yaml:"enabled"`
	Interval Duration `yaml:"interval"`
}

// Log is how the tarpit reports about itself.
type Log struct {
	Level        string `yaml:"level"`
	Format       string `yaml:"format"`        // console, or json
	RequestsFile string `yaml:"requests_file"` // the file of the journal of the requests; empty keeps no journal
}

// defaultUserAgents are the user agents the tarpit leaves alone by default: the crawlers
// of the search engines and the probes of the uptime services.
var defaultUserAgents = []string{
	`(?i)(googlebot|bingbot|yandexbot|baiduspider|duckduckbot|slurp|applebot)`,
	`(?i)(uptime|statuscake|pingdom|site24x7|blackbox_exporter)`,
}

// Default returns the configuration of a run that sets nothing. Every value in it is the
// owner's design decision: where the tarpit and its management listen, how a session is
// told apart, how long it lives and how many live, what a run spends on its attackers —
// the streams answering at once, the memory under generated bodies and how long a body
// waits for it, the longest hold of one answer, the body of a request that is read and the
// largest body a scenario may ask for — the scale of the delays, the loopback addresses
// whose forwarded headers are trusted, and how often the table refreshes.
func Default() Config {
	return Config{
		Listen:     ":8080",
		Management: Management{Listen: "127.0.0.1:9091"},
		Session: Session{
			Key: "ip+ua",
			TTL: Duration{30 * time.Minute},
			Max: 10000,
		},
		Limits: Limits{
			MaxConcurrentStreams: 1000,
			BloatBudgetMB:        64,
			BudgetWait:           Duration{2 * time.Second},
			MaxHold:              Duration{120 * time.Second},
			MaxBodyReadKB:        8,
			// One limit on the size of a generated document for every set: a document stays light.
			MaxBloatKB: 64,
		},
		DelayScale:     1.0,
		Fallback:       "not_found",
		TrustedProxies: []string{"127.0.0.1/32", "::1/128"},
		Exclude: Exclude{
			UserAgents: slices.Clone(defaultUserAgents),
			Paths:      []string{"/favicon.ico", "/robots.txt", "/.well-known/"},
			CIDRs:      []string{},
		},
		Dashboard:   Dashboard{Enabled: true, Interval: Duration{2 * time.Second}},
		Log:         Log{Level: "info", Format: "console"},
		ServeRobots: true,
	}
}

// Load reads the configuration of a file over the defaults; a file that is not there
// leaves the defaults, and a key the file states that the configuration does not hold
// fails the load.
func Load(path string) (*Config, error) {
	cfg := Default()
	if path == "" {
		return &cfg, nil
	}
	text, err := os.ReadFile(path) //nolint:gosec // the path is the operator's own, given on the command line
	if errors.Is(err, os.ErrNotExist) {
		return &cfg, nil
	}
	if err != nil {
		return nil, err
	}
	decoder := yaml.NewDecoder(bytes.NewReader(text))
	decoder.KnownFields(true)
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &cfg, nil
}

// Validate reports every field of the configuration a run cannot start from.
func (c *Config) Validate() error {
	var errs []error
	check := func(err error) {
		if err != nil {
			errs = append(errs, err)
		}
	}

	check(ListenAddress("listen", c.Listen))
	check(ListenAddress("management.listen", c.Management.Listen))

	if c.Session.Key != "ip" && c.Session.Key != "ip+ua" {
		check(errors.New("session.key: ip and ip+ua are the two ways to tell sessions apart, and not " + strconv.Quote(c.Session.Key)))
	}
	if c.Session.TTL.Duration <= 0 {
		check(errors.New("session.ttl: a session lives for a span of time, and not " + strconv.Quote(c.Session.TTL.String())))
	}
	if c.Session.Max < 0 {
		check(errors.New("session.max: zero is no limit, and a count is never below it"))
	}

	if c.Limits.MaxConcurrentStreams < 1 {
		check(errors.New("limits.max_concurrent_streams: at least one stream answers at a time"))
	}
	if c.Limits.BloatBudgetMB < 1 {
		check(errors.New("limits.bloat_budget_mb: at least one megabyte is set aside for bodies"))
	}
	if c.Limits.BudgetWait.Duration < 0 {
		check(errors.New("limits.budget_wait: a wait is never below zero"))
	}
	if c.Limits.MaxHold.Duration <= 0 {
		check(errors.New("limits.max_hold: a held answer lasts a span of time, and not " + strconv.Quote(c.Limits.MaxHold.String())))
	}
	if c.Limits.MaxBodyReadKB < 1 {
		check(errors.New("limits.max_body_read_kb: at least one kilobyte of a body is read"))
	}
	if c.Limits.MaxBloatKB < 1 {
		check(errors.New("limits.max_bloat_kb: a body is at least one kilobyte"))
	}
	if int64(c.Limits.MaxBloatKB) > int64(c.Limits.BloatBudgetMB)*kilobytesPerMB {
		check(errors.New("limits.bloat_budget_mb: the budget holds no body of limits.max_bloat_kb"))
	}

	if c.DelayScale < 0 || math.IsNaN(c.DelayScale) {
		check(errors.New("delay_scale: a multiplier of delays is zero or more"))
	}
	for _, domain := range c.Domains {
		if !domainName(domain) {
			check(errors.New("domains: a name of a host in lowercase letters, digits, the hyphen and dots, like corp.example.com, and not " + strconv.Quote(domain)))
		}
	}
	if c.Fallback != "not_found" {
		check(errors.New("fallback: not_found is the one answer when no route takes a request; a scenario as the fallback is not made, and not " + strconv.Quote(c.Fallback)))
	}

	_, err := c.Sets()
	check(err)

	if !slices.Contains([]string{"debug", "info", "warn", "error"}, c.Log.Level) {
		check(errors.New("log.level: debug, info, warn or error, and not " + strconv.Quote(c.Log.Level)))
	}
	if c.Log.Format != "console" && c.Log.Format != "json" {
		check(errors.New("log.format: console or json, and not " + strconv.Quote(c.Log.Format)))
	}
	if c.Dashboard.Interval.Duration <= 0 {
		check(errors.New("dashboard.interval: the table refreshes after a span of time, and not " + strconv.Quote(c.Dashboard.Interval.String())))
	}
	return errors.Join(errs...)
}

// ListenAddress reports an address a listener cannot be opened on: the form of every address
// of a listener of the tarpit — a host and a port, and nothing before them.
func ListenAddress(key, address string) error {
	if _, _, err := net.SplitHostPort(address); err != nil {
		return fmt.Errorf("%s: an address as host:port, and not %s: %w", key, strconv.Quote(address), err)
	}
	return nil
}

// domainName says whether a text is a name of a host as RFC 1035, section 2.3.3, writes
// its preferred form: labels of lowercase letters, digits and the hyphen, the hyphen never
// at an edge of a label, a dot between the labels and nowhere else.
func domainName(name string) bool {
	if name == "" || len(name) > maxDomainName {
		return false
	}
	for _, label := range strings.Split(name, ".") {
		if label == "" || len(label) > maxDomainLabel || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, c := range label {
			lower, digit := c >= 'a' && c <= 'z', c >= '0' && c <= '9'
			if !lower && !digit && c != '-' {
				return false
			}
		}
	}
	return true
}

// Sets are the patterns of a configuration once compiled: the addresses whose forwarded
// headers are trusted, and those the tarpit leaves alone.
type Sets struct {
	Trusted  []netip.Prefix
	Excluded []netip.Prefix
	Agents   []*regexp.Regexp
	Paths    []string
}

// Sets compiles the patterns of the configuration, or names the first that does not hold.
func (c *Config) Sets() (Sets, error) {
	var sets Sets
	var errs []error
	for _, group := range []struct {
		key    string
		names  []string
		target *[]netip.Prefix
	}{
		{"trusted_proxies", c.TrustedProxies, &sets.Trusted},
		{"exclude.cidrs", c.Exclude.CIDRs, &sets.Excluded},
	} {
		for _, name := range group.names {
			prefix, err := prefixOf(name)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", group.key, err))
				continue
			}
			*group.target = append(*group.target, prefix)
		}
	}
	for _, pattern := range c.Exclude.UserAgents {
		agent, err := regexp.Compile(pattern)
		if err != nil {
			errs = append(errs, fmt.Errorf("exclude.user_agents: %w", err))
			continue
		}
		sets.Agents = append(sets.Agents, agent)
	}
	for _, path := range c.Exclude.Paths {
		if !strings.HasPrefix(path, "/") {
			errs = append(errs, fmt.Errorf("exclude.paths: a path starts with a slash, and not %s", strconv.Quote(path)))
		}
	}
	sets.Paths = slices.Clone(c.Exclude.Paths)

	return sets, errors.Join(errs...)
}

// prefixOf reads a network in the notation of CIDR, or a lone address as the network of
// itself.
func prefixOf(name string) (netip.Prefix, error) {
	if prefix, err := netip.ParsePrefix(name); err == nil {
		return prefix.Masked(), nil
	}
	address, err := netip.ParseAddr(name)
	if err != nil {
		return netip.Prefix{}, fmt.Errorf("a network in the notation of CIDR or a lone address, and not %s: %w", strconv.Quote(name), err)
	}
	return netip.PrefixFrom(address, address.BitLen()), nil
}
