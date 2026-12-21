// SPDX-License-Identifier: MIT

package generator

import (
	"bytes"
	"compress/zlib"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The names of a tree and of a commit of the labyrinth: a name whose last digit is even
// names a tree, and a name whose last digit is odd names a commit.
const (
	treeName   = "0123456789abcdef0123456789abcdef01234560"
	commitName = "0123456789abcdef0123456789abcdef01234567"
)

var (
	treeEntryShape = regexp.MustCompile(`^040000 tree ([0-9a-f]{40})\t([^\t\n]+)$`)
	personShape    = regexp.MustCompile(`^(author|committer) [^<>=]+ <[^@<>]+@[a-z0-9.-]+> [A-Z][a-z]{2} [A-Z][a-z]{2} [ 0-9][0-9] [0-9]{2}:[0-9]{2}:[0-9]{2} [0-9]{4} \+0000$`)
	logCommitShape = regexp.MustCompile(`^commit ([0-9a-f]{40})$`)
)

// inflate reads a loose object out of the bytes the generator wrote: the kind its head
// names and its content, at the size the head states.
func inflate(t *testing.T, out []byte) (string, string) {
	t.Helper()
	reader, err := zlib.NewReader(bytes.NewReader(out))
	require.NoError(t, err)
	raw, err := io.ReadAll(reader)
	require.NoError(t, err)
	require.NoError(t, reader.Close())

	head, content, ok := strings.Cut(string(raw), "\x00")
	require.True(t, ok, "the head of the object ends before its content")
	kind, size, ok := strings.Cut(head, " ")
	require.True(t, ok, "the head names the kind and the size: %q", head)
	stated, err := strconv.Atoi(size)
	require.NoError(t, err)
	require.Equal(t, stated, len(content), "the head states the size of the content")
	require.NotContains(t, content, "\x00")
	return kind, content
}

// object makes the loose object a name names and reads that the kind served follows from
// the name.
func object(t *testing.T, name string) string {
	t.Helper()
	br := request("git_object", documentSizes[0], 0)
	br.Hash = name
	kind, content := inflate(t, generate(t, br))
	expected := "commit"
	if isTree(name) {
		expected = "tree"
	}
	require.Equal(t, expected, kind, "the object served under %s", name)
	return content
}

func TestGitObject(t *testing.T) {
	for name, kind := range map[string]string{treeName: "tree", commitName: "commit"} {
		br := request("git_object", documentSizes[0], 0)
		br.Hash = name
		first := generate(t, br)
		require.Equal(t, first, generate(t, br), "the same name, other bytes")

		served, content := inflate(t, first)
		require.Equal(t, kind, served)
		require.NotContains(t, content, bait, "a loose object takes no bait")
	}
}

func TestGitObject_Tree(t *testing.T) {
	entries := strings.Split(strings.TrimSuffix(object(t, treeName), "\n"), "\n")
	names := map[string]bool{}
	named := 0
	for i, entry := range entries {
		m := treeEntryShape.FindStringSubmatch(entry)
		require.NotNil(t, m, "an entry of a tree: %q", entry)
		require.True(t, isTree(m[1]), "%s names a commit where the tree lists a directory", m[1])
		require.False(t, names[m[2]], "the name %q twice in one tree", m[2])
		names[m[2]] = true
		if slices.Contains(objectDirs, m[2]) {
			require.Equal(t, i, named, "the directories of the vocabulary come first")
			require.Equal(t, child(treeName, true, named), m[1], "the child number %d of the tree", named)
			named++
		}
	}
	assert.GreaterOrEqual(t, named, childrenAtLeast)
	assert.LessOrEqual(t, named, childrenAtMost)

	// Every name the tree lists is a path of the labyrinth that serves a tree.
	for _, entry := range entries {
		object(t, treeEntryShape.FindStringSubmatch(entry)[1])
	}
}

func TestGitObject_Commit(t *testing.T) {
	lines := strings.Split(object(t, commitName), "\n")
	require.Equal(t, "tree "+child(commitName, true, 0), lines[0])
	require.Equal(t, "parent "+child(commitName, false, 1), lines[1])
	require.Regexp(t, personShape, lines[2])
	require.Regexp(t, personShape, lines[3])
	require.Empty(t, lines[4])
	require.True(t, strings.HasPrefix(lines[5], "    "), "the subject of the message stands indented: %q", lines[5])

	// Every commit the log in the message lists is a path of the labyrinth that serves a commit.
	commits := 0
	for _, line := range lines {
		m := logCommitShape.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		require.False(t, isTree(m[1]), "%s names a tree where the log lists a commit", m[1])
		object(t, m[1])
		commits++
	}
	assert.Positive(t, commits)
}

func TestGitObject_UnknownName(t *testing.T) {
	br := request("git_object", documentSizes[0], 0)
	br.Hash = strings.Repeat("a", hashHex-1) + "g"
	_, err := Generate(io.Discard, br)
	require.ErrorContains(t, err, "does not end in a hexadecimal digit")

	// No name asked: the generator draws one, and the object follows from it.
	br.Hash = ""
	kind, _ := inflate(t, generate(t, br))
	assert.Contains(t, []string{"tree", "commit"}, kind)
}
