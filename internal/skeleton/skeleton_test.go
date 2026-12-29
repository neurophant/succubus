// SPDX-License-Identifier: MIT

package skeleton

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/templates"
)

// releaseLimits bound the scenarios of the skeletons the way the release loads its own, and
// with the raw reflection allowed: a skeleton is checked as a scenario that stands on its
// own, and one of them reflects raw.
var releaseLimits = scenario.Limits{MaxBloatKB: 64, MaxHoldMS: 5000, MaxBaitBytes: scenario.BaitMaxBytes, AllowRaw: true}

// loaded reads the skeletons the binary carries.
func loaded(t *testing.T) []*Template {
	t.Helper()
	all, err := Load(templates.FS())
	require.NoError(t, err)
	return all
}

// checked holds a filled scenario against the rules of the format: no slot stands in it, it
// begins with the header of the repository and no block of a skeleton, and it loads alone
// under the limits of the release.
func checked(t *testing.T, text []byte, how string) *scenario.Scenario {
	t.Helper()
	assert.NotContains(t, string(text), "[[", how)
	assert.True(t, strings.HasPrefix(string(text), "# SPDX-License-Identifier: MIT\n"), "%s: the scenario begins with the header of the repository:\n%s", how, text)
	assert.NotContains(t, string(text), "\nskeleton:", how)
	res, err := scenario.Check([]scenario.Source{{Name: "scenario.yaml", Data: text}}, releaseLimits)
	require.NoError(t, err, how)
	require.Len(t, res.Scenarios, 1, how)
	return res.Scenarios[0]
}

func TestSkeletons_Valid(t *testing.T) {
	all := loaded(t)
	// One skeleton per class of what an attacker looks for.
	ids := make([]string, len(all))
	for i, template := range all {
		ids[i] = template.ID
	}
	assert.ElementsMatch(t, []string{
		"rest-sqli", "cms-sqli", "env-leak", "actuator", "path-traversal", "idor-api", "xss-search", "ws-chat",
	}, ids)

	for _, template := range all {
		t.Run(template.ID, func(t *testing.T) {
			require.NotEmpty(t, template.Slots)
			for _, weak := range template.CWE {
				assert.Regexp(t, `^CWE-[1-9][0-9]*$`, weak)
			}
			// The canonical instance: every slot at its default.
			checked(t, template.Canonical(), "at its defaults")
			assert.Equal(t, template, Find(all, template.ID))

			// Every choice of every slot, the others at their defaults, makes a scenario too:
			// the command new draws any of them.
			defaults := make(map[string]string, len(template.Slots))
			for _, s := range template.Slots {
				defaults[s.Name] = s.Default
			}
			for _, s := range template.Slots {
				assert.Contains(t, s.Choices, s.Default, "the default of %s is one of its choices", s.Name)
				for _, choice := range s.Choices {
					sets := make(map[string]string, len(defaults))
					for name, value := range defaults {
						sets[name] = value
					}
					sets[s.Name] = choice
					text, err := template.Fill(sets, 1)
					require.NoError(t, err)
					checked(t, text, "with "+s.Name+"="+choice)
				}
			}

			// What the seed draws makes a scenario as well.
			for _, seed := range []uint64{0, 1, 7, 1 << 40} {
				text, err := template.Fill(nil, seed)
				require.NoError(t, err)
				checked(t, text, "drawn by the seed")
			}
		})
	}
}

func TestSkeleton_Fill(t *testing.T) {
	template := Find(loaded(t), "path-traversal")
	require.NotNil(t, template)

	// The same seed fills the slots the same way.
	first, err := template.Fill(nil, 42)
	require.NoError(t, err)
	again, err := template.Fill(nil, 42)
	require.NoError(t, err)
	assert.Equal(t, string(first), string(again))
	// The text of the skeleton stands as it was: the fill writes a copy.
	assert.Contains(t, template.Text(), "[[service]]")

	// Another seed draws other choices: among the seeds of the test, not all fill the same.
	distinct := map[string]bool{}
	for seed := uint64(0); seed < 8; seed++ {
		text, err := template.Fill(nil, seed)
		require.NoError(t, err)
		distinct[string(text)] = true
	}
	assert.Greater(t, len(distinct), 1, "the choices follow the seed")

	// A value set by its name wins over the draw.
	text, err := template.Fill(map[string]string{"service": "archive"}, 42)
	require.NoError(t, err)
	assert.Contains(t, string(text), `id: "archive-traversal"`)
	sc := checked(t, text, "with a slot set by its name")
	assert.Equal(t, "archive-traversal", sc.ID)

	// A name the block does not name is refused, and so is an empty value.
	_, err = template.Fill(map[string]string{"nope": "x"}, 1)
	require.Error(t, err)
	assert.ErrorContains(t, err, `slot "nope" is not one of the skeleton path-traversal: its slots are base_dir, config_file, service`)
	_, err = template.Fill(map[string]string{"service": ""}, 1)
	require.Error(t, err)
	assert.ErrorContains(t, err, `the value of slot "service" is empty`)
}

