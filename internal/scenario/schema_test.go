// SPDX-License-Identifier: MIT

package scenario

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

func TestRange(t *testing.T) {
	t.Run("a number is both bounds", func(t *testing.T) {
		var r Range
		require.NoError(t, yaml.Unmarshal([]byte("5"), &r))
		assert.Equal(t, Range{5, 5}, r)
	})
	t.Run("a pair is the lower and the upper bound", func(t *testing.T) {
		var r Range
		require.NoError(t, yaml.Unmarshal([]byte("[20, 60]"), &r))
		assert.Equal(t, Range{20, 60}, r)
	})
	for _, shape := range []string{"[1, 2, 3]", "word", "[a]", "{a: 1}"} {
		t.Run("refused: "+shape, func(t *testing.T) {
			var r Range
			err := yaml.Unmarshal([]byte(shape), &r)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "a range is a number or a pair of numbers")
		})
	}
}

func TestGuard(t *testing.T) {
	t.Run("the string form is a regular expression over the surface", func(t *testing.T) {
		var g Guard
		require.NoError(t, yaml.Unmarshal([]byte("'(?i)union'"), &g))
		assert.Equal(t, "(?i)union", g.Surface)
		assert.Nil(t, g.M)
	})
	t.Run("the mapping form is a matcher", func(t *testing.T) {
		var g Guard
		require.NoError(t, yaml.Unmarshal([]byte("{path: /a, method: POST}"), &g))
		require.NotNil(t, g.M)
		assert.Equal(t, Matcher{Path: "/a", Method: "POST"}, *g.M)
	})
	t.Run("a field the matcher does not carry is refused, with its line", func(t *testing.T) {
		var g Guard
		err := yaml.Unmarshal([]byte("path: /a\npathe: /b"), &g)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "line 2: field pathe not found in type scenario.Matcher")
	})
	t.Run("a sequence is neither form", func(t *testing.T) {
		var g Guard
		err := yaml.Unmarshal([]byte("[a, b]"), &g)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "a when is a matcher or a regular expression")
	})
}
