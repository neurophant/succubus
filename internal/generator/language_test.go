// SPDX-License-Identifier: MIT

package generator

import (
	"regexp"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The shapes of the words the vocabularies draw: an English word is lowercase letters, a name
// of a person a capital letter and lowercase letters, a login lowercase letters with a dot or
// an underscore.
var (
	englishWord = regexp.MustCompile(`^[a-z]+$`)
	nameWord    = regexp.MustCompile(`^[A-Z][a-z]+$`)
	personWord  = regexp.MustCompile(`^[A-Z][a-z]+ [A-Z][a-z]+$`)
	loginWord   = regexp.MustCompile(`^[a-z][._a-z]*$`)
)

// vocabularies are the vocabularies of the generator, by name, for the tests that read them all.
var vocabularies = map[string]*vocabulary{
	"English words": englishWords, "given names": givenNames, "surnames": familyNames,
}

// wordDraws is how many words a vocabulary draws in the test that reads its words. Measured on
// them: of ten thousand, 9 279 English words differ, 8 313 given names and 8 645 surnames; the
// test asks for eight thousand, a share a vocabulary that drew its words over and over is far
// under.
const wordDraws = 10000

// held is how many places of the index of a table name the spelling that stands at i.
func held(s *spread, i int) int {
	n := 0
	for _, at := range s.index {
		if int(at) == i {
			n++
		}
	}
	return n
}

// TestSpread_Places reads that a table made ready to draw from keeps the share of every
// spelling within one place of its measured times: a third and two thirds, and three shares
// that are whole places.
func TestSpread_Places(t *testing.T) {
	third := newSpread(table{{"a", 1}, {"b", 2}})
	assert.InDelta(t, places/3, held(&third, 0), 1, "a third of the places, within one")
	assert.Equal(t, places, held(&third, 0)+held(&third, 1), "every place names a spelling")

	quarters := newSpread(table{{"a", 1}, {"b", 1}, {"c", 2}})
	assert.Equal(t, places/4, held(&quarters, 0))
	assert.Equal(t, places/4, held(&quarters, 1))
	assert.Equal(t, places/2, held(&quarters, 2))
}

// TestLanguage_Tables reads the tables a word is built from: every spelling of a place of
// consonants is consonants and of the groups of vowels is vowels, none twice; the empty
// spelling alone leaves the consonants before the first group or after the last one empty, and
// stands in no other table; every spelling holds places of the index that stand together, and
// the last place names the last spelling.
func TestLanguage_Tables(t *testing.T) {
	const byGroups = "the words by their groups of vowels"
	consonants := regexp.MustCompile(`^[bcdfghjklmnpqrstvwxyz]*$`)
	vowels := regexp.MustCompile(`^[aeiouy]+$`)
	for name, v := range vocabularies {
		for place, s := range map[string]*spread{
			byGroups: &v.lengths,

			"the consonants before the first group of vowels": &v.initial,
			"the groups of vowels":                            &v.vowels,
			"the consonants between two groups":               &v.junctions,
			"the consonants after the last group":             &v.final,
		} {
			seen, empty := map[string]bool{}, 0
			for i, text := range s.texts {
				if place != byGroups {
					shape := consonants
					if place == "the groups of vowels" {
						shape = vowels
					}
					require.Regexp(t, shape, text, "%s, %s: the spelling %q", name, place, text)
					assert.False(t, seen[text], "%s, %s: the spelling %q twice", name, place, text)
					seen[text] = true
				}
				if text == "" {
					empty++
				}
				assert.Positive(t, held(s, i), "%s, %s: the spelling %q holds places", name, place, text)
			}
			switch place {
			case byGroups:
			case "the groups of vowels":
				assert.Zero(t, empty, "%s: a group of vowels is never empty", name)
			case "the consonants between two groups":
				assert.Zero(t, empty, "%s: letters of vowels that stand next to each other are one group", name)
			default:
				assert.Equal(t, 1, empty, "%s, %s: the empty spelling alone stands for a place left empty", name, place)
			}
			assert.True(t, slices.IsSorted(s.index[:]), "%s, %s: the places of a spelling stand together", name, place)
			assert.Equal(t, len(s.texts)-1, int(s.index[places-1]), "%s, %s: the last place names the last spelling", name, place)
		}
	}
}

// TestLanguage_Words reads the words the vocabularies draw: lowercase letters, none shorter
// than the shortest word of its vocabulary and none longer than the room a word is drawn in,
// none holding a spelling that names a bait or a trap, the words differing from one another;
// and the same generator drawing the same words.
func TestLanguage_Words(t *testing.T) {
	for name, v := range vocabularies {
		draw, again := NewRNG(1), NewRNG(1)
		distinct := map[string]struct{}{}
		for range wordDraws {
			word := string(v.appendWord(nil, draw))
			require.Regexp(t, englishWord, word, "%s: the word %q", name, word)
			assert.GreaterOrEqual(t, len(word), v.shortest, "%s: the word %q", name, word)
			assert.LessOrEqual(t, v.longest(), wordRoom, "%s: the room holds the longest word", name)
			assert.False(t, tells([]byte(word)), "%s: the word %q names no bait or trap", name, word)
			assert.Equal(t, word, string(v.appendWord(nil, again)), "%s: the same generator draws the same word", name)
			distinct[word] = struct{}{}
		}
		assert.Greater(t, len(distinct), 8000, "%s: the words differ from one another", name)
	}
}

// TestLanguage_Lists reads that a vocabulary given a list draws its words from the list alone,
// and that a word of the list shorter than the shortest word of the vocabulary, or one holding
// a spelling that names a bait or a trap, is left out of it.
func TestLanguage_Lists(t *testing.T) {
	t.Cleanup(func() { SetLists(nil, nil, nil) })
	SetLists([]string{"alpha", "omega", "shame"}, []string{"bravo", "x", "lure"}, nil)
	assert.Equal(t, []string{"alpha", "omega"}, englishWords.listed)
	assert.Equal(t, []string{"bravo"}, givenNames.listed, "one letter is short for a name, and a word that names a bait is left out")
	assert.Nil(t, familyNames.listed)

	drawn := map[string]bool{}
	r := NewRNG(3)
	for range wordDraws {
		drawn[string(englishWords.appendWord(nil, r))] = true
	}
	assert.Equal(t, map[string]bool{"alpha": true, "omega": true}, drawn)
	assert.Equal(t, "bravo", string(givenNames.appendWord(nil, r)))

	SetLists(nil, nil, nil)
	assert.Nil(t, englishWords.listed, "without a list the words are built again")
}
