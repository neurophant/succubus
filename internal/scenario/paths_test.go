// SPDX-License-Identifier: MIT

package scenario

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPaths reads the routes of the eight samples of the release: every one of their
// forty-four routes comes back as a path of a proxy — with its kind, its method and its value
// as the file states it — in the order of the set, the order of the directory.
func TestPaths(t *testing.T) {
	const dir = "../../scenarios"
	res, err := Load(dir, Limits{MaxBloatKB: 64, MaxHoldMS: 5000, MaxBaitBytes: BaitMaxBytes, AllowRaw: true})
	require.NoError(t, err)
	require.Len(t, res.Scenarios, 8, "the eight samples load, the one that reflects raw among them")

	assert.Equal(t, []Path{
		{Labyrinth: "api-sqli-maze", Kind: Regex, Value: "(?i)(0x[0-9a-f]{4,}|decode\\(|::hex|\\\\x[0-9a-f]{2}|unhex\\(|char\\()"},
		{Labyrinth: "api-sqli-maze", Kind: PathRegex, Value: "^/api/v1/users$"},
		{Labyrinth: "api-sqli-maze", Kind: Prefix, Value: "/api/v2/internal/debug/config"},
		{Labyrinth: "api-sqli-maze", Kind: Prefix, Value: "/api/v2/internal/debug/s3/download"},
		{Labyrinth: "api-sqli-maze", Kind: Prefix, Value: "/api/v2/internal/debug/s3"},
		{Labyrinth: "api-sqli-maze", Kind: Prefix, Value: "/api/v1/debug/logs"},
		{Labyrinth: "api-sqli-maze", Kind: Prefix, Value: "/api/v2/internal/debug"},
		{Labyrinth: "env-leak", Kind: PathRegex, Value: "(^|/)\\.env\\.(prod|production|live)$"},
		{Labyrinth: "env-leak", Kind: PathRegex, Value: "(^|/)\\.env$"},
		{Labyrinth: "env-leak", Kind: PathRegex, Value: "(^|/)\\.env\\.[A-Za-z0-9_]+$"},
		{Labyrinth: "env-leak", Kind: PathRegex, Value: "(^|/)[A-Za-z0-9_-]+\\.env$"},
		{Labyrinth: "idor-api", Kind: Exact, Value: "/api/orders"},
		{Labyrinth: "idor-api", Kind: PathRegex, Value: "^/api/orders/[0-9]+$"},
		{Labyrinth: "idor-api", Kind: Exact, Value: "/api/users"},
		{Labyrinth: "idor-api", Kind: Exact, Value: "/api/debug/journal.sql"},
		{Labyrinth: "path-traversal", Kind: Exact, Value: "/files/download"},
		{Labyrinth: "path-traversal", Kind: Exact, Value: "/files/log"},
		{Labyrinth: "path-traversal", Kind: Exact, Value: "/files/download"},
		{Labyrinth: "spring-actuator", Kind: PathRegex, Value: "^/(actuator|manage)/?$"},
		{Labyrinth: "spring-actuator", Kind: PathRegex, Value: "^/(actuator|manage)/env$"},
		{Labyrinth: "spring-actuator", Kind: PathRegex, Value: "^/(actuator|manage)/mappings$"},
		{Labyrinth: "spring-actuator", Kind: PathRegex, Value: "^/(actuator|manage)/health$"},
		{Labyrinth: "spring-actuator", Kind: PathRegex, Value: "^/(actuator|manage)/info$"},
		{Labyrinth: "spring-actuator", Kind: Prefix, Value: "/actuator/"},
		{Labyrinth: "spring-actuator", Kind: Prefix, Value: "/manage/"},
		{Labyrinth: "wp-sqli-trap", Kind: Exact, Method: "POST", Value: "/wp-login.php"},
		{Labyrinth: "wp-sqli-trap", Kind: Prefix, Value: "/wp-admin/"},
		{Labyrinth: "wp-sqli-trap", Kind: Exact, Value: "/wp-login.php"},
		{Labyrinth: "wp-sqli-trap", Kind: Exact, Value: "/xmlrpc.php"},
		{Labyrinth: "wp-sqli-trap", Kind: Exact, Value: "/wp-json/"},
		{Labyrinth: "wp-sqli-trap", Kind: PathRegex, Value: "^/wp-json/wp/v2/users$"},
		{Labyrinth: "wp-sqli-trap", Kind: PathRegex, Value: "^/wp-json/wp/v2/users$"},
		{Labyrinth: "wp-sqli-trap", Kind: PathRegex, Value: "^/wp-config\\.php\\.(bak|old|orig|save|txt)$"},
		{Labyrinth: "wp-sqli-trap", Kind: Prefix, Value: "/wp-content/uploads/backups/"},
		{Labyrinth: "wp-sqli-trap", Kind: Exact, Value: "/wp-content/css/signin.css"},
		{Labyrinth: "wp-sqli-trap", Kind: Exact, Value: "/wp-content/img/logo.svg"},
		{Labyrinth: "ws-chat", Kind: Exact, Value: "/notifications"},
		{Labyrinth: "ws-chat", Kind: Exact, Value: "/realtime"},
		{Labyrinth: "ws-chat", Kind: Exact, Value: "/ws/notifications"},
		{Labyrinth: "ws-chat", Kind: Exact, Value: "/assets/portal.css"},
		{Labyrinth: "ws-chat", Kind: Exact, Value: "/assets/notifications.js"},
		{Labyrinth: "xss-search", Kind: Exact, Value: "/search"},
		{Labyrinth: "xss-search", Kind: Exact, Value: "/admin/comments"},
		{Labyrinth: "xss-search", Kind: Exact, Value: "/static/helpdesk.css"},
	}, Paths(res.Scenarios, false))
}

