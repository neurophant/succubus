// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/double"
)

// audited runs audit with the arguments given and returns its output and its error.
func audited(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCommand()
	cmd.SetArgs(append([]string{"audit"}, args...))
	cmd.SetOut(&out)
	cmd.SetErr(&bytes.Buffer{})
	err := cmd.Execute()
	return out.String(), err
}

// statusOf returns the code a command ends the binary with, or zero where it ends with the
// code of the library.
func statusOf(t *testing.T, err error) (int, error) {
	t.Helper()
	var status exitStatus
	if errors.As(err, &status) {
		return status.code, status.cause
	}
	require.NoError(t, err)
	return 0, nil
}

// TestAudit reads the command over the fixture of the double: a draft is clean, a labyrinth
// that carries values names them, and a misuse ends the binary with 2.
func TestAudit(t *testing.T) {
	const capture = "../../internal/double/testdata/capture.har"

	data, err := os.ReadFile(capture) //nolint:gosec // the path is the test's own, under testdata
	require.NoError(t, err)
	c, err := double.Read(data)
	require.NoError(t, err)
	surface, err := double.Of(c, "")
	require.NoError(t, err)
	draftText, err := surface.Scenario("shop-double")
	require.NoError(t, err)
	dir := t.TempDir()
	draft := filepath.Join(dir, "draft.yaml")
	require.NoError(t, os.WriteFile(draft, draftText, 0o600)) //nolint:gosec // the path and the text are the test's own
	leaky := written(t, dir, "leaky.yaml", "id: leaky\nroutes:\n  - when: {method: GET, path: /}\n    goto: one\nstates:\n  one:\n"+
		"    headers: {Content-Type: application/json, X-Trace-Id: \"98451\"}\n"+
		"    body: |\n      {\"note\": \"Call Marguerite Delacroix\", \"status\": \"paid-SENTINEL\"}\n")

	t.Run("a draft is clean, and the exit code is 0", func(t *testing.T) {
		out, err := audited(t, "--from", capture, draft)
		code, _ := statusOf(t, err)
		assert.Equal(t, 0, code)
		assert.Equal(t, "AUDIT | clean | "+draft+"\n", out)
	})

	// The lines the leaky labyrinth is named by: the state, the part of its answer and the line
	// of the file; the value; the entry of the capture, its side and the key that hold it.
	const named = "AUDIT | finding | %s, state one, body, line 9: the value \"Marguerite Delacroix\", held by the capture at entry 1, response, body\n" +
		"AUDIT | finding | %s, state one, header X-Trace-Id, line 7: the value \"98451\", held by the capture at entry 1, response, body\n" +
		"AUDIT | finding | %s, state one, body, line 9: the value \"paid-SENTINEL\", held by the capture at entry 12, request, parameter status\n"
	findings := fmt.Sprintf(named, leaky, leaky, leaky)
	clean := "AUDIT | clean | " + draft + "\n"

	t.Run("a labyrinth that carries values names them, and the exit code is 1", func(t *testing.T) {
		out, err := audited(t, "--from", capture, leaky)
		code, cause := statusOf(t, err)
		assert.Equal(t, 1, code)
		assert.NoError(t, cause, "the findings are written, and nothing more is said")
		assert.Equal(t, findings, out)
	})

	t.Run("every labyrinth is audited, in the order named", func(t *testing.T) {
		out, err := audited(t, "--from", capture, draft, leaky, draft)
		code, _ := statusOf(t, err)
		assert.Equal(t, 1, code)
		assert.Equal(t, clean+findings+clean, out)
	})

	t.Run("a misuse ends the binary with 2", func(t *testing.T) {
		for _, tc := range []struct {
			args []string
			want string
		}{
			{[]string{draft}, "name the capture with --from"},
			{[]string{"--from", capture}, "name the labyrinths to audit"},
			{[]string{"--from", "no-such.har", draft}, "open no-such.har"},
			{[]string{"--from", capture, "no-such.yaml"}, "open no-such.yaml"},
			{[]string{"--from", capture, draft, "--bogus"}, "unknown flag: --bogus"},
		} {
			out, err := audited(t, tc.args...)
			code, cause := statusOf(t, err)
			assert.Equal(t, 2, code, tc.args)
			require.ErrorContains(t, cause, tc.want)
			assert.Empty(t, out, "a misuse writes nothing")
		}

		// A capture that reads not, and a labyrinth that is not a scenario.
		_, err := audited(t, "--from", draft, draft)
		_, cause := statusOf(t, err)
		require.ErrorContains(t, cause, "not a file of HTTP Archive")
		notes := written(t, dir, "notes.yaml", "name: notes\n")
		_, err = audited(t, "--from", capture, notes)
		_, cause = statusOf(t, err)
		require.ErrorContains(t, cause, notes+": not a scenario: no states stand in it")
	})
}