func TestSkeleton_WithID(t *testing.T) {
	template := Find(loaded(t), "idor-api")
	text, err := template.Fill(nil, 5)
	require.NoError(t, err)

	renamed, err := WithID(text, "idor-api")
	require.NoError(t, err)
	sc := checked(t, renamed, "under the identifier the command line names")
	assert.Equal(t, "idor-api", sc.ID)
	// The rest of the scenario stands as it was.
	kept := checked(t, text, "under the identifier of its body")
	assert.Equal(t, kept.Name, sc.Name)
	assert.Equal(t, kept.Routes[0].When.M.Path, sc.Routes[0].When.M.Path)
}

func TestLoad_Refused(t *testing.T) {
	cases := []struct {
		name    string
		file    string
		refused string
	}{
		{name: "one document", file: "skeleton:\n  id: one\n  cwe: CWE-22\n  slots: {}\n", refused: "bad.yaml:0: skeleton: a skeleton carries two documents: the block, then the scenario"},
		{name: "a field the block does not carry", file: "skeleton:\n  id: one\n  cwe: CWE-22\n  note: no\n---\nid: one\n", refused: "bad.yaml:4: field: field note not found in type skeleton.block"},
		{name: "an identifier of another shape", file: "skeleton:\n  id: One\n  cwe: CWE-22\n  slots:\n    a: { default: x }\n---\nid: \"[[a]]-one\"\n", refused: "bad.yaml:2: skeleton: id \"One\" is not an identifier of the format"},
		{name: "a weakness of another shape", file: "skeleton:\n  id: one\n  cwe: 22\n  slots:\n    a: { default: x }\n---\nid: one\n", refused: "bad.yaml:3: skeleton: cwe \"22\" is not written as the dictionary writes it"},
		{name: "no weakness", file: "skeleton:\n  id: one\n  slots:\n    a: { default: x }\n---\nid: one\n", refused: "bad.yaml:0: skeleton: cwe names the class of the skeleton"},
		{name: "no default", file: "skeleton:\n  id: one\n  cwe: CWE-22\n  slots:\n    a: { choices: [x, y] }\n---\nid: one\n", refused: "bad.yaml:5: skeleton: slot a carries no default"},
		{name: "a default outside the choices", file: "skeleton:\n  id: one\n  cwe: CWE-22\n  slots:\n    a: { choices: [x, y], default: z }\n---\nid: one\n", refused: "bad.yaml:5: skeleton: slot a: its default \"z\" is not one of its choices"},
		{name: "a slot the block does not name", file: "skeleton:\n  id: one\n  cwe: CWE-22\n  slots:\n    a: { default: x }\n---\nid: \"[[a]]-[[b]]\"\n", refused: "bad.yaml:7: skeleton: the scenario carries slot [[b]], which the block does not name"},
		{name: "a name a scenario could not write", file: "skeleton:\n  id: one\n  cwe: CWE-22\n  slots:\n    a.b: { default: x }\n---\nid: one\n", refused: "bad.yaml:5: skeleton: slot \"a.b\" is a word of letters"},
		{name: "three documents", file: "skeleton:\n  id: one\n  cwe: CWE-22\n  slots: {}\n---\nid: one\n---\nid: two\n", refused: "bad.yaml:0: skeleton: a skeleton carries two documents: the block, then the scenario"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := fstest.MapFS{"bad.yaml": &fstest.MapFile{Data: []byte(tc.file)}}
			_, err := Load(files)
			require.Error(t, err)
			assert.ErrorContains(t, err, tc.refused)
		})
	}

	t.Run("a file of another kind stands out", func(t *testing.T) {
		files := fstest.MapFS{
			"notes.txt":       &fstest.MapFile{Data: []byte("notes")},
			"nested/inner.md": &fstest.MapFile{Data: []byte("inner")},
		}
		all, err := Load(files)
		require.NoError(t, err)
		assert.Empty(t, all)
	})
}
