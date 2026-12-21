// SPDX-License-Identifier: MIT

package scenario

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testLimits bound the fixtures the way a configuration would.
var testLimits = Limits{MaxBloatKB: 64, MaxHoldMS: 5000, MaxBaitBytes: 320}

func load(t *testing.T, dir string, limits Limits) (*Result, error) {
	t.Helper()
	return Load(dir, limits)
}

func TestLoad_Reference(t *testing.T) {
	res, err := load(t, filepath.Join("..", "..", "scenarios"), Limits{MaxBloatKB: 512, MaxHoldMS: 5000, MaxBaitBytes: 320})
	require.NoError(t, err)

	// The raw reflection of the labyrinth of search is the one warning of the release, once
	// for every state that carries it.
	var raw int
	for _, sc := range res.Scenarios {
		for _, state := range sc.States {
			if state.Reflect != "" {
				raw++
			}
		}
	}
	require.NotEmpty(t, res.Warnings)
	for _, warning := range res.Warnings {
		assert.Equal(t, "W5", warning.Rule, warning.String())
	}
	assert.Len(t, res.Warnings, raw)
	// The findings of a file stand in the order of their lines, whatever order the walk over
	// the states had.
	assert.True(t, slices.IsSortedFunc(res.Warnings, func(a, b *Issue) int { return cmp.Compare(a.Line, b.Line) }),
		"the warnings stand in the order of their lines: %v", res.Warnings)

	var maze *Scenario
	for _, sc := range res.Scenarios {
		if sc.ID == "api-sqli-maze" {
			maze = sc
		}
	}
	require.NotNil(t, maze, "the reference scenario stands in the scenarios directory")
	assert.Len(t, maze.Routes, 7)
	require.Len(t, maze.States, 9)

	for id, depth := range map[string]int{
		"s0_ok": 0, "s1_syntax_error": 1, "s2_dump": 2, "s3_debug_forbidden": 3,
		"s3_logs": 4, "s4_debug_ok": 4, "s4_config": 5, "s5_s3": 6, "s6_download": 7,
	} {
		assert.Equal(t, depth, maze.States[id].Depth, "depth of %s", id)
	}
	assert.Equal(t, 7, maze.MaxDepth())
	assert.Equal(t, 200, maze.States["s3_logs"].Status, "a state that gives no status answers 200")
	assert.Equal(t, 403, maze.States["s3_debug_forbidden"].Status)

	// The hottest payload has a route of its own ahead of the path it is sent to, in the
	// string form; the path follows in the form of a matcher.
	hottest := maze.Routes[0].When
	assert.NotEmpty(t, hottest.Surface, "the first route is the hex literal a request carries")
	require.NotNil(t, hottest.surfaceRe, "the string form of a when is compiled")
	first := maze.Routes[1].When
	require.NotNil(t, first.M)
	assert.NotNil(t, first.M.pathRe, "the regular expressions of a loaded scenario are compiled")

	step := maze.States["s0_ok"].Next[0].When
	require.NotNil(t, step)
	assert.NotNil(t, step.surfaceRe, "the string form of a when is compiled")
}

func TestLoad_Errors(t *testing.T) {
	cases := []struct {
		fixture string
		rule    string
	}{
		{"e1", "E1"}, {"e2", "E2"}, {"e3", "E3"}, {"e4", "E4"}, {"e5", "E5"}, {"e6", "E6"},
		{"e7", "E7"}, {"e8", "E8"}, {"e9", "E9"}, {"e10", "E10"}, {"e11", "E11"}, {"e12", "E12"},
		{"e13", "E13"}, {"e14", "E14"}, {"e15", "E15"}, {"e16", "E16"}, {"e17", "E17"}, {"e18", "E18"}, {"e19", "E19"}, {"field", "field"}, {"dup", "E1"},
	}
	for _, tc := range cases {
		t.Run(tc.rule+" in "+tc.fixture, func(t *testing.T) {
			_, err := load(t, filepath.Join("testdata", "bad", tc.fixture), testLimits)
			require.Error(t, err)
			assert.ErrorContains(t, err, ": "+tc.rule+": ")
			assert.Regexp(t, `\w+\.yaml:\d+: `+tc.rule+`: `, err.Error())
		})
	}
}

