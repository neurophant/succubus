// SPDX-License-Identifier: MIT

package proxy

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	"github.com/neurophant/succubus/internal/scenario"
)

// byPath is a set whose routes stand by regular expressions over the path beside exact paths and
// prefixes: two expressions of one labyrinth, one of another with a method, one that cannot be
// written without its double quotes and its backslashes, and one over the whole request.
var byPath = []scenario.Path{
	{Labyrinth: "env-leak", Kind: scenario.PathRegex, Value: `(^|/)\.env$`},
	{Labyrinth: "env-leak", Kind: scenario.PathRegex, Value: `(^|/)\.env\.[A-Za-z0-9_]+$`},
	{Labyrinth: "idor-api", Kind: scenario.PathRegex, Method: "GET", Value: `^/api/orders/[0-9]+$`},
	{Labyrinth: "git-config-leak", Kind: scenario.Exact, Value: "/.git/config"},
	{Labyrinth: "spring-actuator", Kind: scenario.Prefix, Value: "/actuator/"},
	{Labyrinth: "wp-sqli-trap", Kind: scenario.PathRegex, Value: `^/[0-9]{2}/"q"\.bak$`},
	{Labyrinth: "api-sqli-maze", Kind: scenario.Regex, Value: `(?i)union\s+select`},
}

// TestWrite_PathRegex_Nginx reads a location by a regular expression over the path: the
// modifier "~", the expression in double quotes with its backslashes and its quotes escaped, and
// the proxy_pass of every other location. A regular expression over the whole request stays a
// comment.
func TestWrite_PathRegex_Nginx(t *testing.T) {
	assert.Equal(t, `# env-leak: a regular expression over the path
location ~ "(^|/)\\.env$" {
    proxy_pass http://127.0.0.1:8080;
}
# env-leak: a regular expression over the path
location ~ "(^|/)\\.env\\.[A-Za-z0-9_]+$" {
    proxy_pass http://127.0.0.1:8080;
}
# idor-api, GET: a regular expression over the path
location ~ "^/api/orders/[0-9]+$" {
    proxy_pass http://127.0.0.1:8080;
}
# git-config-leak
location = /.git/config {
    proxy_pass http://127.0.0.1:8080;
}
# spring-actuator
location ^~ /actuator/ {
    proxy_pass http://127.0.0.1:8080;
}
# wp-sqli-trap: a regular expression over the path
location ~ "^/[0-9]{2}/\"q\"\\.bak$" {
    proxy_pass http://127.0.0.1:8080;
}
# api-sqli-maze: a regular expression the proxy takes not
# (?i)union\s+select
`, written(t, Nginx, byPath))
}

// TestWrite_PathRegex_Caddy reads the regular expressions over the path as one path_regexp of a
// matcher of their own, beside the matcher of the paths: Caddy joins the lines of one matcher by
// and and takes a path_regexp once in a matcher, so the expressions stand as the alternatives of
// one, with their labyrinths as comments above it, and each matcher has its handle. The
// expression keeps its backslashes and escapes its double quotes alone.
func TestWrite_PathRegex_Caddy(t *testing.T) {
	assert.Equal(t, `# api-sqli-maze: a regular expression the proxy takes not
# (?i)union\s+select
@succubus {
	# git-config-leak
	path /.git/config
	# spring-actuator
	path /actuator/*
}
# env-leak: a regular expression over the path
# (^|/)\.env$
# env-leak: a regular expression over the path
# (^|/)\.env\.[A-Za-z0-9_]+$
# idor-api, GET: a regular expression over the path
# ^/api/orders/[0-9]+$
# wp-sqli-trap: a regular expression over the path
# ^/[0-9]{2}/"q"\.bak$
@succubus-regex path_regexp succubus "(^|/)\.env$|(^|/)\.env\.[A-Za-z0-9_]+$|^/api/orders/[0-9]+$|^/[0-9]{2}/\"q\"\.bak$"
handle @succubus {
	reverse_proxy 127.0.0.1:8080
}
handle @succubus-regex {
	reverse_proxy 127.0.0.1:8080
}
`, written(t, Caddy, byPath))
}

