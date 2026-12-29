// SPDX-License-Identifier: MIT

package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestLanguage_Command reads that the command of the lists stands under language, names its
// directory, and that a run names where it reads the lists.
func TestLanguage_Command(t *testing.T) {
	out, err := executed(t, "language", "install", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "succubus language install [--dir <dir>]")

	out, err = executed(t, "serve", "--help")
	require.NoError(t, err)
	assert.Contains(t, out, "--language-dir string")
}
