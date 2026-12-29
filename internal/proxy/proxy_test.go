// SPDX-License-Identifier: MIT

package proxy

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	"github.com/neurophant/succubus/internal/scenario"
)

// upstream is where a proxy of the tests sends what it takes.
var upstream = Upstream{Address: "127.0.0.1:8080"}

// set is a set with every kind of a path: an exact path with a method, a prefix, an exact
// path of another labyrinth and a route by a regular expression.
var set = []scenario.Path{
	{Labyrinth: "wp-sqli-trap", Kind: scenario.Exact, Method: "POST", Value: "/wp-login.php"},
	{Labyrinth: "wp-sqli-trap", Kind: scenario.Prefix, Value: "/wp-admin/"},
	{Labyrinth: "git-config-leak", Kind: scenario.Exact, Value: "/.git/config"},
	{Labyrinth: "env-leak", Kind: scenario.Regex, Value: `(^|/)\.env$`},
}

// written is what a proxy makes of a set.
func written(t *testing.T, format Format, paths []scenario.Path) string {
	t.Helper()
	var out bytes.Buffer
	require.NoError(t, Write(&out, format, paths, upstream))
	return out.String()
}

func TestParse(t *testing.T) {
	for _, name := range Names() {
		format, err := Parse(name)
		require.NoError(t, err)
		assert.Equal(t, Format(name), format)
	}
	_, err := Parse("haproxy")
	require.ErrorContains(t, err, "no proxy goes by \"haproxy\": nginx, caddy, traefik, apache, ingress")
	err = Write(&bytes.Buffer{}, Format("haproxy"), set, upstream)
	require.ErrorContains(t, err, "no proxy goes by")
}

func TestUpstreamOf(t *testing.T) {
	for listen, address := range map[string]string{
		":8080":          "127.0.0.1:8080",
		"0.0.0.0:8080":   "127.0.0.1:8080",
		"127.0.0.1:8080": "127.0.0.1:8080",
		"10.0.0.5:9443":  "10.0.0.5:9443",
		"[::]:8080":      "127.0.0.1:8080",
		"[::1]:8080":     "[::1]:8080",
		"localhost:8080": "localhost:8080",
	} {
		up, err := UpstreamOf(listen)
		require.NoError(t, err, listen)
		assert.Equal(t, Upstream{Address: address}, up, listen)
	}
	for _, listen := range []string{"127.0.0.1", "127.0.0.1:http", "8080", ""} {
		_, err := UpstreamOf(listen)
		require.Error(t, err, listen)
	}
}

func TestWrite_Nginx(t *testing.T) {
	assert.Equal(t, `# wp-sqli-trap, POST
location = /wp-login.php {
    proxy_pass http://127.0.0.1:8080;
}
# wp-sqli-trap
location ^~ /wp-admin/ {
    proxy_pass http://127.0.0.1:8080;
}
# git-config-leak
location = /.git/config {
    proxy_pass http://127.0.0.1:8080;
}
# env-leak: a regular expression the proxy takes not
# (^|/)\.env$
`, written(t, Nginx, set))
}

func TestWrite_Caddy(t *testing.T) {
	assert.Equal(t, `# env-leak: a regular expression the proxy takes not
# (^|/)\.env$
@succubus {
	# wp-sqli-trap, POST
	path /wp-login.php
	# wp-sqli-trap
	path /wp-admin/*
	# git-config-leak
	path /.git/config
}
handle @succubus {
	reverse_proxy 127.0.0.1:8080
}
`, written(t, Caddy, set))
}

