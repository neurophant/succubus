// SPDX-License-Identifier: MIT

package config

import (
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// example is the configuration file the repository ships.
const example = "../../configs/config.example.yaml"

// writeConfig puts a configuration in a file of its own and returns the path.
func writeConfig(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	return path
}

func TestConfig(t *testing.T) {
	t.Run("the defaults start a run", func(t *testing.T) {
		cfg := Default()
		require.NoError(t, cfg.Validate())
		sets, err := cfg.Sets()
		require.NoError(t, err)
		assert.Equal(t, []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32"), netip.MustParsePrefix("::1/128")}, sets.Trusted)
		assert.Len(t, sets.Agents, 2)
		assert.Equal(t, []string{"/favicon.ico", "/robots.txt", "/.well-known/"}, sets.Paths)
	})

	t.Run("the example the repository ships is the defaults", func(t *testing.T) {
		cfg, err := Load(example)
		require.NoError(t, err)
		require.NoError(t, cfg.Validate())
		assert.Equal(t, Default(), *cfg)
	})

	t.Run("no file and a missing file leave the defaults", func(t *testing.T) {
		for _, path := range []string{"", filepath.Join(t.TempDir(), "none.yaml")} {
			cfg, err := Load(path)
			require.NoError(t, err)
			assert.Equal(t, Default(), *cfg)
		}
	})

	t.Run("a file goes over the defaults", func(t *testing.T) {
		path := writeConfig(t, `listen: ":9090"
seed: 42
session: { ttl: 45m }
exclude:
  cidrs: ["10.0.0.0/8", "192.0.2.7"]
`)
		cfg, err := Load(path)
		require.NoError(t, err)
		require.NoError(t, cfg.Validate())

		def := Default()
		assert.Equal(t, ":9090", cfg.Listen)
		assert.Equal(t, uint64(42), cfg.Seed)
		assert.Equal(t, 45*time.Minute, cfg.Session.TTL.Duration)
		assert.Equal(t, def.Session.Key, cfg.Session.Key, "what the file leaves stands")
		assert.Equal(t, def.Exclude.UserAgents, cfg.Exclude.UserAgents)

		// A lone address is the network of itself.
		sets, err := cfg.Sets()
		require.NoError(t, err)
		assert.Equal(t, []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8"), netip.MustParsePrefix("192.0.2.7/32")}, sets.Excluded)
		assert.Regexp(t, sets.Agents[0], "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)")
	})

	t.Run("a page of forty-four set as a block of text is kept whole", func(t *testing.T) {
		cfg, err := Load(writeConfig(t, `not_found_page: |
  <!DOCTYPE html>
  <html>
    <body><h1>Page not found</h1></body>
  </html>
`))
		require.NoError(t, err)
		require.NoError(t, cfg.Validate())
		assert.Equal(t, "<!DOCTYPE html>\n<html>\n  <body><h1>Page not found</h1></body>\n</html>\n", cfg.NotFoundPage)
		assert.Equal(t, Default().ServeRobots, cfg.ServeRobots, "what the file leaves stands")
	})

	t.Run("domains set are the ones of the configuration", func(t *testing.T) {
		cfg, err := Load(writeConfig(t, `domains: ["corp.example.com", "internal.example.net"]
`))
		require.NoError(t, err)
		require.NoError(t, cfg.Validate())
		assert.Equal(t, []string{"corp.example.com", "internal.example.net"}, cfg.Domains)
		assert.Equal(t, Default().NotFoundPage, cfg.NotFoundPage, "what the file leaves stands")
	})

	t.Run("robots set as a block of text is kept whole", func(t *testing.T) {
		cfg, err := Load(writeConfig(t, `robots: |
  User-agent: *
  Disallow: /admin/
`))
		require.NoError(t, err)
		require.NoError(t, cfg.Validate())
		assert.Equal(t, "User-agent: *\nDisallow: /admin/\n", cfg.Robots)
		assert.True(t, cfg.ServeRobots, "what the file leaves stands")
	})

	t.Run("a key the configuration does not hold fails the load", func(t *testing.T) {
		_, err := Load(writeConfig(t, "lstener: \":8080\"\n"))
		require.ErrorContains(t, err, "field lstener not found in type config.Config")
	})

	t.Run("a span of time the time package cannot read fails the load", func(t *testing.T) {
		_, err := Load(writeConfig(t, "session: { ttl: half an hour }\n"))
		require.ErrorContains(t, err, "a span of time as the time package reads it")
	})
}

func TestConfig_Invalid(t *testing.T) {
	for _, tc := range []struct {
		name  string
		spoil func(*Config)
		key   string // what the error names
	}{
		{"an address without a port", func(c *Config) { c.Listen = "8080" }, "listen:"},
		{"a management address without a host and a port", func(c *Config) { c.Management.Listen = "localhost" }, "management.listen:"},
		{"a way to tell sessions apart that is not", func(c *Config) { c.Session.Key = "ua" }, "session.key:"},
		{"a session that lives no time", func(c *Config) { c.Session.TTL = Duration{} }, "session.ttl:"},
		{"no stream answering", func(c *Config) { c.Limits.MaxConcurrentStreams = 0 }, "limits.max_concurrent_streams:"},
		{"a budget that holds no body", func(c *Config) { c.Limits.BloatBudgetMB, c.Limits.MaxBloatKB = 1, 1025 }, "limits.bloat_budget_mb:"},
		{"an answer held no time", func(c *Config) { c.Limits.MaxHold = Duration{} }, "limits.max_hold:"},
		{"no body of a request read", func(c *Config) { c.Limits.MaxBodyReadKB = 0 }, "limits.max_body_read_kb:"},
		{"a negative scale of delays", func(c *Config) { c.DelayScale = -1 }, "delay_scale:"},
		{"a scenario as the fallback", func(c *Config) { c.Fallback = "api-sqli-maze" }, "fallback:"},
		{"a network out of the notation of CIDR", func(c *Config) { c.TrustedProxies = []string{"10.0.0.0/33"} }, "trusted_proxies:"},
		{"a domain with a scheme", func(c *Config) { c.Domains = []string{"https://corp.example.com"} }, "domains:"},
		{"a domain with a slash", func(c *Config) { c.Domains = []string{"corp/example.com"} }, "domains:"},
		{"a domain with a leading dot", func(c *Config) { c.Domains = []string{".corp.example.com"} }, "domains:"},
		{"a domain with an empty label", func(c *Config) { c.Domains = []string{"corp..example.com"} }, "domains:"},
		{"a domain with a hyphen opening a label", func(c *Config) { c.Domains = []string{"-corp.example.com"} }, "domains:"},
		{"a domain with a hyphen closing a label", func(c *Config) { c.Domains = []string{"corp-.example.com"} }, "domains:"},
		{"a domain in capitals", func(c *Config) { c.Domains = []string{"Corp.Example.com"} }, "domains:"},
		{"a domain with a label over its bounds", func(c *Config) { c.Domains = []string{strings.Repeat("a", maxDomainLabel+1) + ".example.com"} }, "domains:"},
		{"a domain over its bounds", func(c *Config) { c.Domains = []string{strings.Repeat("a.", maxDomainName/2) + "example.com"} }, "domains:"},
		{"a pattern of a user agent that does not compile", func(c *Config) { c.Exclude.UserAgents = []string{"("} }, "exclude.user_agents:"},
		{"a path without a leading slash", func(c *Config) { c.Exclude.Paths = []string{"robots.txt"} }, "exclude.paths:"},
		{"a level of the log that is not", func(c *Config) { c.Log.Level = "verbose" }, "log.level:"},
		{"a format of the log that is not", func(c *Config) { c.Log.Format = "xml" }, "log.format:"},
		{"a table that never refreshes", func(c *Config) { c.Dashboard.Interval = Duration{} }, "dashboard.interval:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Default()
			tc.spoil(&cfg)
			err := cfg.Validate()
			require.ErrorContains(t, err, tc.key)
		})
	}

	// Every problem is named at once.
	cfg := Default()
	cfg.Listen, cfg.Session.Key, cfg.Log.Level = "8080", "ua", "verbose"
	err := cfg.Validate()
	require.ErrorContains(t, err, "listen:")
	require.ErrorContains(t, err, "session.key:")
	require.ErrorContains(t, err, "log.level:")
}
