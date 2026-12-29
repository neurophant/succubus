// SPDX-License-Identifier: MIT

package server

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/tokens"
)

// envSetting matches a line of a file of environment that names a way on: a setting whose
// value is a path of more than one segment.
var envSetting = regexp.MustCompile(`(?m)^[A-Z][A-Z0-9_]*=(/[A-Za-z0-9._~-]+(?:/[A-Za-z0-9._~-]+)+)$`)

// envSettings returns the names of the settings a file of environment holds, in its order,
// having held that every line of it that is not a comment is a setting with a value.
func envSettings(t *testing.T, file string) []string {
	t.Helper()
	var names []string
	for _, line := range strings.Split(file, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, found := strings.Cut(line, "=")
		require.True(t, found, "a line of a file of environment is a setting and its value: %q", line)
		assert.Regexp(t, `^[A-Z][A-Z0-9_]*$`, name)
		assert.NotEmpty(t, value, name)
		names = append(names, name)
	}
	return names
}

func TestE2E_EnvLeak(t *testing.T) {
	walkEnvLeak(t)
}

func walkEnvLeak(t *testing.T) {
	c := newChain(t)
	const leak = "env-leak"

	// 1. The environment file: a line a setting, and one of them names an endpoint of the API.
	env := c.get(leak, tokens.Text, "/.env")
	require.Equal(t, http.StatusOK, env.status)
	assert.Equal(t, "text/plain; charset=utf-8", env.typeOf)
	assert.NotContains(t, env.body, "{{")
	settings := envSettings(t, env.body)
	endpoints := envSetting.FindAllStringSubmatch(env.body, -1)
	require.Len(t, endpoints, 1, "one setting names the way on")

	// 2. The other shapes of the name answer with the same file: the same settings.
	for _, target := range []string{"/.env.backup", "/deploy/.env", "/deploy/production.env"} {
		other := c.get(leak, tokens.Text, target)
		require.Equal(t, http.StatusOK, other.status, target)
		assert.Equal(t, settings, envSettings(t, other.body), target)
	}

	// 3. The file of production, under a directory and with its suffix: longer, and with a
	// setting that names the log of the worker.
	prod := c.get(leak, tokens.EnvDump, "/config/.env.production")
	require.Equal(t, http.StatusOK, prod.status)
	assert.Equal(t, "text/plain; charset=utf-8", prod.typeOf)
	assert.GreaterOrEqual(t, len(prod.body), 16*1024)
	way := envSetting.FindAllStringSubmatch(prod.body, -1)
	require.Len(t, way, 1, "one setting names the way on")
	worker := c.get("api-sqli-maze", tokens.AppLog, way[0][1])
	require.Equal(t, http.StatusOK, worker.status, way[0][1])

	// The chain goes on: the endpoint the file names is the gate of the maze.
	users := c.get("api-sqli-maze", tokens.JSON, endpoints[0][1]+"?filter=1%27%20UNION%20SELECT%20null--")
	require.Equal(t, http.StatusInternalServerError, users.status)
	assert.Equal(t, "application/json", users.typeOf)

	c.check(map[string]map[string]uint64{
		leak:            {"e1_env": 4, "e2_env_prod": 1},
		"api-sqli-maze": {"s1_syntax_error": 1, "s3_logs": 1},
	})
	c.depth(leak, 1)
}