func TestWrite_Traefik(t *testing.T) {
	out := written(t, Traefik, set)
	want := strings.Join([]string{
		"http:",
		"  routers:",
		"    succubus:",
		"      # Path(`/wp-login.php`): wp-sqli-trap, POST",
		"      # PathPrefix(`/wp-admin/`): wp-sqli-trap",
		"      # Path(`/.git/config`): git-config-leak",
		"      # env-leak: a regular expression the proxy takes not",
		"      # (^|/)\\.env$",
		"      rule: \"Path(`/wp-login.php`) || Path(`/.git/config`) || PathPrefix(`/wp-admin/`)\"",
		"      service: succubus",
		"  services:",
		"    succubus:",
		"      loadBalancer:",
		"        servers:",
		"          - url: \"http://127.0.0.1:8080\"",
	}, "\n") + "\n"
	assert.Equal(t, want, out)

	// The configuration parses as YAML and says what it looks like: a router whose rule takes
	// every path of the set, a service that sends to the upstream.
	var dynamic struct {
		HTTP struct {
			Routers  map[string]struct{ Rule, Service string }
			Services map[string]struct {
				LoadBalancer struct {
					Servers []struct{ URL string } `yaml:"servers"`
				} `yaml:"loadBalancer"`
			}
		} `yaml:"http"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(out), &dynamic))
	router := dynamic.HTTP.Routers[Service]
	assert.Equal(t, "Path(`/wp-login.php`) || Path(`/.git/config`) || PathPrefix(`/wp-admin/`)", router.Rule)
	assert.Equal(t, Service, router.Service)
	servers := dynamic.HTTP.Services[Service].LoadBalancer.Servers
	require.Len(t, servers, 1)
	assert.Equal(t, "http://127.0.0.1:8080", servers[0].URL)
}

func TestWrite_Apache(t *testing.T) {
	// The exact paths come first, then the prefixes from the longest: a prefix under another
	// prefix would be hidden behind it otherwise. The worker of the exact path gets the
	// switching of the protocol from a ProxySet after every rule.
	paths := []scenario.Path{set[0], set[1], {Labyrinth: "api", Kind: scenario.Prefix, Value: "/api/"}, {Labyrinth: "orders", Kind: scenario.Prefix, Value: "/api/orders/"}}
	assert.Equal(t, `# wp-sqli-trap, POST
ProxyPassMatch "^/wp-login\.php$" "http://127.0.0.1:8080"
# orders
ProxyPass "/api/orders/" "http://127.0.0.1:8080/api/orders/" upgrade=websocket
# wp-sqli-trap
ProxyPass "/wp-admin/" "http://127.0.0.1:8080/wp-admin/" upgrade=websocket
# api
ProxyPass "/api/" "http://127.0.0.1:8080/api/" upgrade=websocket
# The switching of the protocol for the stream over WebSocket, set once on the worker the exact
# paths and the expressions share: httpd ignores it on a rule after the first that names the worker.
ProxySet "http://127.0.0.1:8080" upgrade=websocket
`, written(t, Apache, paths))
}

// TestWrite_Ingress reads a set that routes by no expression over the path: the exact paths
// as pathType Exact, the prefix as pathType Prefix, each with the Service of the tarpit on the
// port the manifests give it — not the listener of the pod — and a regular expression over the
// whole request as a comment. The lines stand at the depth of the paths under http of a rule.
// The list parses as YAML, and says what it looks like.
func TestWrite_Ingress(t *testing.T) {
	out := written(t, Ingress, set)
	assert.Equal(t, `        paths:
          # wp-sqli-trap, POST
          - path: /wp-login.php
            pathType: Exact
            backend:
              service:
                name: succubus
                port:
                  number: 80
          # wp-sqli-trap
          - path: /wp-admin/
            pathType: Prefix
            backend:
              service:
                name: succubus
                port:
                  number: 80
          # git-config-leak
          - path: /.git/config
            pathType: Exact
            backend:
              service:
                name: succubus
                port:
                  number: 80
          # env-leak: a regular expression the proxy takes not
          # (^|/)\.env$
`, out)

	// The list parses as YAML, and every path names the Service of the tarpit on its port by
	// the type it takes.
	var paths struct {
		Paths []struct {
			Path     string `yaml:"path"`
			PathType string `yaml:"pathType"`
			Backend  struct {
				Service struct {
					Name string `yaml:"name"`
					Port struct {
						Number int `yaml:"number"`
					} `yaml:"port"`
				} `yaml:"service"`
			} `yaml:"backend"`
		} `yaml:"paths"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(out), &paths))
	require.Len(t, paths.Paths, 3)
	for i, want := range []struct{ path, pathType string }{{"/wp-login.php", "Exact"}, {"/wp-admin/", "Prefix"}, {"/.git/config", "Exact"}} {
		got := paths.Paths[i]
		assert.Equal(t, want.path, got.Path)
		assert.Equal(t, want.pathType, got.PathType)
		assert.Equal(t, Service, got.Backend.Service.Name)
		assert.Equal(t, ServicePort, got.Backend.Service.Port.Number)
	}
}

// TestWrite_AnyPath reads a route that takes any path: every request goes to the tarpit, and
// each proxy writes it the way it takes the whole site.
func TestWrite_AnyPath(t *testing.T) {
	paths := []scenario.Path{{Labyrinth: "probe", Kind: scenario.Any, Method: "GET"}, set[1]}
	for _, tc := range []struct {
		format Format
		want   string
	}{
		{Nginx, "# probe, GET: every path\nlocation / {\n    proxy_pass http://127.0.0.1:8080;\n}\n"},
		{Caddy, "handle {\n\treverse_proxy 127.0.0.1:8080\n}\n"},
		{Traefik, "http:\n  routers:\n    succubus:\n      # PathPrefix(`/`): probe, GET, every path\n      rule: \"PathPrefix(`/`)\"\n      service: succubus\n  services:\n    succubus:\n      loadBalancer:\n        servers:\n          - url: \"http://127.0.0.1:8080\"\n"},
		{Apache, "# probe, GET: every path\nProxyPass \"/\" \"http://127.0.0.1:8080/\" upgrade=websocket\n"},
		{Ingress, "        paths:\n          # probe, GET: every path\n          - path: /\n            pathType: Prefix\n            backend:\n              service:\n                name: succubus\n                port:\n                  number: 80\n"},
	} {
		t.Run(string(tc.format), func(t *testing.T) {
			out := written(t, tc.format, paths)
			assert.True(t, strings.HasPrefix(out, tc.want), "the whole site goes to the tarpit:\n%s", out)
			// A path the whole site covers is not written beside it.
			assert.NotContains(t, out, "/wp-admin/")
		})
	}
}

