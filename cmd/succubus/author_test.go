// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/prompt"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/skeleton"
	"github.com/neurophant/succubus/internal/walk"
	"github.com/neurophant/succubus/prompts"
	"github.com/neurophant/succubus/templates"
)

// executed runs the root command with the arguments given and returns what it wrote to its
// output.
func executed(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	cmd := newRootCommand()
	cmd.SetArgs(args)
	cmd.SetOut(&out)
	err := cmd.Execute()
	return out.String(), err
}

// written puts a file in a directory of the test and returns its path.
func written(t *testing.T, dir, name, text string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
	return path
}

// read returns the text of a file of the test.
func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec // the path is the test's own, under its temporary directory
	require.NoError(t, err)
	return string(data)
}

// one is a scenario of one state answering its identifier on the path of its identifier.
func one(id string) string { return oneOn(id, "/"+id) }

// oneOn is one, entered by the path given.
func oneOn(id, path string) string {
	return "id: " + id + "\n" +
		"name: \"The " + id + "\"\n" +
		"routes:\n" +
		"  - when: { path: " + path + " }\n" +
		"    goto: only\n" +
		"states:\n" +
		"  only:\n" +
		"    body: \"" + id + "\"\n"
}

// leader is a labyrinth of one deep state whose document carries a bait: the way on of a ring.
func leader(id, entry string) string {
	return "id: " + id + "\n" +
		"name: \"The " + id + "\"\n" +
		"routes:\n" +
		"  - when: { path: " + entry + " }\n" +
		"    goto: deep\n" +
		"states:\n" +
		"  deep:\n" +
		"    depth: 1\n" +
		"    headers: { Content-Type: \"text/plain; charset=utf-8\" }\n" +
		"    bloat: { kind: app_log, size_kb: 16, bait: \"the log of " + id + "\" }\n"
}

// slotted is a scenario a network left a slot in.
const slotted = `id: "left-[[service]]"
name: "A slot that stayed"
routes:
  - when: { path: /left }
    goto: only
states:
  only:
    body: "the service of [[service]]"
`

// limitsOfTheRelease bound the scenarios the way the release loads its own.
func limitsOfTheRelease() scenario.Limits {
	return scenario.Limits{MaxBloatKB: 64, MaxHoldMS: 5000, MaxBaitBytes: scenario.BaitMaxBytes}
}

// loads holds a scenario's bytes against the rules of the format, alone.
func loads(t *testing.T, name, text string) *scenario.Scenario {
	t.Helper()
	res, err := scenario.Check([]scenario.Source{{Name: name, Data: []byte(text)}}, limitsOfTheRelease())
	require.NoError(t, err)
	require.Len(t, res.Scenarios, 1)
	return res.Scenarios[0]
}

