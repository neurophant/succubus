// SPDX-License-Identifier: MIT

package generator

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// noiseLine is a line of noise: words of the dictionary apart by one space — lowercase
// letters, a dash inside in two of the words —, the first at the start of the line and
// none left out.
var noiseLine = regexp.MustCompile(`^[a-z]+(-[a-z]+)?( [a-z]+(-[a-z]+)?)*$`)

// TestGenerate_Noise reads that a document of noise is a text without meaning: every line
// is words of the dictionary within the width of a line, no line of the document stands
// twice, and the words differ from one another — they are drawn from the dictionary at
// large, not from a phrase book. The size of the document, its bytes by the seed and its
// taking no bait are read over every sort of document by TestGenerate_SizeBounds,
// TestGenerate_Determinism and TestBait.
func TestGenerate_Noise(t *testing.T) {
	out := string(generate(t, request("noise", documentSizes[len(documentSizes)-1], 0)))
	require.True(t, strings.HasSuffix(out, "\n"), "every line of noise ends with a line break")
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	var words []string
	for _, line := range lines {
		require.Regexp(t, noiseLine, line)
		require.LessOrEqual(t, len(line), noiseWidth, "no line passes the width of a line")
		words = append(words, strings.Split(line, " ")...)
	}

	sorted := slices.Sorted(slices.Values(lines))
	require.Equal(t, len(slices.Compact(sorted)), len(lines), "no line of noise stands twice")

	// The document of the largest size holds close to 50,000 words. Drawn one by one from
	// the 234,371 words of the dictionary, about 45,000 of them are expected to differ —
	// the size of the dictionary less what the draws leave out, its size times
	// e^(-draws/size) — and a text made of phrases repeated holds a share far under one
	// half.
	distinct := map[string]struct{}{}
	for _, word := range words {
		distinct[word] = struct{}{}
	}
	assert.Greater(t, len(distinct), len(words)/2, "the words are drawn from the dictionary at large")
}