func TestLoad_Errors_AreAggregated(t *testing.T) {
	_, err := load(t, filepath.Join("testdata", "bad", "dup"), testLimits)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "is already used by another file")
}

func TestLoad_Warnings(t *testing.T) {
	cases := []struct{ fixture, rule string }{
		{"w1", "W1"}, {"w2", "W2"}, {"w3", "W3"}, {"w4", "W4"}, {"w5", "W5"},
	}
	for _, tc := range cases {
		t.Run(tc.rule, func(t *testing.T) {
			res, err := load(t, filepath.Join("testdata", "warn", tc.fixture), testLimits)
			require.NoError(t, err, "a warning never keeps a set from loading")
			require.NotEmpty(t, res.Warnings)
			var found bool
			for _, issue := range res.Warnings {
				if issue.Rule == tc.rule {
					found = true
					assert.Regexp(t, `\w+\.yaml:\d+: `+tc.rule+`: `, issue.String())
				}
			}
			assert.True(t, found, "the warning %s is made", tc.rule)
		})
	}
}

// reflected is a scenario of one state, which each case of TestLoad_Reflect completes.
const reflected = `id: fixture
name: fixture
routes:
  - when: { path: /a }
    goto: s0
states:
  s0:
`

func TestLoad_Reflect(t *testing.T) {
	cases := []struct {
		name    string
		state   string
		refused string // the finding after its rule and its place; empty when the set loads
	}{
		{name: "html", state: "    headers: { Content-Type: \"text/html; charset=utf-8\" }\n    reflect: raw\n    body: \"<p>{{payload}}</p>\"\n"},
		{name: "plain text", state: "    reflect: raw\n    body: \"{{payload}}\"\n"},
		{name: "a vendor type of JSON", state: "    headers: { Content-Type: \"application/vnd.api+json\" }\n    reflect: raw\n    body: \"{}\"\n", refused: "a JSON answer takes no reflect"},
		{name: "the name of the header in lower case", state: "    headers: { content-type: \"application/json\" }\n    reflect: raw\n    body: \"{}\"\n", refused: "a JSON answer takes no reflect"},
		{name: "another value", state: "    reflect: html\n    body: \"ok\"\n", refused: `reflect is raw alone, not "html"`},
		{name: "a number", state: "    reflect: 1\n    body: \"ok\"\n", refused: `reflect is raw alone, not "1"`},
		{name: "a generated document", state: "    reflect: raw\n    bloat: { kind: app_log, size_kb: 16 }\n", refused: "a generated document takes no reflect"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "scenario.yaml"), []byte(reflected+tc.state), 0o600))
			res, err := load(t, dir, testLimits)
			if tc.refused != "" {
				require.Error(t, err)
				assert.ErrorContains(t, err, "E18: fixture: state s0: "+tc.refused)
				return
			}
			require.NoError(t, err)
			require.Len(t, res.Scenarios, 1)
			assert.Equal(t, Raw, res.Scenarios[0].States["s0"].Reflect)
			require.Len(t, res.Warnings, 1, "the warning stands on the state that reflects")
			assert.Equal(t, "W5", res.Warnings[0].Rule)
		})
	}
}

func TestLoad_UnknownLimitIsNamed(t *testing.T) {
	res, err := load(t, filepath.Join("testdata", "warn", "w1"), Limits{})
	require.NoError(t, err)
	assert.Equal(t, []string{"E7", "E10", "E12", "E19"}, res.Unbounded)
}

func TestDepth(t *testing.T) {
	const scenario = `id: depth
name: depth
routes:
  - when: { path: /a }
    goto: a
states:
  a:
    body: "a"
    next:
      - when: 'x'
        goto: b
  b:
    body: "b"
    next:
      - when: 'y'
        goto: c
      - goto: d
  c:
    body: "c"
    depth: 9
  d:
    body: "d"
`
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "scenario.yaml"), []byte(scenario), 0o600))
	res, err := load(t, dir, testLimits)
	require.NoError(t, err)
	require.Len(t, res.Scenarios, 1)
	states := res.Scenarios[0].States

	assert.Equal(t, 0, states["a"].Depth, "a route target has depth zero")
	assert.Equal(t, 1, states["b"].Depth, "one transition from the target")
	assert.Equal(t, 2, states["d"].Depth, "the fewest transitions win")
	assert.Equal(t, 9, states["c"].Depth, "a given depth stands")

	var shallow bool
	for _, issue := range res.Warnings {
		if issue.Rule == "W4" {
			shallow = true
		}
	}
	assert.False(t, shallow, "a given depth above the depth it is led from is no warning")

	t.Run("a given depth below the depth it is led from is warned of", func(t *testing.T) {
		lowered := strings.Replace(scenario, "depth: 9", "depth: 0", 1)
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "scenario.yaml"), []byte(lowered), 0o600))
		res, err := load(t, dir, testLimits)
		require.NoError(t, err)
		var shallow bool
		for _, issue := range res.Warnings {
			shallow = shallow || issue.Rule == "W4"
		}
		assert.True(t, shallow)
	})
}