// TestWrite_PathRegex_RegexesAlone reads a set whose routes all stand by regular expressions over
// the path: nginx writes their locations, Caddy the one matcher and its handle, and no matcher of
// paths; an Ingress writes the one path.
func TestWrite_PathRegex_RegexesAlone(t *testing.T) {
	paths := []scenario.Path{{Labyrinth: "env-leak", Kind: scenario.PathRegex, Value: `(^|/)\.env$`}}
	assert.Contains(t, written(t, Nginx, paths), "location ~ \"(^|/)\\\\.env$\" {\n    proxy_pass http://127.0.0.1:8080;\n}\n")
	assert.Equal(t, "# env-leak: a regular expression over the path\nProxyPassMatch \"(^|/)\\.env$\" \"http://127.0.0.1:8080\"\n"+
		"# The switching of the protocol for the stream over WebSocket, set once on the worker the exact\n"+
		"# paths and the expressions share: httpd ignores it on a rule after the first that names the worker.\n"+
		"ProxySet \"http://127.0.0.1:8080\" upgrade=websocket\n", written(t, Apache, paths))
	assert.Equal(t, "http:\n  routers:\n    succubus:\n      # PathRegexp(`(^|/)\\.env$`): env-leak\n"+
		"      rule: \"PathRegexp(`(^|/)\\\\.env$`)\"\n      service: succubus\n  services:\n    succubus:\n      loadBalancer:\n        servers:\n"+
		"          - url: \"http://127.0.0.1:8080\"\n", written(t, Traefik, paths))
	assert.Equal(t, `# env-leak: a regular expression over the path
# (^|/)\.env$
@succubus-regex path_regexp succubus "(^|/)\.env$"
handle @succubus-regex {
	reverse_proxy 127.0.0.1:8080
}
`, written(t, Caddy, paths))
	assert.Equal(t, `        paths:
          # env-leak: a regular expression over the path, read from the start of the path alone
          - path: "/\\.env$"
            pathType: ImplementationSpecific
            backend:
              service:
                name: succubus
                port:
                  number: 80
`, written(t, Ingress, paths))
}

// TestWrite_PathRegex_Any reads a set with a route that takes any path: every request goes to the
// tarpit, and the regular expressions over the path need no location, no matcher and no path of
// their own.
func TestWrite_PathRegex_Any(t *testing.T) {
	paths := append([]scenario.Path{{Labyrinth: "probe", Kind: scenario.Any, Method: "POST"}},
		byPath[0], byPath[3], byPath[6])
	assert.Equal(t, `# probe, POST: every path
location / {
    proxy_pass http://127.0.0.1:8080;
}
# api-sqli-maze: a regular expression the proxy takes not
# (?i)union\s+select
`, written(t, Nginx, paths))
	assert.Equal(t, `# api-sqli-maze: a regular expression the proxy takes not
# (?i)union\s+select
handle {
	reverse_proxy 127.0.0.1:8080
}
`, written(t, Caddy, paths))
	assert.Equal(t, "# probe, POST: every path\nProxyPass \"/\" \"http://127.0.0.1:8080/\" upgrade=websocket\n# api-sqli-maze: a regular expression the proxy takes not\n# (?i)union\\s+select\n", written(t, Apache, paths))
	assert.Equal(t, "http:\n  routers:\n    succubus:\n      # PathPrefix(`/`): probe, POST, every path\n"+
		"      # api-sqli-maze: a regular expression the proxy takes not\n      # (?i)union\\s+select\n"+
		"      rule: \"PathPrefix(`/`)\"\n      service: succubus\n  services:\n    succubus:\n      loadBalancer:\n        servers:\n"+
		"          - url: \"http://127.0.0.1:8080\"\n", written(t, Traefik, paths))
	assert.Equal(t, `        paths:
          # probe, POST: every path
          - path: /
            pathType: Prefix
            backend:
              service:
                name: succubus
                port:
                  number: 80
          # api-sqli-maze: a regular expression the proxy takes not
          # (?i)union\s+select
`, written(t, Ingress, paths))
}

// TestWrite_PathRegex_LineBreak reads a regular expression over the path that holds a line break:
// no configuration of a proxy takes it on a line, and it stands as a comment, in every proxy.
func TestWrite_PathRegex_LineBreak(t *testing.T) {
	paths := []scenario.Path{
		{Labyrinth: "re", Kind: scenario.PathRegex, Value: "first\r\nsecond"},
		byPath[0],
	}
	for _, format := range Names() {
		depth := ""
		switch Format(format) {
		case Traefik:
			depth = "      "
		case Ingress:
			depth = "          "
		}
		assert.Contains(t, written(t, Format(format), paths), depth+"# re: a regular expression the proxy takes not\n"+depth+"# first\n"+depth+"# second\n", format)
	}
	assert.Equal(t, `@succubus-regex path_regexp succubus "(^|/)\.env$"`, lastLines(t, written(t, Caddy, paths), 4)[0])
}

