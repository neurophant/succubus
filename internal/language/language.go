// SPDX-License-Identifier: MIT

// Package language takes the lists of English words and of names from their public sources
// and reads them back from where they are installed, beside the binary of the tarpit. No list
// stands in the repository or in the binary: the generator draws its words from a list where
// one is installed and builds them where none is.
package language

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// installed are the lists as they stand beside the binary: the file of each and the SHA-256 of
// its bytes — what Install writes of the sources it names, so that every installation holds
// the same words and the same seed gives the same document on every machine.
var installed = [...]struct{ file, sum string }{
	{file: "english-words.txt", sum: "c9aaf10280f7cbffbbd3e4989db18eadcef3c814b40d42b2e3788e2ad31cc209"},
	{file: "given-names.txt", sum: "c89f53d107ef221c87359de8918abf0ba8fd3d79316e116b8b03e0071d38db63"},
	{file: "family-names.txt", sum: "52bb3f31f4ffad3c3f40dc0f50335beca7ac6018e66db28ff0602e6c42b6e98b"},
}

// Lists are the words installed: an English word, a given name and a surname a line, each once,
// in lowercase letters. A list that is not installed is nil, and its words are built.
type Lists struct {
	English []string
	Given   []string
	Family  []string
}

// Report says of each list how many words stand installed; zero says its words are built.
type Report struct {
	English int
	Given   int
	Family  int
}

// Directory is where the lists are read when no directory is named: the one the binary stands in.
func Directory() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(self), nil
}

// Load reads the lists that stand installed in a directory. A list that is not there leaves
// its words to be built. A list that stands there must be the one Install writes — its bytes
// are pinned — and one that is not is an error: a run does not start on words nobody measured.
func Load(dir string) (Lists, Report, error) {
	var lists Lists
	for i, list := range []*[]string{&lists.English, &lists.Given, &lists.Family} {
		data, err := os.ReadFile(filepath.Join(dir, installed[i].file)) //nolint:gosec // the path is the operator's own
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return Lists{}, Report{}, err
		}
		if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != installed[i].sum {
			return Lists{}, Report{}, fmt.Errorf("%s in %s is not the list the installation writes: take the lists again with succubus language install", installed[i].file, dir)
		}
		*list = wordsIn(data)
	}
	return lists, Report{English: len(lists.English), Given: len(lists.Given), Family: len(lists.Family)}, nil
}

// wordsIn reads a list as it stands installed: a word a line.
func wordsIn(data []byte) []string {
	var words []string
	for line := range strings.Lines(string(data)) {
		if word := strings.TrimSuffix(line, "\n"); word != "" {
			words = append(words, word)
		}
	}
	return words
}
