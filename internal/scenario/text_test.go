// SPDX-License-Identifier: MIT

package scenario

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// edited is a scenario file whose scalars stand each in a style of their own: each case of
// TestReplaceScalar puts a value in the place of one of them.
const edited = `id: fixture
name: 'the fixture'
routes:
  - when: { path: /a }
    goto: s0
states:
  s0:
    headers: { Content-Type: "text/plain; charset=utf-8" }
    body: |-
      first line
      second line
    next:
      - when: 'x'
        goto: s1
  s1:
    bloat: { kind: app_log, size_kb: 16, bait: "first part" }   # the bait of the state
`

func TestReplaceScalar(t *testing.T) {
	cases := []struct {
		name  string
		path  []string
		value string
		kept  string // a piece of the text around the scalar that stands as it was
	}{
		{name: "a scalar in double quotes", path: []string{"states", "s1", "bloat", "bait"}, value: `first part; next: /b`, kept: `bait: 'first part; next: /b' }   # the bait of the state`},
		{name: "a scalar in single quotes", path: []string{"name"}, value: `it's ours`, kept: "name: 'it''s ours'"},
		{name: "a plain scalar", path: []string{"id"}, value: "other", kept: "id: 'other'\n"},
		{name: "a scalar inside a flow mapping", path: []string{"states", "s0", "headers", "Content-Type"}, value: "text/csv", kept: `Content-Type: 'text/csv' }`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := Check([]Source{{Name: "edited.yaml", Data: []byte(edited)}}, testLimits)
			require.NoError(t, err)
			require.Len(t, res.Scenarios, 1)

			out, err := ReplaceScalar([]byte(edited), res.Scenarios[0].Node(tc.path...), tc.value)
			require.NoError(t, err)
			assert.Contains(t, string(out), tc.kept)
			// The rest of the file stands as it was.
			assert.Contains(t, string(out), "second line")
			assert.Contains(t, string(out), "goto: s0")

			// The file reads back with the value in its place.
			res, err = Check([]Source{{Name: "edited.yaml", Data: out}}, testLimits)
			require.NoError(t, err)
			sc := res.Scenarios[0]
			switch {
			case tc.path[0] == "id":
				assert.Equal(t, tc.value, sc.ID)
			case tc.path[0] == "name":
				assert.Equal(t, tc.value, sc.Name)
			case tc.path[2] == "headers":
				assert.Equal(t, tc.value, sc.States["s0"].Headers["Content-Type"])
			default:
				assert.Equal(t, tc.value, sc.States["s1"].Bloat.Bait)
			}
		})
	}

	t.Run("a scalar of more lines than one is not replaced", func(t *testing.T) {
		res, err := Check([]Source{{Name: "edited.yaml", Data: []byte(edited)}}, testLimits)
		require.NoError(t, err)
		_, err = ReplaceScalar([]byte(edited), res.Scenarios[0].Node("states", "s0", "body"), "one line")
		require.Error(t, err)
		assert.ErrorContains(t, err, "does not stand on one line")
	})

	t.Run("a value with a line break is not written", func(t *testing.T) {
		res, err := Check([]Source{{Name: "edited.yaml", Data: []byte(edited)}}, testLimits)
		require.NoError(t, err)
		_, err = ReplaceScalar([]byte(edited), res.Scenarios[0].Node("id"), "two\nlines")
		require.Error(t, err)
		assert.ErrorContains(t, err, "carries a line break")
	})
}

func TestNode(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/scenario.yaml"
	res, err := Check([]Source{{Name: path, Data: []byte(streamed)}}, testLimits)
	require.NoError(t, err)
	sc := res.Scenarios[0]

	// A key of a mapping, and the index of a sequence below it.
	bait := sc.Node("states", "s0", "websocket", "messages", "1", "bloat", "bait")
	require.NotNil(t, bait)
	assert.Equal(t, "full log: /debug/logs", bait.Value)
	assert.Equal(t, 12, bait.Line, "the line the parser placed the scalar at")

	// A path that names nothing returns nothing.
	assert.Nil(t, sc.Node("states", "s0", "body"))
	assert.Nil(t, sc.Node("states", "s0", "websocket", "messages", "9"))
	assert.Nil(t, sc.Node("states", "s0", "websocket", "messages", "body"))
}
