// SPDX-License-Identifier: MIT

package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"
)

// samples are the identifiers of the eight samples of the release, in the order validate names
// them: the order of the directory.
var samples = []string{"api-sqli-maze", "env-leak", "idor-api", "path-traversal", "spring-actuator", "wp-sqli-trap", "ws-chat", "xss-search"}

func TestDemo(t *testing.T) {
	t.Run("validate checks the samples embedded in the binary", func(t *testing.T) {
		out, err := executed(t, "validate", "--demo")
		require.NoError(t, err)
		lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
		require.Len(t, lines, 1+len(samples)+3, "the head of the table, a line per sample, and a warning per state that reflects raw")
		for i, id := range samples {
			assert.True(t, strings.HasPrefix(lines[i+1], id+"\t"), lines[i+1])
		}
		assert.Equal(t, 3, strings.Count(out, ": W5: "), "the sample that reflects raw is in the set, named by its three states")
		assert.NotContains(t, out, "W6", "no sample is left out of the demo")
	})

	t.Run("serve answers from the samples embedded in the binary, and the log says what stands", func(t *testing.T) {
		f := prepared(t, "")
		served := start(t, f.demoCommand)
		t.Cleanup(func() {
			raise(t, syscall.SIGINT)
			require.NoError(t, <-served.ended)
		})
		client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
		t.Cleanup(client.CloseIdleConnections)
		get := func(path string) int {
			t.Helper()
			res, err := client.Get("http://" + served.catch + path)
			require.NoError(t, err)
			require.NoError(t, res.Body.Close())
			return res.StatusCode
		}

		// A path of a sample is answered, and the path of the labyrinth of the directory is
		// not: the directory is not read.
		assert.Equal(t, http.StatusOK, get("/actuator"))
		assert.Equal(t, http.StatusNotFound, get("/echo"))
		assert.Contains(t, served.logs.String(), "the demo set stands: 8 samples, for a demo and for tests alone")
		assert.Contains(t, served.logs.String(), "scenarios=8")
	})

	t.Run("the samples and a directory are named one at a time", func(t *testing.T) {
		for _, command := range []string{"serve", "validate"} {
			_, err := executed(t, command, "--demo", "--scenarios", t.TempDir())
			require.ErrorContains(t, err, "--demo takes the samples embedded in the binary alone", command)
		}
	})

	t.Run("a directory without a labyrinth costs the start, and the two ways to a set are named", func(t *testing.T) {
		f := prepared(t, "")
		require.NoError(t, os.Remove(filepath.Join(f.scenarios, "echo.yaml")))
		var said lockedBuffer
		cmd := newRootCommand()
		cmd.SetArgs([]string{"serve", "--config", f.config, "--scenarios", f.scenarios})
		cmd.SetOut(&said)
		cmd.SetErr(&said)
		err := cmd.Execute()
		require.ErrorContains(t, err, "the set is empty: name a directory with labyrinths in --scenarios, or take the samples with --demo")
		assert.NotContains(t, said.String(), "the tarpit listens", "nothing listened")

		_, err = executed(t, "validate", "--scenarios", f.scenarios)
		require.ErrorContains(t, err, "the set is empty")
	})

	goleak.VerifyNone(t)
}
