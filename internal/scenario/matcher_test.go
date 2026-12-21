// SPDX-License-Identifier: MIT

package scenario

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func TestMatcher(t *testing.T) {
	request := &Request{
		Method:   "post",
		Path:     "/.git/config",
		RawQuery: "id=1%20UNION%20SELECT",
		Header:   http.Header{"X-Debug-Token": {"secret"}},
		Body:     []byte("log=admin"),
	}
	cases := []struct {
		name    string
		matcher string
		match   bool
	}{
		{"exact path", "path: /.git/config", true},
		{"exact path, other", "path: /.git/configx", false},
		{"prefix", "path_prefix: /.git/", true},
		{"prefix, case matters", "path_prefix: /.GIT/", false},
		{"regular expression on the path", "path_regex: '^/\\.git/'", true},
		{"regular expression, case insensitive", "path_regex: '(?i)^/\\.GIT/'", true},
		{"method, case insensitive", "method: POST", true},
		{"method, other", "method: GET", false},
		{"regular expression on the raw query", "query_regex: 'UNION'", true},
		{"header present and not empty", "header: X-Debug-Token", true},
		{"header absent", "header: X-Other", false},
		{"header value against an expression", "{header: X-Debug-Token, header_regex: '^s'}", true},
		{"header value against an expression, no match", "{header: X-Debug-Token, header_regex: '^z'}", false},
		{"body against an expression, no match", "body_regex: 'admin='", false},
		{"body against an expression, match", "body_regex: 'log='", true},
		{"all fields together, all hold", "{method: post, path: /.git/config, query_regex: UNION, header: X-Debug-Token, body_regex: log}", true},
		{"all fields together, one fails", "{method: post, path: /.git/config, query_regex: nothing, header: X-Debug-Token}", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var m Matcher
			require.NoError(t, yaml.Unmarshal([]byte(tc.matcher), &m))
			require.NoError(t, m.compile())
			assert.Equal(t, tc.match, m.Match(request))
		})
	}
}

func TestGuard_StringForm(t *testing.T) {
	request := &Request{Path: "/api/users", RawQuery: "filter=1", Body: []byte(`{"q":"decode('6162','hex')"}`)}
	assert.Equal(t, "/api/users?filter=1\n/api/users?filter=1\n{\"q\":\"decode('6162','hex')\"}", request.Surface())

	for _, tc := range []struct {
		name    string
		pattern string
		match   bool
	}{
		{"in the body", `(?i)decode\(`, true},
		{"at the start of the surface", `^/api/users\?filter=1`, true},
		{"another path", `^/other`, false},
		{"what the request does not carry", `UNION`, false},
	} {
		var g Guard
		require.NoError(t, yaml.Unmarshal([]byte("'"+tc.pattern+"'"), &g))
		require.NoError(t, g.compile())
		assert.Equal(t, tc.match, g.Match(request), tc.pattern)
	}

	// A client encodes what it sends: the characters a when looks for show in the decoded line.
	encoded := &Request{Path: "/api/users", RawQuery: "filter=decode%28%2761646d696e%27%2C%27hex%27%29&x=1%27%20UNION"}
	assert.Equal(t, "/api/users?filter=decode%28%2761646d696e%27%2C%27hex%27%29&x=1%27%20UNION\n"+
		"/api/users?filter=decode('61646d696e','hex')&x=1' UNION\n", encoded.Surface())
}

func FuzzMatcher(f *testing.F) {
	f.Add("GET", "/a", "x=1", "X-A", "v", "body", "^/a$")
	f.Add("post", "/.git/config", "", "", "", "", "(?i)git")
	f.Add("", "", "", "", "", "", "")
	f.Add("PUT", "/%2e%2e/x", "a=%00", "X", "\n", "\x00", "[")
	f.Fuzz(func(_ *testing.T, method, path, rawQuery, header, value, body, pattern string) {
		m := &Matcher{Method: method, Path: path, PathPrefix: path, PathRegex: pattern, Header: header}
		if err := m.compile(); err != nil {
			return
		}
		request := &Request{
			Method: method, Path: path, RawQuery: rawQuery,
			Header: http.Header{header: {value}}, Body: []byte(body),
		}
		m.Match(request)
		g := &Guard{Surface: body}
		if err := g.compile(); err == nil {
			g.Match(request)
		}
	})
}
