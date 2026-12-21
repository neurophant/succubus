// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	"github.com/neurophant/succubus/internal/scenario"
)

// fixture is the directory of the capture of the tests of the command double and of the
// values of it, one a line.
var fixture = filepath.Join("..", "..", "internal", "double", "testdata")

// slotRe finds a slot in a draft.
var slotRe = regexp.MustCompile(`\[\[([^\]]+)\]\]`)

// values returns the values of the fixture capture, one a line in the file beside it.
func values(t *testing.T) []string {
	t.Helper()
	var list []string
	require.NoError(t, yaml.Unmarshal([]byte(read(t, filepath.Join(fixture, "values.yaml"))), &list))
	return list
}

// carried returns the first value of the capture a text carries, and nothing when it carries
// none. A word is looked for as it is written; a number as a whole number, with no digit at
// its side — the digits inside a larger number are not it: the format of a scenario names the
// private ranges of the Internet, and one of them begins with the digits of a value of the
// fixture.
func carried(text string, values []string) string {
	for _, value := range values {
		if _, err := strconv.Atoi(value); err == nil {
			if regexp.MustCompile(`(^|\D)` + value + `(\D|$)`).MatchString(text) {
				return value
			}
			continue
		}
		if strings.Contains(text, value) {
			return value
		}
	}
	return ""
}

// TestDouble_FromHAR is the proof of the command on the fixture capture: no value of the
// capture stands in the draft or in the instruction — the test looks for each — the slots
// stand and the flag of the double with them.
func TestDouble_FromHAR(t *testing.T) {
	dir := t.TempDir()
	draft := filepath.Join(dir, "shop-double.yaml")
	instruction := filepath.Join(dir, "SHOP-DOUBLE.md")
	out, err := executed(t, "double", "--from", filepath.Join(fixture, "capture.har"), "--id", "shop-double",
		"--out", draft, "--prompt", instruction)
	require.NoError(t, err)

	text, taught := read(t, draft), read(t, instruction)
	slots := scenario.UnfilledSlots(text)
	require.NotEmpty(t, slots)
	assert.Equal(t, []string{
		"the service doubled is the host shop.example.internal",
		"wrote " + draft + " (9 routes, " + counted(len(slots), "slot", "slots") + ")",
		"wrote " + instruction,
		"next: give the instruction and the draft to a model of yours, and it fills the slots; then: succubus install " + draft + " --scenarios <dir>",
	}, strings.Split(strings.TrimSuffix(out, "\n"), "\n"))

	// Not one value of the capture stands in the draft or in the instruction: the test looks
	// for each. The flag of a double stands on the draft.
	list := values(t)
	for _, written := range []string{text, taught} {
		assert.Empty(t, carried(written, list), "a value of the capture stands in a file the command wrote")
	}
	assert.Contains(t, text, "tripwire: true\n")
	assert.Contains(t, taught, "# Write the double of a service for Succubus\n")
	assert.Contains(t, taught, "The draft: `"+draft+"`")
	assert.Contains(t, taught, "routes: 9. Entries of the capture that went to other hosts, left out: 1.\nGET / — 200 text/html; charset=utf-8\n")

	// A file that stands is never written over, and when one of the two stands neither is
	// written: the instruction named beside a standing draft is not made.
	_, err = executed(t, "double", "--from", filepath.Join(fixture, "capture.har"), "--id", "shop-double",
		"--out", draft, "--prompt", filepath.Join(dir, "ANOTHER.md"))
	require.Error(t, err)
	assert.ErrorContains(t, err, draft+" stands: name another file, or remove it")
	assert.NoFileExists(t, filepath.Join(dir, "ANOTHER.md"))

	// The host named wins over the host asked the most.
	out, err = executed(t, "double", "--from", filepath.Join(fixture, "capture.har"), "--id", "cdn-double", "--host", "cdn.example.internal",
		"--out", filepath.Join(dir, "cdn-double.yaml"), "--prompt", filepath.Join(dir, "CDN-DOUBLE.md"))
	require.NoError(t, err)
	assert.Contains(t, out, "the service doubled is the host cdn.example.internal\n")
	assert.Contains(t, read(t, filepath.Join(dir, "cdn-double.yaml")), "path: /track.js")
	assert.Contains(t, read(t, filepath.Join(dir, "CDN-DOUBLE.md")), "routes: 1. Entries of the capture that went to other hosts, left out: 12.\nGET /track.js")
}

// A draft with a slot standing is refused by install; with every slot filled by the test it
// passes the check of install and takes its place in the set as a double.
func TestDouble_Install(t *testing.T) {
	dir := t.TempDir()
	set := filepath.Join(dir, "set")
	require.NoError(t, os.Mkdir(set, 0o700))
	draft := filepath.Join(dir, "shop-double.yaml")
	_, err := executed(t, "double", "--from", filepath.Join(fixture, "capture.har"), "--id", "shop-double",
		"--out", draft, "--prompt", filepath.Join(dir, "SHOP-DOUBLE.md"))
	require.NoError(t, err)

	_, err = executed(t, "install", draft, "--scenarios", set)
	require.Error(t, err)
	assert.ErrorContains(t, err, "nothing is copied")
	assert.ErrorContains(t, err, "E16: shop-double: slot [[name]] is not filled")

	// Every slot filled with a fake of its kind: a number where a number stood, a word elsewhere.
	numbers := map[string]bool{"order_total": true, "order_items_qty": true, "order_items_amount": true, "quota": true, "expires_in": true, "page": true}
	filled := slotRe.ReplaceAllStringFunc(read(t, draft), func(slot string) string {
		if name := slot[2 : len(slot)-2]; numbers[name] {
			return "1"
		}
		return "fake"
	})
	labyrinth := written(t, dir, "labyrinth.yaml", filled)
	out, err := executed(t, "install", labyrinth, "--scenarios", set)
	require.NoError(t, err, out)
	assert.Contains(t, out, "installed "+filepath.Join(set, "labyrinth.yaml")+" (one scenario in the set)")

	res, err := scenario.Load(set, scenario.Limits{MaxBloatKB: 64, MaxHoldMS: 5000, MaxBaitBytes: 320})
	require.NoError(t, err)
	require.Len(t, res.Scenarios, 1)
	assert.True(t, res.Scenarios[0].Tripwire, "the labyrinth placed is a double")
	assert.Len(t, res.Scenarios[0].Routes, 9)
}

func TestDouble_Command_Refused(t *testing.T) {
	dir := t.TempDir()
	draft := filepath.Join(dir, "draft.yaml")
	taught := filepath.Join(dir, "INSTRUCTION.md")
	capture := filepath.Join(fixture, "capture.har")
	for _, args := range [][]string{
		{"double"},
		{"double", "--from", capture},
		{"double", "--from", capture, "--id", "Shop_Double", "--out", draft, "--prompt", taught},
		{"double", "--from", capture, "--id", "shop-double", "--out", draft},
		{"double", "--from", capture, "--id", "shop-double", "--out", draft, "--prompt", taught, "--host", "nowhere.example.internal"},
		{"double", "--from", filepath.Join(dir, "nowhere.har"), "--id", "shop-double", "--out", draft, "--prompt", taught},
		{"double", "--from", filepath.Join(fixture, "values.yaml"), "--id", "shop-double", "--out", draft, "--prompt", taught},
	} {
		_, err := executed(t, args...)
		require.Error(t, err, strings.Join(args, " "))
	}
	assert.NoFileExists(t, draft, "nothing is written when the command refuses")
	assert.NoFileExists(t, taught)
}