// TestWrite_PathRegex_Ingress reads the regular expressions over the path as paths of the type
// ImplementationSpecific — the type the controller reads as an expression under use-regex —
// in the form the API server takes: an expression that names its own start loses it, for the
// controller puts a start before every path; one that begins with (^|/) goes with the slash of
// the start alone, read from the start as an expression that begins with a slash is, for the
// controller reads no path at depth; one that begins with anything else is a comment that says
// so. In a set that routes by an expression, the exact paths are expressions that end where the
// path ends: use-regex makes the controller read every path of the host from its start and
// without regard to its type, and an exact path written as it stands would take every path that
// begins with it. A prefix stays a prefix. Each expression stands in the double quotes of YAML,
// with its backslashes and its quotes escaped, so that the Ingress reads it back as written. The
// list parses as YAML, every path names the Service of the tarpit on its port and begins with a
// slash, every expression compiles once the controller puts the start before it, and the exact
// path as an expression takes the path alone. A regular expression over the whole request stays
// a comment.
func TestWrite_PathRegex_Ingress(t *testing.T) {
	out := written(t, Ingress, byPath)
	assert.Equal(t, `        paths:
          # env-leak: a regular expression over the path, read from the start of the path alone
          - path: "/\\.env$"
            pathType: ImplementationSpecific
            backend:
              service:
                name: succubus
                port:
                  number: 80
          # env-leak: a regular expression over the path, read from the start of the path alone
          - path: "/\\.env\\.[A-Za-z0-9_]+$"
            pathType: ImplementationSpecific
            backend:
              service:
                name: succubus
                port:
                  number: 80
          # idor-api, GET: a regular expression over the path
          - path: "/api/orders/[0-9]+$"
            pathType: ImplementationSpecific
            backend:
              service:
                name: succubus
                port:
                  number: 80
          # git-config-leak: an exact path, as an expression
          - path: "/\\.git/config$"
            pathType: ImplementationSpecific
            backend:
              service:
                name: succubus
                port:
                  number: 80
          # spring-actuator
          - path: /actuator/
            pathType: Prefix
            backend:
              service:
                name: succubus
                port:
                  number: 80
          # wp-sqli-trap: a regular expression over the path
          - path: "/[0-9]{2}/\"q\"\\.bak$"
            pathType: ImplementationSpecific
            backend:
              service:
                name: succubus
                port:
                  number: 80
          # api-sqli-maze: a regular expression the proxy takes not
          # (?i)union\s+select
`, out)

	// The list parses as YAML, and says what it looks like.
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
	require.Len(t, paths.Paths, 6)
	kinds := map[string]string{}
	for _, p := range paths.Paths {
		kinds[p.Path] = p.PathType
		assert.Equal(t, Service, p.Backend.Service.Name, p.Path)
		assert.Equal(t, ServicePort, p.Backend.Service.Port.Number, p.Path)
		assert.True(t, strings.HasPrefix(p.Path, "/"), "the API server takes a path that begins with a slash: %q", p.Path)
		if p.PathType == "ImplementationSpecific" {
			_, err := regexp.Compile("^" + p.Path)
			require.NoError(t, err, p.Path)
		}
	}
	assert.Equal(t, map[string]string{
		`/\.env$`:                "ImplementationSpecific",
		`/\.env\.[A-Za-z0-9_]+$`: "ImplementationSpecific",
		`/api/orders/[0-9]+$`:    "ImplementationSpecific",
		`/\.git/config$`:         "ImplementationSpecific",
		`/actuator/`:             "Prefix",
		`/[0-9]{2}/"q"\.bak$`:    "ImplementationSpecific",
	}, kinds)
	exact := regexp.MustCompile(`^/\.git/config$`)
	assert.True(t, exact.MatchString("/.git/config"))
	assert.False(t, exact.MatchString("/.git/config/x"), "a path that begins with the exact path stays with the site")
	assert.False(t, exact.MatchString("/.gitXconfig"), "the dot of the path is a dot")
	// Read from the start, the expression that stood for a file at any depth takes the file of
	// the root alone: the one of depth stays with the site.
	atDepth := regexp.MustCompile(`^/\.env$`)
	assert.True(t, atDepth.MatchString("/.env"))
	assert.False(t, atDepth.MatchString("/uploads/.env"))

	// An expression that begins with anything but a slash, ^/ or (^|/) cannot be a path, and its
	// comment says so; a set of such expressions alone takes no annotation, and its exact paths
	// stay as written.
	stray := written(t, Ingress, []scenario.Path{
		{Labyrinth: "re", Kind: scenario.PathRegex, Value: `\.env$`},
		{Labyrinth: "re", Kind: scenario.PathRegex, Value: `(?i)^/admin$`},
		{Labyrinth: "re", Kind: scenario.PathRegex, Value: "first\r\nsecond"},
		byPath[3],
	})
	assert.Equal(t, `        paths:
          # re: a regular expression the proxy takes not: the Ingress reads a path from its start and takes one that begins with ^/, with (^|/) or with a slash alone
          # \.env$
          # re: a regular expression the proxy takes not: the Ingress reads a path from its start and takes one that begins with ^/, with (^|/) or with a slash alone
          # (?i)^/admin$
          # re: a regular expression the proxy takes not
          # first
          # second
          # git-config-leak
          - path: /.git/config
            pathType: Exact
            backend:
              service:
                name: succubus
                port:
                  number: 80
`, stray)
}

