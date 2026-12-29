// SPDX-License-Identifier: MIT

package language

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The sources of a test, as their public sources are shaped: names a line, some of them no
// word of lowercase letters; a licence; and an archive holding the list of English words among
// its other files.
const (
	first   = "Aaren\nAarika\nO'Neil\nMary-Jane\njo\n"
	middle  = "Ab\nAaren\nLíam\n"
	last    = "Aaberg\nAaren\nMcDonald\nAalst\n"
	licence = "Copyright (c) the author\nPermission is hereby granted...\n"
	words   = "aardvark\nA-1\nback\nback\n"
)

// archiveOf makes the archive of 12dicts of a text, with another file before the list.
func archiveOf(t *testing.T, words string) []byte {
	t.Helper()
	var raw bytes.Buffer
	writer := zip.NewWriter(&raw)
	for name, text := range map[string]string{"ReadMe.html": "<html></html>\n", englishList: words} {
		entry, err := writer.Create(name)
		require.NoError(t, err)
		_, err = io.WriteString(entry, text)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())
	return raw.Bytes()
}

// serve stands in for the public sources: the files of random-name and the archive of 12dicts,
// served from the test.
func serve(t *testing.T, words string) Sources {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/random-name/first-names.txt":
			_, _ = io.WriteString(w, first)
		case "/random-name/middle-names.txt":
			_, _ = io.WriteString(w, middle)
		case "/random-name/names.txt":
			_, _ = io.WriteString(w, last)
		case "/random-name/LICENSE":
			_, _ = io.WriteString(w, licence)
		case "/12dicts.zip":
			_, _ = w.Write(archiveOf(t, words))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)
	return Sources{RandomName: server.URL + "/random-name", TwelveDicts: server.URL + "/12dicts.zip"}
}

func TestWordsOf(t *testing.T) {
	assert.Equal(t, []string{"aaren", "aarika", "jo"}, wordsOf([]byte(first)), "lowered, a word of lowercase letters alone")
	assert.Equal(t, []string{"aaren", "aarika", "ab", "jo"}, wordsOf([]byte(first), []byte(middle)), "two files, sorted, each once")
	assert.Equal(t, []string{"b", "c"}, wordsOf([]byte("c\nb\r\nc\r\n")), "the marks of a line's end are left out, and each word once")
}

func TestWordsOfArchive(t *testing.T) {
	list, err := wordsOfArchive(archiveOf(t, words))
	require.NoError(t, err)
	assert.Equal(t, []string{"aardvark", "back"}, list)

	_, err = wordsOfArchive([]byte("<html>not an archive</html>"))
	require.ErrorContains(t, err, "the archive of 12dicts is not an archive")

	var other bytes.Buffer
	writer := zip.NewWriter(&other)
	entry, err := writer.Create("American/6of12.txt")
	require.NoError(t, err)
	_, _ = io.WriteString(entry, words)
	require.NoError(t, writer.Close())
	_, err = wordsOfArchive(other.Bytes())
	require.ErrorContains(t, err, "the archive of 12dicts holds no "+englishList)
}

// TestInstall reads that the lists set in a directory are the words of the sources — sorted,
// each once, a surname that is a given name left out of the surnames — with the licence as its
// author wrote it and a notice naming where they come from; that a directory that stands not
// is made and Load reads the lists back; and that a source which gives other words is named
// and nothing is written.
func TestInstall(t *testing.T) {
	english, given, family := []byte("aardvark\nback\n"), []byte("aaren\naarika\nab\njo\n"), []byte("aaberg\naalst\nmcdonald\n")
	pins(t, english, given, family)
	before := licenceSum
	t.Cleanup(func() { licenceSum = before })
	licenceSum = sumOf([]byte(licence))

	dir := t.TempDir()
	report, err := Install(context.Background(), dir, serve(t, words), http.DefaultClient)
	require.NoError(t, err)
	assert.Equal(t, Report{English: 2, Given: 4, Family: 3}, report)

	for name, text := range map[string]string{
		installed[0].file: string(english), installed[1].file: string(given), installed[2].file: string(family), licenceFile: licence,
	} {
		data, err := os.ReadFile(filepath.Join(dir, name)) //nolint:gosec // the path is the test's own
		require.NoError(t, err, name)
		assert.Equal(t, text, string(data), name)
	}
	notice, err := os.ReadFile(filepath.Join(dir, noticeFile)) //nolint:gosec // the path is the test's own
	require.NoError(t, err)
	assert.Contains(t, string(notice), "Alan Beale")
	assert.Contains(t, string(notice), "random-name")

	lists, report, err := Load(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{"aardvark", "back"}, lists.English)
	assert.Equal(t, []string{"aaren", "aarika", "ab", "jo"}, lists.Given)
	assert.Equal(t, []string{"aaberg", "aalst", "mcdonald"}, lists.Family, "a surname that is a given name is left out")
	assert.Equal(t, Report{English: 2, Given: 4, Family: 3}, report)

	// A directory that stands not is made: the operator names where the lists go.
	made := filepath.Join(t.TempDir(), "lists", "words")
	_, err = Install(context.Background(), made, serve(t, words), http.DefaultClient)
	require.NoError(t, err)
	_, _, err = Load(made)
	require.NoError(t, err)

	// A source that moved: other words than the ones measured.
	moved := t.TempDir()
	_, err = Install(context.Background(), moved, serve(t, "other\nwords\n"), http.DefaultClient)
	require.ErrorContains(t, err, installed[0].file+" made of the sources is not the list measured")
	entries, err := os.ReadDir(moved)
	require.NoError(t, err)
	assert.Empty(t, entries, "nothing is written")

	// A licence that is not the one measured.
	licenceSum = sumOf([]byte("another licence\n"))
	_, err = Install(context.Background(), t.TempDir(), serve(t, words), http.DefaultClient)
	require.ErrorContains(t, err, "the licence of random-name")
}