// TestWrite_OnlyRegular reads a set whose routes all stand by a regular expression: no proxy
// takes a path, the comments stand alone, and nothing half-written comes with them.
func TestWrite_OnlyRegular(t *testing.T) {
	paths := []scenario.Path{set[3]}
	for format, want := range map[Format]string{
		Nginx:   "# env-leak: a regular expression the proxy takes not\n# (^|/)\\.env$\n",
		Caddy:   "# env-leak: a regular expression the proxy takes not\n# (^|/)\\.env$\n",
		Traefik: "# env-leak: a regular expression the proxy takes not\n# (^|/)\\.env$\n",
		Apache:  "# env-leak: a regular expression the proxy takes not\n# (^|/)\\.env$\n",
		Ingress: "# env-leak: a regular expression the proxy takes not\n# (^|/)\\.env$\n",
	} {
		assert.Equal(t, want, written(t, format, paths), string(format))
	}
	assert.Empty(t, written(t, Nginx, nil), "no route, nothing to write")
	assert.Empty(t, written(t, Traefik, nil))
}

// TestWrite_NotLiteral reads that a path a proxy cannot write as it stands is refused for
// every proxy alike, and named by its route.
func TestWrite_NotLiteral(t *testing.T) {
	for value, want := range map[string]string{
		"/wp-login.php?x=1": "it holds '?'",
		"/a b":              "it holds ' '",
		"admin":             "does not begin with a slash",
		"/files/{name}":     "it holds '{'",
		"/a$host":           "it holds '$'",
		"/caf%C3%A9":        "it holds '%'",
		"/a`b":              "it holds '`'",
	} {
		paths := []scenario.Path{{Labyrinth: "one", Kind: scenario.Exact, Value: value}}
		for _, name := range Names() {
			err := Write(&bytes.Buffer{}, Format(name), paths, upstream)
			require.ErrorContains(t, err, "the exact path \""+value+"\" of one", name)
			assert.ErrorContains(t, err, want, name)
		}
	}
	// A prefix takes the same letters; a route by a regular expression takes any.
	require.NoError(t, Write(&bytes.Buffer{}, Nginx, []scenario.Path{{Labyrinth: "one", Kind: scenario.Prefix, Value: "/api-v1/"}}, upstream))
	require.NoError(t, Write(&bytes.Buffer{}, Nginx, []scenario.Path{{Labyrinth: "one", Kind: scenario.Regex, Value: "/a b"}}, upstream))
}

// TestWrite_SharedPath reads the routes that share a path: one line for the path, naming every
// labyrinth that routes it, and no method where a route of the path asks for none.
func TestWrite_SharedPath(t *testing.T) {
	paths := []scenario.Path{
		{Labyrinth: "wp-sqli-trap", Kind: scenario.Exact, Method: "POST", Value: "/wp-login.php"},
		{Labyrinth: "wp-sqli-trap", Kind: scenario.Exact, Value: "/wp-login.php"},
		{Labyrinth: "xss-search", Kind: scenario.Exact, Method: "GET", Value: "/search"},
		{Labyrinth: "search-legacy", Kind: scenario.Exact, Method: "HEAD", Value: "/search"},
		{Labyrinth: "xss-search", Kind: scenario.Regex, Value: "^/admin$"},
		{Labyrinth: "xss-search", Kind: scenario.Regex, Value: "^/admin$"},
	}
	assert.Equal(t, `# wp-sqli-trap
location = /wp-login.php {
    proxy_pass http://127.0.0.1:8080;
}
# xss-search, search-legacy, GET, HEAD
location = /search {
    proxy_pass http://127.0.0.1:8080;
}
# xss-search: a regular expression the proxy takes not
# ^/admin$
`, written(t, Nginx, paths))
	assert.Equal(t, "@succubus {\n\t# wp-sqli-trap\n\tpath /wp-login.php\n\t# xss-search, search-legacy, GET, HEAD\n\tpath /search\n}\nhandle @succubus {\n\treverse_proxy 127.0.0.1:8080\n}\n",
		written(t, Caddy, paths[:4]))
}

// TestWrite_CommentLines reads that a comment holds one line whatever a labyrinth, a method or
// an expression holds.
func TestWrite_CommentLines(t *testing.T) {
	paths := []scenario.Path{
		{Labyrinth: "two\nlines", Kind: scenario.Exact, Method: "GET\r\nX: y", Value: "/a"},
		{Labyrinth: "re", Kind: scenario.Regex, Value: "first\r\nsecond"},
	}
	out := written(t, Nginx, paths)
	assert.Equal(t, `# two lines, GET X: y
location = /a {
    proxy_pass http://127.0.0.1:8080;
}
# re: a regular expression the proxy takes not
# first
# second
`, out)
}