// TestWrite_PathRegex_Traefik reads the regular expressions over the path as one PathRegexp each
// in the rule of the router, beside Path and PathPrefix, with the labyrinth and the method of
// each as a comment above the rule. The expressions keep their backslashes and their quotes
// between the backticks as Traefik reads them; the document escapes both for YAML, and the
// rule parsed back from the YAML is the one written. A regular expression over the whole
// request stays a comment.
func TestWrite_PathRegex_Traefik(t *testing.T) {
	out := written(t, Traefik, byPath)
	assert.Contains(t, out, "      # PathRegexp(`^/[0-9]{2}/\"q\"\\.bak$`): wp-sqli-trap\n")
	assert.Contains(t, out, "PathRegexp(`^/[0-9]{2}/\\\"q\\\"\\\\.bak$`)\"\n      service: succubus\n")
	var dynamic struct {
		HTTP struct {
			Routers map[string]struct{ Rule, Service string }
		} `yaml:"http"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(out), &dynamic))
	router := dynamic.HTTP.Routers[Service]
	assert.Equal(t, "Path(`/.git/config`) || PathPrefix(`/actuator/`) || PathRegexp(`(^|/)\\.env$`) || PathRegexp(`(^|/)\\.env\\.[A-Za-z0-9_]+$`) "+
		"|| PathRegexp(`^/api/orders/[0-9]+$`) || PathRegexp(`^/[0-9]{2}/\"q\"\\.bak$`)", router.Rule)
	assert.Equal(t, Service, router.Service)
	assert.Contains(t, out, "      # api-sqli-maze: a regular expression the proxy takes not\n      # (?i)union\\s+select\n")

	backtick := []scenario.Path{{Labyrinth: "re", Kind: scenario.PathRegex, Value: "^/a`b$"}, byPath[0]}
	assert.Contains(t, written(t, Traefik, backtick), "      # re: a regular expression the proxy takes not\n      # ^/a`b$\n")
	assert.NotContains(t, written(t, Traefik, backtick), "PathRegexp(`^/a`b$`)")
}

// TestWrite_PathRegex_Apache reads the regular expressions over the path as ProxyPassMatch, in
// the order of the set beside the exact paths and before the prefixes, with the expression as
// httpd reads it between the double quotes: its backslashes as they are and its double quotes
// escaped. The exact paths and the expressions share one worker and carry no parameter: a
// ProxySet after them sets upgrade=websocket on the worker once, for httpd keeps the parameter
// of the first rule that names it and ignores it on every rule after. A prefix is a worker of
// its own and carries the parameter on the rule.
func TestWrite_PathRegex_Apache(t *testing.T) {
	out := written(t, Apache, byPath)
	assert.Equal(t, `# env-leak: a regular expression over the path
ProxyPassMatch "(^|/)\.env$" "http://127.0.0.1:8080"
# env-leak: a regular expression over the path
ProxyPassMatch "(^|/)\.env\.[A-Za-z0-9_]+$" "http://127.0.0.1:8080"
# idor-api, GET: a regular expression over the path
ProxyPassMatch "^/api/orders/[0-9]+$" "http://127.0.0.1:8080"
# git-config-leak
ProxyPassMatch "^/\.git/config$" "http://127.0.0.1:8080"
# wp-sqli-trap: a regular expression over the path
ProxyPassMatch "^/[0-9]{2}/\"q\"\.bak$" "http://127.0.0.1:8080"
# api-sqli-maze: a regular expression the proxy takes not
# (?i)union\s+select
# spring-actuator
ProxyPass "/actuator/" "http://127.0.0.1:8080/actuator/" upgrade=websocket
# The switching of the protocol for the stream over WebSocket, set once on the worker the exact
# paths and the expressions share: httpd ignores it on a rule after the first that names the worker.
ProxySet "http://127.0.0.1:8080" upgrade=websocket
`, out)
	assert.Equal(t, 2, strings.Count(out, "upgrade=websocket"), "the ProxySet of the shared worker and the prefix")

	prefixes := []scenario.Path{{Labyrinth: "p", Kind: scenario.Prefix, Value: "/p/"}, byPath[3]}
	assert.NotContains(t, written(t, Apache, []scenario.Path{prefixes[0]}), "ProxySet", "no rule of the shared worker, no ProxySet")
	assert.Contains(t, written(t, Apache, prefixes), "ProxySet \"http://127.0.0.1:8080\" upgrade=websocket\n", "the ProxySet stands after the prefixes")
}

