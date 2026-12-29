// SPDX-License-Identifier: MIT

package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/language"
)

// TestLoad_Language reads where the words of the documents come from: no list beside the
// binary and they are built, each word of its vocabulary; a list that stands there with other
// bytes than the installation writes costs the start, and is named.
func TestLoad_Language(t *testing.T) {
	standing, err := Load(Options{Demo: true, LanguageDir: filepath.Join(t.TempDir(), "not", "there")})
	require.NoError(t, err)
	assert.Equal(t, language.Report{}, standing.Words)

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "english-words.txt"), []byte("other\nwords\n"), 0o600))
	_, err = Load(Options{Demo: true, LanguageDir: dir})
	require.ErrorContains(t, err, "english-words.txt in "+dir+" is not the list the installation writes")
}