// TestPaths_Matchers reads a when of every shape: a matcher that names no path takes any path,
// one that names the exact path and the prefix alike gives the exact one, and the method of a
// matcher goes with its path whatever the matcher asks beside it.
func TestPaths_Matchers(t *testing.T) {
	const labyrinth = `id: probe
name: "The probe"
routes:
  - when: { method: POST }
    goto: one
  - when: '(?i)union'
    goto: one
  - when: { path: /a, path_prefix: /a, path_regex: '.', method: GET }
    goto: one
  - when: { path_prefix: /b, query_regex: 'x' }
    goto: one
states:
  one:
    body: ok
`
	res, err := Check([]Source{{Name: "probe.yaml", Data: []byte(labyrinth)}}, Limits{})
	require.NoError(t, err)
	assert.Equal(t, []Path{
		{Labyrinth: "probe", Kind: Any, Method: "POST"},
		{Labyrinth: "probe", Kind: Regex, Value: `(?i)union`},
		{Labyrinth: "probe", Kind: Exact, Method: "GET", Value: "/a"},
		{Labyrinth: "probe", Kind: Prefix, Value: "/b"},
	}, Paths(res.Scenarios, false))
	assert.Empty(t, Paths(nil, false))
}

// TestPaths_Double reads that the routes of a double stay out of the paths unless they are
// asked for: a double stands on an address of its own, and its paths are the site's.
func TestPaths_Double(t *testing.T) {
	const labyrinth = `id: probe
name: "The probe"
routes:
  - when: { path: /a }
    goto: one
states:
  one:
    body: ok
`
	const double = `id: twice
name: "The double"
tripwire: true
routes:
  - when: { path: /products }
    goto: one
states:
  one:
    body: a page of the site
`
	res, err := Check([]Source{{Name: "probe.yaml", Data: []byte(labyrinth)}, {Name: "twice.yaml", Data: []byte(double)}}, Limits{})
	require.NoError(t, err)
	assert.Equal(t, []Path{{Labyrinth: "probe", Kind: Exact, Value: "/a"}}, Paths(res.Scenarios, false),
		"the routes of the double are the paths of the site: they stay out")
	assert.Equal(t, []Path{
		{Labyrinth: "probe", Kind: Exact, Value: "/a"},
		{Labyrinth: "twice", Kind: Exact, Value: "/products"},
	}, Paths(res.Scenarios, true), "asked for, they stand in the order of the set")
}