// TestQuoting reads the ways a regular expression goes into the double quotes of a proxy:
// nginx escapes a backslash and a double quote, Caddy a double quote alone.
func TestQuoting(t *testing.T) {
	assert.Equal(t, `^/a\\.b\"c$`, nginxString(`^/a\.b"c$`))
	assert.Equal(t, `^/a\.b\"c$`, caddyString(`^/a\.b"c$`))
	assert.Equal(t, `a|b|c`, alternatives([]line{{Value: "a"}, {Value: "b"}, {Value: "c"}}))
	assert.Equal(t, `^/a\\.b\"c$`, yamlString(`^/a\.b"c$`))
	assert.Equal(t, `^/a\.b\"c$`, apacheString(`^/a\.b"c$`))
}

// TestWrite_PathRegex_BarePrefix reads the path of a prefix without its slash where a regular
// expression over the path takes it: nginx answers 301 to that path for a location by a prefix
// that ends with a slash, whatever location by a regular expression matches it, so an exact
// location stands for the path, named by the labyrinths of the regular expressions that take
// it. A prefix whose path without its slash no route takes, and one whose path is an exact
// path of the set, stand with nothing added.
func TestWrite_PathRegex_BarePrefix(t *testing.T) {
	paths := []scenario.Path{
		{Labyrinth: "spring-actuator", Kind: scenario.PathRegex, Value: `^/(actuator|manage)/?$`},
		{Labyrinth: "spring-actuator", Kind: scenario.Prefix, Value: "/actuator/"},
		{Labyrinth: "spring-actuator", Kind: scenario.Prefix, Value: "/manage/"},
		{Labyrinth: "wp-sqli-trap", Kind: scenario.Prefix, Value: "/wp-admin/"},
		{Labyrinth: "files", Kind: scenario.Prefix, Value: "/files/"},
		{Labyrinth: "files", Kind: scenario.Exact, Value: "/files"},
		{Labyrinth: "blog", Kind: scenario.Prefix, Value: "/blog/"},
		{Labyrinth: "blog", Kind: scenario.PathRegex, Value: "^/blog/entry/[0-9]+$"},
		{Labyrinth: "root", Kind: scenario.Prefix, Value: "/"},
		{Labyrinth: "root", Kind: scenario.PathRegex, Value: `\A/?\z`},
	}
	assert.Equal(t, "# spring-actuator: the prefix without its slash, for nginx answers 301 to it otherwise\nlocation = /actuator {\n    proxy_pass http://127.0.0.1:8080;\n}\n# spring-actuator: the prefix without its slash, for nginx answers 301 to it otherwise\nlocation = /manage {\n    proxy_pass http://127.0.0.1:8080;\n}\n",
		strings.Join(lastLines(t, written(t, Nginx, paths), 8), "\n")+"\n", "the exact locations close the output, in the order of the prefixes")
	assert.NotContains(t, written(t, Nginx, paths), "location = /wp-admin {\n", "no route of the set takes /wp-admin: the redirect of nginx stands")
	assert.Equal(t, 1, strings.Count(written(t, Nginx, paths), "location = /files {\n"), "the exact path of the set stands once")
	assert.NotContains(t, written(t, Nginx, paths), "location = /\n", "a prefix that is the slash alone adds nothing")
}

// lastLines returns the last lines of a text.
func lastLines(t *testing.T, text string, n int) []string {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	require.LessOrEqual(t, n, len(lines))
	return lines[len(lines)-n:]
}