func TestLoad_TwoDocumentsInOneFile(t *testing.T) {
	const two = "id: one\nname: one\nroutes:\n  - when: { path: /a }\n    goto: s\nstates:\n  s:\n    body: ok\n---\nid: two\n"
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "scenario.yaml"), []byte(two), 0o600))
	_, err := load(t, dir, testLimits)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "a file carries one scenario")
}

// one and two are scenarios of one state each, for a set made by hand.
const one = `id: one
name: one
routes:
  - when: { path: /a }
    goto: s0
states:
  s0:
    body: "ok"
`

const two = `id: two
name: two
routes:
  - when: { path: /b }
    goto: s0
states:
  s0:
    body: "ok"
`

// The set an author's command hands in as bytes is checked as the set a directory carries:
// each file on its own, and the rules that span the files.
func TestCheck_Sources(t *testing.T) {
	_, err := Check([]Source{
		{Name: "a.yaml", Data: []byte(one)},
		{Name: "b.yaml", Data: []byte(two)},
	}, testLimits)
	require.NoError(t, err, "two scenarios of their own make a set")

	_, err = Check([]Source{
		{Name: "a.yaml", Data: []byte(one)},
		{Name: "b.yaml", Data: []byte(strings.Replace(two, "id: two", "id: one", 1))},
	}, testLimits)
	require.Error(t, err)
	assert.ErrorContains(t, err, "b.yaml:1: E1: one: id \"one\" is already used by another file")

	_, err = Check([]Source{{Name: "a.yaml", Data: []byte(one)}, {Name: "notes.txt", Data: []byte("not a scenario")}}, testLimits)
	require.Error(t, err, "a file that is no scenario refuses the set")
	assert.ErrorContains(t, err, "notes.txt:1: yaml: a scenario file is a mapping")
}

// The flag of a double is a boolean and nothing else: the decoder reads the words of YAML that
// stand for true and false, and refuses every other value at the line it stands on.
func TestLoad_Tripwire(t *testing.T) {
	with := func(flag string) []Source {
		return []Source{{Name: "decoy.yaml", Data: []byte("id: decoy\nname: \"A double\"\n" + flag +
			"routes:\n  - when: { path: /decoy }\n    goto: root\nstates:\n  root:\n    body: \"decoy\"\n")}}
	}
	for flag, want := range map[string]bool{
		"tripwire: true\n": true, "tripwire: yes\n": true, "tripwire: on\n": true,
		"tripwire: false\n": false, "tripwire: off\n": false, "": false,
	} {
		res, err := Check(with(flag), testLimits)
		require.NoError(t, err, flag)
		assert.Equal(t, want, res.Scenarios[0].Tripwire, flag)
	}
	for _, flag := range []string{"tripwire: maybe\n", "tripwire: \"true\"\n", "tripwire: 1\n", "tripwire: [true]\n"} {
		_, err := Check(with(flag), testLimits)
		require.Error(t, err, flag)
		assert.ErrorContains(t, err, "decoy.yaml:3:", flag)
	}
}

func TestFiles(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.yml"), []byte(one), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.yaml"), []byte(one), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("notes"), 0o600))
	require.NoError(t, os.Mkdir(filepath.Join(dir, "nested.yaml"), 0o700))

	files, err := Files(dir)
	require.NoError(t, err)
	assert.Equal(t, []string{filepath.Join(dir, "a.yaml"), filepath.Join(dir, "b.yml")}, files, "the files of YAML alone, in the order of the directory")

	_, err = Files(filepath.Join(dir, "nowhere"))
	require.Error(t, err)
}
