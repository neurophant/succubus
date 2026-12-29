// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/app"
)

// lost is a labyrinth whose bait names a path nothing of the set takes.
const lost = `id: lost
name: "The lost bait"
routes:
  - when: { path: /lost }
    goto: one
states:
  one:
    bloat:
      kind: env_dump
      size_kb: 1
      bait: "the way on is /nowhere-at-all"
`

// checked runs check with the arguments given, its output and its errors to the writers given.
func checked(t *testing.T, out, errs io.Writer, args ...string) error {
	t.Helper()
	cmd := newRootCommand()
	cmd.SetArgs(append([]string{"check"}, args...))
	cmd.SetOut(out)
	cmd.SetErr(errs)
	return cmd.Execute()
}

// shown reads the lines of the check from its table: a row a line, a column a field, and a
// dash where a line carries no fix.
func shown(t *testing.T, table string) []app.Line {
	t.Helper()
	var lines []app.Line
	for row := range strings.Lines(table) {
		id, rest, found := strings.Cut(strings.TrimSuffix(row, "\n"), " | ")
		require.True(t, found, row)
		result, rest, found := strings.Cut(rest, " | ")
		require.True(t, found, row)
		fact, fix, _ := strings.Cut(rest, " | ")
		if fix == "-" {
			fix = ""
		}
		lines = append(lines, app.Line{ID: id, Result: result, Fact: fact, Fix: fix})
	}
	return lines
}

// TestCheck reads the command over a run of the tarpit: --json carries the lines the table
// does, with every check from C1 to C13 among them; a failure ends the binary with 1; a
// misuse with 2.
func TestCheck(t *testing.T) {
	// A run answering from the echo and the lost bait, every pause at the thousandth of its
	// length, with the crawler of a search engine left alone.
	f := prepared(t, "delay_scale: 0.001\nexclude:\n  user_agents: ['(?i)googlebot']\n")
	written(t, f.scenarios, "lost.yaml", lost)
	served := startServe(t, f)
	t.Cleanup(func() { raise(t, syscall.SIGINT); require.NoError(t, <-served.ended) })
	site, configuration, listener := "http://"+served.catch, f.config, served.management

	// A directory holding the echo alone: nothing in it fails, and the warnings are allowed.
	whole := filepath.Join(t.TempDir(), "scenarios")
	require.NoError(t, os.MkdirAll(whole, 0o700))
	written(t, whole, "echo.yaml", echo)

	t.Run("the listener of the management is named, or the checks that read it are not judged", func(t *testing.T) {
		// The configuration leaves the port to the system: where the run listens, only the
		// flag can say.
		var table bytes.Buffer
		err := checked(t, &table, io.Discard, "--target", site, "--config", configuration, "--scenarios", whole)
		code, _ := statusOf(t, err)
		assert.Equal(t, 0, code, table.String())
		assert.Contains(t, table.String(), "C10 | skip | management.listen of the configuration is 127.0.0.1:0: the system gives the port when the run starts")
		assert.Contains(t, table.String(), "C8 | skip | management.listen of the configuration is 127.0.0.1:0")
	})

	t.Run("--json carries the lines the table does, and the exit code is 0", func(t *testing.T) {
		var table, progress bytes.Buffer
		err := checked(t, &table, &progress, "--target", site, "--config", configuration, "--management", listener, "--scenarios", whole)
		code, cause := statusOf(t, err)
		assert.Equal(t, 0, code, table.String())
		assert.NoError(t, cause)
		assert.Contains(t, progress.String(), "C12 | pass | echo: 1 of 1 states reached", "the walk says each labyrinth as it is done")

		var asJSON bytes.Buffer
		err = checked(t, &asJSON, &progress, "--json", "--target", site, "--config", configuration, "--management", listener, "--scenarios", whole)
		code, _ = statusOf(t, err)
		assert.Equal(t, 0, code, asJSON.String())

		var carried []app.Line
		require.NoError(t, json.Unmarshal(asJSON.Bytes(), &carried))
		lines := shown(t, table.String())
		require.NotEmpty(t, lines)
		assert.Len(t, carried, len(lines))
		for i := range carried {
			// A row is a line: what a fact holds of line breaks the table says as spaces.
			carried[i].Fact = strings.ReplaceAll(strings.ReplaceAll(carried[i].Fact, "\r\n", " "), "\n", " ")
		}
		assert.Equal(t, lines, carried)
		var ids []string
		for _, line := range lines {
			ids = append(ids, line.ID)
		}
		assert.ElementsMatch(t, []string{"C1", "C2", "C3", "C4", "C5", "C6", "C7", "C8", "C9", "C10", "C11", "C12", "C13"},
			slices.Compact(slices.Sorted(slices.Values(ids))), "every check says a line, and none but they")
	})

	t.Run("a failure ends the binary with 1", func(t *testing.T) {
		var table bytes.Buffer
		err := checked(t, &table, io.Discard, "--target", site, "--config", configuration, "--management", listener, "--scenarios", f.scenarios)
		code, cause := statusOf(t, err)
		assert.Equal(t, 1, code, table.String())
		assert.NoError(t, cause, "the lines are written, and nothing more is said")
		assert.Contains(t, table.String(),
			"C12 | fail | the bait of lost, state one, names /nowhere-at-all, which no route of the set takes | ")
	})

	t.Run("a misuse ends the binary with 2", func(t *testing.T) {
		for _, tc := range []struct {
			args []string
			want string
		}{
			{nil, "name the site with --target"},
			{[]string{"--target", "http://127.0.0.1:1/probe"}, "a site is a scheme, a host and a port"},
			{[]string{"--target", site, "--demo", "--scenarios", whole}, "--scenarios is stated too"},
			{[]string{"--target", site, "extra"}, "check takes its target with --target, and no argument"},
			{[]string{"--target", site, "--bogus"}, "unknown flag: --bogus"},
			// The listener is an address, as to serve and reload: one written as the target is —
			// with its scheme — is refused before any check runs, not asked as a host named http.
			{[]string{"--target", site, "--management", "http://" + listener}, "--management: an address as host:port"},
		} {
			var out bytes.Buffer
			err := checked(t, &out, io.Discard, tc.args...)
			code, cause := statusOf(t, err)
			assert.Equal(t, 2, code, tc.args)
			assert.ErrorContains(t, cause, tc.want)
			assert.Empty(t, out.String(), "a misuse writes nothing")
		}
	})
}
