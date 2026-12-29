// SPDX-License-Identifier: MIT

package language

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// pins stands in for the digests the package pins, for a test that installs or loads lists
// made of its own sources; the pins of the package stand again when the test ends.
func pins(t *testing.T, english, given, family []byte) {
	t.Helper()
	before := installed
	t.Cleanup(func() { installed = before })
	installed[0].sum, installed[1].sum, installed[2].sum = sumOf(english), sumOf(given), sumOf(family)
}

// sumOf is the SHA-256 of bytes as the package writes it.
func sumOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// TestLoad reads the lists of a directory: none there and the words are left to be built, each
// word a line where the list pinned stands, and a list that stands there with other bytes an
// error that names it.
func TestLoad(t *testing.T) {
	empty := t.TempDir()
	lists, report, err := Load(empty)
	require.NoError(t, err)
	assert.Equal(t, Lists{}, lists)
	assert.Equal(t, Report{}, report)

	_, report, err = Load(filepath.Join(empty, "not", "there"))
	require.NoError(t, err)
	assert.Equal(t, Report{}, report, "a directory that is not there holds no list")

	english := []byte("aardvark\nback\n")
	pins(t, english, nil, nil)
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, installed[0].file), english, 0o600))
	lists, report, err = Load(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{"aardvark", "back"}, lists.English)
	assert.Nil(t, lists.Given)
	assert.Equal(t, Report{English: 2}, report)

	require.NoError(t, os.WriteFile(filepath.Join(dir, installed[0].file), []byte("other words\n"), 0o600))
	_, _, err = Load(dir)
	require.ErrorContains(t, err, installed[0].file+" in "+dir+" is not the list the installation writes")
}
