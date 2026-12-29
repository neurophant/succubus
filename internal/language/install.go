// SPDX-License-Identifier: MIT

package language

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Sources are where Install reads the lists: the files of random-name at the commit they were
// measured at, and the archive of the 12dicts lists at its release.
type Sources struct {
	RandomName  string
	TwelveDicts string
}

// sources are the public sources the installed lists were measured from: random-name, a
// repository under the licence of MIT, for the names; release 6.0.2 of the 12dicts lists of
// Alan Beale, released by him to the public domain, for the English words.
var sources = Sources{
	RandomName:  "https://raw.githubusercontent.com/dominictarr/random-name/468ae50d63f1d1ecb417d1b119748df9191431e7",
	TwelveDicts: "https://downloads.sourceforge.net/project/wordlist/12Dicts/6.0/12dicts-6.0.2.zip",
}

// The licence of random-name stands beside the lists as its author wrote it.
const licenceFile = "LICENSE.random-name"

// licenceSum is the SHA-256 of the licence of random-name at the commit.
var licenceSum = "6d11f0c1826a10e8343e091e4b707ab02e33b9176154e6c15e8900274706c0d9"

// englishList is the list of the 12dicts archive the English words are taken from: the words
// that stand in at least two of the twelve dictionaries, in lowercase letters.
const englishList = "American/2of12.txt"

// shape is a word of a source once lowered: lowercase letters and nothing else.
var shape = regexp.MustCompile(`^[a-z]+$`)

// noticeFile is where Install says where the lists come from.
const noticeFile = "NOTICE"

// Public names the public sources the lists are taken from.
func Public() Sources { return sources }

// Install takes the lists from their public sources and sets them in the directory: the three
// lists, the licence of random-name as its author wrote it, and a notice of where the lists
// come from. The directory is made where it stands not. What is written is what Load pins: a
// source that moved is named, and nothing is written.
func Install(ctx context.Context, dir string, from Sources, client *http.Client) (Report, error) {
	take := func(url string) ([]byte, error) {
		data, err := fetch(ctx, client, url)
		if err != nil {
			return nil, fmt.Errorf("the source %s: %w", url, err)
		}
		return data, nil
	}
	first, err := take(from.RandomName + "/first-names.txt")
	if err != nil {
		return Report{}, err
	}
	middle, err := take(from.RandomName + "/middle-names.txt")
	if err != nil {
		return Report{}, err
	}
	last, err := take(from.RandomName + "/names.txt")
	if err != nil {
		return Report{}, err
	}
	licence, err := take(from.RandomName + "/LICENSE")
	if err != nil {
		return Report{}, err
	}
	if sum := sha256.Sum256(licence); hex.EncodeToString(sum[:]) != licenceSum {
		return Report{}, fmt.Errorf("the licence of random-name at %s is not the one measured: nothing is written", from.RandomName)
	}
	archive, err := take(from.TwelveDicts)
	if err != nil {
		return Report{}, err
	}
	english, err := wordsOfArchive(archive)
	if err != nil {
		return Report{}, err
	}

	given := wordsOf(first, middle)
	family := slices.DeleteFunc(wordsOf(last), func(surname string) bool {
		_, also := slices.BinarySearch(given, surname)
		return also
	})
	files := []struct {
		name string
		data []byte
	}{
		{installed[0].file, textOf(english)},
		{installed[1].file, textOf(given)},
		{installed[2].file, textOf(family)},
		{licenceFile, licence},
		{noticeFile, []byte(notice(from))},
	}
	for i, list := range files[:len(installed)] {
		if sum := sha256.Sum256(list.data); hex.EncodeToString(sum[:]) != installed[i].sum {
			return Report{}, fmt.Errorf("%s made of the sources is not the list measured: a source moved; nothing is written", list.name)
		}
	}
	// The directory is made where it stands not: the operator names where the lists go, and
	// every run of the tarpit enters it — readable and enterable by all, as the files are.
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // the directory is entered by every run of the tarpit, as the files in it are read
		return Report{}, err
	}
	for _, list := range files {
		if err := write(filepath.Join(dir, list.name), list.data); err != nil {
			return Report{}, err
		}
	}
	return Report{English: len(english), Given: len(given), Family: len(family)}, nil
}

// fetch reads a source whole.
func fetch(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("answered %s", response.Status)
	}
	return io.ReadAll(response.Body)
}

// wordsOfArchive reads the list of the English words out of the archive of the 12dicts lists.
func wordsOfArchive(archive []byte) ([]string, error) {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("the archive of 12dicts is not an archive: %w", err)
	}
	for _, entry := range reader.File {
		if entry.Name == englishList {
			body, err := entry.Open()
			if err != nil {
				return nil, err
			}
			defer func() { _ = body.Close() }()
			data, err := io.ReadAll(body)
			if err != nil {
				return nil, err
			}
			return wordsOf(data), nil
		}
	}
	return nil, fmt.Errorf("the archive of 12dicts holds no %s", englishList)
}

// wordsOf reads the words of the texts of the sources, a word a line: kept when a line is
// lowercase letters once lowered, sorted and each once.
func wordsOf(texts ...[]byte) []string {
	var words []string
	for _, text := range texts {
		for line := range strings.Lines(string(text)) {
			if word := strings.ToLower(strings.TrimSpace(line)); shape.MatchString(word) {
				words = append(words, word)
			}
		}
	}
	slices.Sort(words)
	return slices.Compact(words)
}

// textOf writes a list as it stands installed: a word a line.
func textOf(words []string) []byte {
	var text strings.Builder
	for _, word := range words {
		text.WriteString(word)
		text.WriteByte('\n')
	}
	return []byte(text.String())
}

// notice says where the lists come from, in the words of the tarpit.
func notice(from Sources) string {
	return "The lists beside this notice were set by succubus language install.\n\n" +
		installed[0].file + " holds the words of " + englishList + " of release 6.0.2 of the 12dicts\n" +
		"lists, compiled by Alan Beale and released by him to the public domain; he asks that\n" +
		"their use be acknowledged, and this line is it. The archive was read at " + from.TwelveDicts + ".\n\n" +
		installed[1].file + " holds the given names of first-names.txt and of middle-names.txt, and\n" +
		installed[2].file + " the surnames of names.txt, of random-name by Dominic Tarr, under the\n" +
		"licence that stands in " + licenceFile + " as the author wrote it. The files were read at\n" +
		from.RandomName + ".\n"
}

// write sets a file in its place whole: written beside and renamed, so that a run never reads
// half of it.
func write(path string, data []byte) (err error) {
	temp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(temp.Name())
		}
	}()
	if _, err = temp.Write(data); err != nil {
		_ = temp.Close()
		return err
	}
	if err = temp.Close(); err != nil {
		return err
	}
	if err = os.Chmod(temp.Name(), 0o644); err != nil { //nolint:gosec // the lists are read by every run of the tarpit
		return err
	}
	return os.Rename(temp.Name(), path) //nolint:gosec // the path is the operator's own
}
