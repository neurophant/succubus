// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// routed runs routes with the arguments given and returns its output and its error output.
func routed(t *testing.T, args ...string) (out, errs string, err error) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := newRootCommand()
	cmd.SetArgs(append([]string{"routes"}, args...))
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	err = cmd.Execute()
	return stdout.String(), stderr.String(), err
}

func TestRoutes(t *testing.T) {
	const samples = "../../scenarios"

	t.Run("nginx takes the exact paths, the prefixes and the regular expressions over the path, and names the expressions over the request", func(t *testing.T) {
		out, errs, err := routed(t, "--format", "nginx", "--scenarios", samples)
		require.NoError(t, err)
		assert.Contains(t, out, "# wp-sqli-trap\nlocation = /wp-login.php {\n    proxy_pass http://127.0.0.1:8080;\n}\n", "one line for the path two routes share, sent to the listener of the default configuration")
		assert.Contains(t, out, "location ^~ /wp-admin/ {\n", "a prefix carries ^~, so that no regular expression of the site takes a path under it")
		assert.Contains(t, out, "# env-leak: a regular expression over the path\n"+`location ~ "(^|/)\\.env\\.(prod|production|live)$" {`+"\n",
			"a route by path_regex is a location by a regular expression, its backslashes escaped for nginx")
		assert.Contains(t, out, "# api-sqli-maze: a regular expression the proxy takes not\n# (?i)(0x[0-9a-f]{4,}|decode\\(|::hex|\\\\x[0-9a-f]{2}|unhex\\(|char\\()\n",
			"a route by a regular expression over the whole request stays a comment")
		assert.NotContains(t, out, "/search", "the labyrinth that reflects raw is out of the set while the configuration keeps the key off")
		assert.Contains(t, errs, "W6", "and its leaving is said on the error output")
		assert.NotContains(t, out, "W6", "the output holds the paths alone")
	})

	t.Run("every proxy is written in its own syntax", func(t *testing.T) {
		for format, want := range map[string]string{
			"caddy":   "@succubus {\n\t# api-sqli-maze\n\tpath /api/v2/internal/debug/config*\n",
			"traefik": "      rule: \"Path(`/api/orders`) || Path(`/api/users`) || Path(`/api/debug/journal.sql`) || Path(`/files/download`)",
			"apache":  "ProxyPassMatch \"^/api/v1/users$\" \"http://127.0.0.1:8080\"\n# env-leak: a regular expression over the path\nProxyPassMatch \"(^|/)\\.env\\.(prod|production|live)$\" \"http://127.0.0.1:8080\"\n",
			"ingress": "          # idor-api: an exact path, as an expression\n          - path: \"/api/orders$\"\n            pathType: ImplementationSpecific\n",
		} {
			out, _, err := routed(t, "--format", format, "--scenarios", samples)
			require.NoError(t, err, format)
			assert.Contains(t, out, want, format)
		}
		out, _, err := routed(t, "--format", "caddy", "--scenarios", samples)
		require.NoError(t, err)
		assert.Contains(t, out, "@succubus-regex path_regexp succubus \"^/api/v1/users$|(^|/)\\.env\\.(prod|production|live)$|",
			"Caddy takes the regular expressions over the path as the alternatives of one path_regexp, their backslashes as they are")
		out, _, err = routed(t, "--format", "ingress", "--scenarios", samples)
		require.NoError(t, err)
		assert.Contains(t, out, "          # idor-api: a regular expression over the path\n          - path: \"/api/orders/[0-9]+$\"\n            pathType: ImplementationSpecific\n",
			"a route by path_regex is a path of the type ImplementationSpecific, in the double quotes of YAML, its own start given up to the controller")
		assert.Contains(t, out, "          # api-sqli-maze: a regular expression the proxy takes not\n          # (?i)(0x[0-9a-f]{4,}|decode\\(|::hex|\\\\x[0-9a-f]{2}|unhex\\(|char\\()\n",
			"a route by a regular expression over the whole request stays a comment")
		assert.NotContains(t, out, "number: 8080", "the backend is the Service of the tarpit on the port the manifests give it, not the listener of the pod")
		assert.Equal(t, 37, strings.Count(out, "number: 80\n"), "one path for each of the fifteen exact paths, the nine prefixes and the thirteen expressions of the seven labyrinths")
	})

	t.Run("the configuration names the listener, and its key lets the labyrinth that reflects raw in", func(t *testing.T) {
		config := written(t, t.TempDir(), "config.yaml", "listen: \"10.1.2.3:9000\"\nraw_reflection: true\n")
		out, errs, err := routed(t, "--format", "nginx", "--scenarios", samples, "--config", config)
		require.NoError(t, err)
		assert.Contains(t, out, "proxy_pass http://10.1.2.3:9000;")
		assert.Contains(t, out, "location = /search {", "with the key on, the labyrinth stands in the set")
		assert.NotContains(t, errs, "W6")
	})

	t.Run("the routes of a double stay out of the recipe of the site, and --doubles prints them", func(t *testing.T) {
		dir := t.TempDir()
		written(t, dir, "probe.yaml", "id: probe\nname: \"The probe\"\nroutes:\n  - when: { path: /a }\n    goto: one\nstates:\n  one:\n    body: ok\n")
		written(t, dir, "twice.yaml", "id: twice\nname: \"The double\"\ntripwire: true\nroutes:\n  - when: { path: /products }\n    goto: one\nstates:\n  one:\n    body: a page of the site\n")

		out, _, err := routed(t, "--format", "nginx", "--scenarios", dir)
		require.NoError(t, err)
		assert.Contains(t, out, "location = /a {\n", "the labyrinth stands in the recipe")
		assert.NotContains(t, out, "/products", "the double stands on an address of its own: its paths are not sent to the tarpit for the site")

		out, _, err = routed(t, "--format", "nginx", "--scenarios", dir, "--doubles")
		require.NoError(t, err)
		assert.Contains(t, out, "location = /a {\n")
		assert.Contains(t, out, "location = /products {\n", "asked for, the routes of the double are printed")

		plain, _, err := routed(t, "--format", "nginx", "--scenarios", samples)
		require.NoError(t, err)
		marked, _, err := routed(t, "--format", "nginx", "--scenarios", samples, "--doubles")
		require.NoError(t, err)
		assert.Equal(t, plain, marked, "a set without a double prints the same with the flag and without it")
	})

	t.Run("a name no proxy goes by, a set that does not load and a path no proxy writes are errors", func(t *testing.T) {
		_, _, err := routed(t, "--format", "haproxy", "--scenarios", samples)
		require.ErrorContains(t, err, "no proxy goes by \"haproxy\": nginx, caddy, traefik, apache, ingress")
		_, _, err = routed(t, "--scenarios", samples)
		require.ErrorContains(t, err, "no proxy goes by \"\": nginx, caddy, traefik, apache, ingress")

		_, _, err = routed(t, "--format", "nginx", "--scenarios", filepath.Join(t.TempDir(), "no", "such", "directory"))
		require.Error(t, err)

		dir := t.TempDir()
		spaced := written(t, dir, "spaced.yaml", "id: spaced\nname: \"The spaced\"\nroutes:\n  - when: { path: \"/a b\" }\n    goto: one\nstates:\n  one:\n    body: ok\n")
		require.NoError(t, os.Chmod(spaced, 0o600))
		_, _, err = routed(t, "--format", "nginx", "--scenarios", dir)
		require.ErrorContains(t, err, `the exact path "/a b" of spaced cannot be written for a proxy as it stands: it holds ' '`)
	})
}
