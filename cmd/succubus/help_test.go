// SPDX-License-Identifier: MIT

package main

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// grouped are the commands of the fourteen the help gives an example and a group to.
var grouped = []string{
	"serve", "validate", "version", "reload", "new", "prompt", "install", "chain",
	"cve", "double", "language", "routes", "audit", "check",
}

func commandOf(t *testing.T, root *cobra.Command, name string) *cobra.Command {
	t.Helper()
	cmd, _, err := root.Find([]string{name})
	require.NoError(t, err)
	require.Equal(t, name, cmd.Name(), "the command is found by its name")
	return cmd
}

// TestHelp_Examples reads that every command of the list carries an example, and that every
// line of it that names the command line parses: the command is found and its flags are taken.
func TestHelp_Examples(t *testing.T) {
	root := newRootCommand()
	for _, name := range grouped {
		t.Run(name, func(t *testing.T) {
			cmd := commandOf(t, root, name)
			require.NotEmpty(t, cmd.Example, "the help carries an example")
			lines := 0
			for line := range strings.Lines(cmd.Example) {
				fields := strings.Fields(line)
				if len(fields) == 0 || fields[0] != "succubus" {
					continue // a comment or an empty line
				}
				lines++
				found, flags, err := root.Find(fields[1:])
				require.NoError(t, err, "the line of the example names a command: %s", line)
				require.NoError(t, found.ParseFlags(flags), "the flags of the line parse: %s", line)
			}
			assert.Positive(t, lines, "the example names the command line at least once")
		})
	}
}

// TestHelp_Groups reads that every command of the list but version stands in one of the three
// groups of the help, and that the root help lists the groups by their titles.
func TestHelp_Groups(t *testing.T) {
	root := newRootCommand()
	titles := map[string]string{}
	for _, group := range root.Groups() {
		titles[group.ID] = group.Title
	}
	require.Len(t, titles, 3)
	for _, name := range grouped {
		cmd := commandOf(t, root, name)
		if name == "version" {
			assert.Empty(t, cmd.GroupID)
			continue
		}
		assert.Contains(t, titles, cmd.GroupID, "%s stands in a group of the help", name)
	}
}

// TestHelp_Completion reads that the help of every shell of completion names no system
// outside the release, and that the script of bash is written.
func TestHelp_Completion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		out, err := executed(t, "completion", shell, "--help")
		require.NoError(t, err)
		assert.Contains(t, out, "Generate the autocompletion script", "the help of %s is printed", shell)
		assert.NotContains(t, strings.ToLower(out), "macos", "the help of %s", shell)
	}
	out, err := executed(t, "completion", "bash")
	require.NoError(t, err)
	assert.Contains(t, out, "__start_succubus", "the script of bash is written")
}
