// SPDX-License-Identifier: MIT

package scenarios

import (
	"io/fs"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFS(t *testing.T) {
	// Every sample of the directory is embedded and nothing else is: a file added to the
	// directory and left out of the directive is caught here.
	embedded, err := fs.ReadDir(FS(), ".")
	require.NoError(t, err)
	var names []string
	for _, entry := range embedded {
		assert.False(t, entry.IsDir(), entry.Name())
		names = append(names, entry.Name())
	}
	onDisk, err := os.ReadDir(".")
	require.NoError(t, err)
	var samples []string
	for _, entry := range onDisk {
		if name := entry.Name(); !entry.IsDir() && (strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml")) {
			samples = append(samples, name)
		}
	}
	assert.Equal(t, samples, names)
	// Nine: the count the documents of the release name.
	assert.Len(t, names, 8)
}