// Every run of TestNew is in a directory of its own, where no configuration and no file of
// the run before stand.
func TestNew(t *testing.T) {
	t.Run("the same seed writes the same file", func(t *testing.T) {
		t.Chdir(t.TempDir())
		out, err := executed(t, "new", "--template", "path-traversal", "--seed", "11", "--out", "a.yaml")
		require.NoError(t, err)
		assert.Equal(t, "wrote a.yaml\n", out, "a seed the command line states is not printed")
		_, err = executed(t, "new", "--template", "path-traversal", "--seed", "11", "--out", "b.yaml")
		require.NoError(t, err)
		assert.Equal(t, read(t, "a.yaml"), read(t, "b.yaml"))
		text := read(t, "a.yaml")
		assert.NotContains(t, text, "[[")
		sc := loads(t, "a.yaml", text)
		assert.Regexp(t, `^[a-z]+-traversal$`, sc.ID)
		assert.Len(t, sc.States, 4)
	})

	t.Run("a seed not stated is drawn, and printed", func(t *testing.T) {
		t.Chdir(t.TempDir())
		first, err := executed(t, "new", "--template", "path-traversal", "--out", "a.yaml")
		require.NoError(t, err)
		assert.Regexp(t, `(?s)^seed \d{1,20}\nwrote a\.yaml\n$`, first)
		second, err := executed(t, "new", "--template", "path-traversal", "--out", "b.yaml")
		require.NoError(t, err)
		assert.NotEqual(t, first, second, "two draws print two seeds")
	})

	t.Run("a file is named after the identifier by default", func(t *testing.T) {
		t.Chdir(t.TempDir())
		out, err := executed(t, "new", "--template", "idor-api", "--id", "idor-api", "--seed", "5")
		require.NoError(t, err)
		assert.Equal(t, "wrote idor-api.yaml\n", out)
		sc := loads(t, "idor-api.yaml", read(t, "idor-api.yaml"))
		assert.Equal(t, "idor-api", sc.ID)
		assert.Len(t, sc.Routes, 4)
	})

	t.Run("a slot set on the command line wins over the draw", func(t *testing.T) {
		t.Chdir(t.TempDir())
		_, err := executed(t, "new", "--template", "path-traversal", "--seed", "1", "--set", "service=archive", "--out", "a.yaml")
		require.NoError(t, err)
		_, err = executed(t, "new", "--template", "path-traversal", "--seed", "2", "--set", "service=archive", "--out", "b.yaml")
		require.NoError(t, err)
		assert.Equal(t, "archive-traversal", loads(t, "a.yaml", read(t, "a.yaml")).ID)
		assert.Equal(t, "archive-traversal", loads(t, "b.yaml", read(t, "b.yaml")).ID)
	})

	t.Run("a file that stands is not written over", func(t *testing.T) {
		t.Chdir(t.TempDir())
		dir := t.TempDir()
		path := written(t, dir, "a.yaml", "the hand of the author")
		_, err := executed(t, "new", "--template", "path-traversal", "--out", path)
		require.Error(t, err)
		assert.ErrorContains(t, err, "stands")
		assert.Equal(t, "the hand of the author", read(t, path))
	})

	t.Run("a slot the skeleton does not carry is refused, and nothing is written", func(t *testing.T) {
		t.Chdir(t.TempDir())
		_, err := executed(t, "new", "--template", "actuator", "--set", "nope=1", "--out", "a.yaml")
		require.Error(t, err)
		assert.ErrorContains(t, err, `slot "nope" is not one of the skeleton actuator: its slots are api, service`)
		_, err = os.Stat("a.yaml")
		require.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("every skeleton writes a labyrinth whose baits its own routes take", func(t *testing.T) {
		t.Chdir(t.TempDir())
		skeletons, err := skeleton.Load(templates.FS())
		require.NoError(t, err)
		for _, template := range skeletons {
			file := template.ID + ".yaml"
			_, err := executed(t, "new", "--template", template.ID, "--seed", "7", "--out", file)
			require.NoError(t, err, template.ID)
			res, err := scenario.Check([]scenario.Source{{Name: file, Data: []byte(read(t, file))}},
				scenario.Limits{MaxBloatKB: 64, MaxHoldMS: 5000, MaxBaitBytes: scenario.BaitMaxBytes, AllowRaw: true})
			require.NoError(t, err, template.ID)
			require.Len(t, res.Scenarios, 1, template.ID)
			// A labyrinth written by new stands alone before it joins a set: alone, every path its
			// baits name is one of its own routes — the walk reads the baits off the mirror, though
			// nothing answers.
			report := walk.Walk(res.Scenarios, func(walk.Ask) walk.Answer { return walk.Answer{} },
				walk.Options{Budget: 1, Moment: "0"})
			assert.Empty(t, report.Broken, "%s: the baits name paths no route of the labyrinth takes", template.ID)
		}
	})

	t.Run("no skeleton of that name", func(t *testing.T) {
		t.Chdir(t.TempDir())
		_, err := executed(t, "new", "--template", "nope")
		require.Error(t, err)
		assert.ErrorContains(t, err, `no skeleton of the binary is named "nope"; the skeletons are actuator, cms-sqli, env-leak, idor-api, path-traversal, rest-sqli, ws-chat, xss-search`)
	})
}

func TestInstall(t *testing.T) {
	// A directory with one scenario, and the candidates beside it.
	dir := t.TempDir()
	set := filepath.Join(dir, "set")
	require.NoError(t, os.Mkdir(set, 0o700))
	written(t, set, "first.yaml", one("first"))
	second := written(t, dir, "second.yaml", one("second"))

	t.Run("a scenario that loads with the directory is copied", func(t *testing.T) {
		out, err := executed(t, "install", second, "--scenarios", set)
		require.NoError(t, err)
		assert.Equal(t, read(t, second), read(t, filepath.Join(set, "second.yaml")))
		assert.Contains(t, out, "installed "+filepath.Join(set, "second.yaml")+" (2 scenarios in the set)\n")
		assert.Contains(t, out, "kill -HUP <pid>")
		res, err := scenario.Load(set, limitsOfTheRelease())
		require.NoError(t, err)
		assert.Len(t, res.Scenarios, 2)
	})

	t.Run("an identifier the directory carries refuses it, and nothing is copied", func(t *testing.T) {
		again := written(t, dir, "again.yaml", one("first"))
		out, err := executed(t, "install", again, "--scenarios", set)
		require.Error(t, err)
		assert.ErrorContains(t, err, "nothing is copied")
		assert.ErrorContains(t, err, "E1: first: id \"first\" is already used by another file")
		assert.Empty(t, out)
		_, err = os.Stat(filepath.Join(set, "again.yaml"))
		require.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("a slot that stayed refuses it, and nothing is copied", func(t *testing.T) {
		left := written(t, dir, "left.yaml", slotted)
		_, err := executed(t, "install", left, "--scenarios", set)
		require.Error(t, err)
		assert.ErrorContains(t, err, "left.yaml:8: E16:")
		_, err = os.Stat(filepath.Join(set, "left.yaml"))
		require.ErrorIs(t, err, os.ErrNotExist)
	})

	t.Run("a path another scenario routes is reported, and the scenario is copied", func(t *testing.T) {
		shared := written(t, dir, "shared.yaml", oneOn("third", "/first"))
		out, err := executed(t, "install", shared, "--scenarios", set)
		require.NoError(t, err)
		assert.Contains(t, out, "W2: third: path \"/first\" is also routed by another scenario")
		assert.Equal(t, read(t, shared), read(t, filepath.Join(set, "shared.yaml")))
	})

	t.Run("a file of that name that stands is not written over", func(t *testing.T) {
		path := filepath.Join(set, "first.yaml")
		named := written(t, dir, "first.yaml", one("fourth"))
		_, err := executed(t, "install", named, "--scenarios", set)
		require.Error(t, err)
		assert.ErrorContains(t, err, path+" stands")
		assert.Equal(t, one("first"), read(t, path))
	})

	t.Run("a file already in the directory stands as it is", func(t *testing.T) {
		out, err := executed(t, "install", filepath.Join(set, "second.yaml"), "--scenarios", set)
		require.NoError(t, err)
		assert.Contains(t, out, filepath.Join(set, "second.yaml")+" already stands in "+set)
	})
}

func TestChain_Command(t *testing.T) {
	dir := t.TempDir()
	a := written(t, dir, "one.yaml", leader("one", "/a"))
	b := written(t, dir, "two.yaml", leader("two", "/b"))
	c := written(t, dir, "three.yaml", leader("three", "/c"))
	ring := filepath.Join(dir, "ring")

	t.Run("the ring is written and named", func(t *testing.T) {
		out, err := executed(t, "chain", a, b, c, "--out", ring)
		require.NoError(t, err)
		assert.Equal(t, strings.Join([]string{
			"one: the bait of deep names /b, the entrance of two",
			"two: the bait of deep names /c, the entrance of three",
			"three: the bait of deep names /a, the entrance of one",
			"the ring of 3 labyrinths is written to " + ring,
			"",
		}, "\n"), out)
		for name, way := range map[string]string{"one.yaml": "/b", "two.yaml": "/c", "three.yaml": "/a"} {
			sc := loads(t, name, read(t, filepath.Join(ring, name)))
			assert.Equal(t, "the log of "+strings.TrimSuffix(name, ".yaml")+"; next: "+way, sc.States["deep"].Bloat.Bait)
		}
		// The files named stay as they were.
		assert.Equal(t, leader("one", "/a"), read(t, a))
	})

	t.Run("a file that stands in the directory keeps the whole ring from being written", func(t *testing.T) {
		other := filepath.Join(dir, "other")
		require.NoError(t, os.Mkdir(other, 0o700))
		written(t, other, "two.yaml", "kept by hand")
		_, err := executed(t, "chain", a, b, c, "--out", other)
		require.Error(t, err)
		assert.ErrorContains(t, err, "nothing is written")
		assert.ErrorContains(t, err, filepath.Join(other, "two.yaml")+" stands")
		kept, err := os.ReadDir(other)
		require.NoError(t, err)
		require.Len(t, kept, 1, "nothing was written beside the file that stood")
		assert.Equal(t, "two.yaml", kept[0].Name())
	})

	t.Run("the directory is named", func(t *testing.T) {
		_, err := executed(t, "chain", a)
		require.Error(t, err)
		assert.ErrorContains(t, err, "--out names the directory")
	})
}

func TestPrompt_Command(t *testing.T) {
	out, err := executed(t, "prompt", "new-labyrinth", "--template", "path-traversal")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(out, "# Write a labyrinth for Succubus\n"), out)
	assert.Contains(t, out, "skeleton:\n  id: path-traversal\n")
	assert.Contains(t, out, `id: "[[service]]-traversal"`)

	// Without the name of the instruction, a skeleton names it.
	unnamed, err := executed(t, "prompt", "--template", "path-traversal")
	require.NoError(t, err)
	assert.Equal(t, out, unnamed)

	_, err = executed(t, "prompt", "new-labyrinth")
	require.Error(t, err)
	assert.ErrorContains(t, err, "the instruction new-labyrinth carries a skeleton: name one with --template")

	// Without the name of an instruction, the refusal names every instruction of the binary.
	const refusal = "name an instruction of the binary: cve, double, install, new-labyrinth, protect"
	_, err = executed(t, "prompt")
	require.Error(t, err)
	assert.ErrorContains(t, err, refusal)

	_, err = executed(t, "prompt", "nowhere")
	require.Error(t, err)
	assert.ErrorContains(t, err, refusal)

	// The instruction of a double stands on a capture: the command double writes it.
	_, err = executed(t, "prompt", "double")
	require.Error(t, err)
	assert.ErrorContains(t, err, "the instruction double stands on a capture, and the command double writes it beside the draft")

	// The instruction of protection prints as it is assembled over the files of the binary, and
	// the skill of the repository carries it below its front matter: --skill prints that whole.
	out, err = executed(t, "prompt", "protect")
	require.NoError(t, err)
	printed, err := prompt.Instruction(prompts.FS(), "protect", nil)
	require.NoError(t, err)
	assert.Equal(t, printed, out)
	const matter = "---\nname: succubus-operator\n"
	require.True(t, strings.HasPrefix(printed, "# Protect a site with Succubus\n"), printed)

	// Every command the instruction names is a command of the binary.
	known := map[string]bool{}
	for _, command := range newRootCommand().Commands() {
		known[command.Name()] = true
	}
	named := regexp.MustCompile("`succubus ([a-z][a-z-]*)").FindAllStringSubmatch(printed, -1)
	require.NotEmpty(t, named)
	for _, command := range named {
		assert.True(t, known[command[1]], "the instruction names succubus %s", command[1])
	}
	skill, err := executed(t, "prompt", "protect", "--skill")
	require.NoError(t, err)
	onDisk, err := os.ReadFile(filepath.Join("..", "..", "skills", "succubus-operator", "SKILL.md")) //nolint:gosec // the path is the test's own, in the repository
	require.NoError(t, err)
	assert.Equal(t, string(onDisk), skill)
	front := skill[:strings.Index(skill, "\n---\n\n")+len("\n---\n\n")]
	assert.True(t, strings.HasPrefix(front, matter), front)
	assert.Equal(t, printed, skill[len(front):])

	// --skill names the instruction protect where no name stands, and stands with no other.
	unnamed, err = executed(t, "prompt", "--skill")
	require.NoError(t, err)
	assert.Equal(t, skill, unnamed)
	_, err = executed(t, "prompt", "install", "--skill")
	require.Error(t, err)
	assert.ErrorContains(t, err, "--skill prints the file of the skill of the operator's agent: it stands with the instruction protect alone")

	// The instruction of installation prints on its own.
	out, err = executed(t, "prompt", "install")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(out, "# Install Succubus\n"), out)
	assert.Contains(t, out, "succubus prompt protect")
}
