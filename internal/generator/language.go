// SPDX-License-Identifier: MIT

package generator

import (
	"bytes"
	"math"
	"math/bits"
	"math/rand/v2"
)

// The language of the invented values: the English words, the given names and the surnames a
// document draws. No list of words stands in the repository or in the binary: a word is built
// as the words of its kind are spelled, from what its kind holds at each place of a word. A
// vocabulary is measured once over a public list, read at the moment of the measurement and
// kept nowhere: a word of the list is cut into groups of vowels and of consonants — y is a
// vowel where no other vowel stands next to it — and every place is counted with what it holds:
// the consonants before the first group of vowels, the groups of vowels, the consonants between
// two groups, the consonants after the last group, and how many groups of vowels a word holds.
// A spelling the list holds in under one of the hundred places of its kind is left out: the
// rare spellings are the odd ones, and a word drawn with them reads as no word. Measured with
// the rest left out, the tables hold from 54 of the hundred junctions of the surnames to 99 of
// the hundred lengths of every vocabulary. Where the lists of words are installed beside the
// binary, every vocabulary draws its words from its list instead — package language takes them
// there from their public sources and reads them back.

// places is how many places the spellings of a table are set out over once the table is made
// ready to draw from: each takes its share of them, rounded to a whole place, so that it stands
// within one place in 4096 of its measured share, and a roll of the generator lands on a
// spelling at once. The index of a table is then four kilobytes, and the five of the vocabulary
// a kind of document draws from stay in the cache of the first level of the machine the speed
// of the generator is measured on.
const places = 1 << 12

// letters is how many letters of ASCII a word is drawn from, and so how many places the
// spellings that name a bait or a trap are kept by.
const letters = 'z' - 'a' + 1

// wordRoom is the room a word is drawn in before it enters a document: no vocabulary draws a
// word of more letters, as its tables stand, and the room is the smallest power of two above
// the longest word they can draw.
const wordRoom = 32

// vocabulary is one kind of word and what it holds at each place of one.
type vocabulary struct {
	lengths   spread   // the words by how many groups of vowels they hold, from one
	initial   spread   // the consonants before the first group of vowels; none before a word that begins with a vowel
	vowels    spread   // a group of vowels
	junctions spread   // the consonants between two groups of vowels
	final     spread   // the consonants after the last group of vowels; none after a word that ends with a vowel
	shortest  int      // the fewest letters a word of the vocabulary holds
	listed    []string // the words of the list installed beside the binary; none, and the words are built
}

// table is what one place of a word holds and the times the vocabulary measured it there.
type table []counted

// counted is one spelling of a table and the times the vocabulary measured it.
type counted struct {
	text  string
	times uint32
}

// spread is a table ready to draw from: its spellings, and an index that names one of them for
// every place a roll of the generator can land on.
type spread struct {
	texts []string
	index [places]uint8
}

// newSpread sets the spellings of a table out over its places in the order the table holds
// them, each as many places as its share of the times comes to, rounded to a whole place; the
// last takes what the rounding leaves.
func newSpread(entries table) spread {
	var s spread
	var total uint64
	for _, entry := range entries {
		s.texts = append(s.texts, entry.text)
		total += uint64(entry.times)
	}
	var held uint64
	next := 0
	for i, entry := range entries {
		held += uint64(entry.times)
		last := int(math.Round(float64(held) / float64(total) * places))
		if i == len(entries)-1 {
			last = places
		}
		for ; next < last; next++ {
			s.index[next] = uint8(i)
		}
	}
	return s
}

// newLengths makes ready the lengths of the words of a vocabulary: the words that hold one
// group of vowels, then the words that hold two, and so on.
func newLengths(words ...uint32) spread {
	entries := make(table, len(words))
	for i, n := range words {
		entries[i].times = n
	}
	return newSpread(entries)
}

// appendTo appends the spelling a roll of the generator lands on.
func (s *spread) appendTo(b []byte, rolls *roller) []byte {
	return append(b, s.texts[s.index[rolls.roll()]]...)
}

// land returns the spelling a roll of the generator lands on, by its place among the spellings
// of the table.
func (s *spread) land(roll int) int {
	return int(s.index[roll])
}

// roller cuts the words of the generator into rolls of sixteen bits, as many as a word holds:
// a roll takes the low twelve of them, which name a place of a table.
type roller struct {
	r     *rand.Rand
	bits  uint64
	rolls int
}

// roll returns the place of a table a roll of the generator lands on.
func (b *roller) roll() int {
	if b.rolls == 0 {
		b.bits, b.rolls = b.r.Uint64(), bits.UintSize/16
	}
	place := int(b.bits & (places - 1))
	b.bits >>= 16
	b.rolls--
	return place
}

// appendWord appends a word of the vocabulary to b and returns the longer slice. A vocabulary
// that got a list of words draws from the list. Without one a word is built: the consonants it
// begins with, then as many times as it holds groups of vowels a group and the consonants
// after it; a word shorter than the shortest word of the vocabulary, or one that holds a
// telling spelling inside it, is left out and drawn again.
func (v *vocabulary) appendWord(b []byte, r *rand.Rand) []byte {
	if len(v.listed) > 0 {
		return append(b, v.listed[r.Int64N(int64(len(v.listed)))]...) //nolint:gosec // the length of a list fits an int64 on every machine the count is read on
	}
	rolls := roller{r: r}
	for {
		var room [wordRoom]byte
		word := v.initial.appendTo(room[:0], &rolls)
		for groups := 1 + v.lengths.land(rolls.roll()); groups > 0; groups-- {
			word = v.vowels.appendTo(word, &rolls)
			if groups > 1 {
				word = v.junctions.appendTo(word, &rolls)
			} else {
				word = v.final.appendTo(word, &rolls)
			}
		}
		if len(word) >= v.shortest && !tells(word) {
			return append(b, word...)
		}
	}
}

// SetLists gives the vocabularies the words of the lists installed beside the binary — a word a
// line, in lowercase letters. A vocabulary that gets a list draws its words from it and builds
// none; a word shorter than the shortest word of the vocabulary, or one that holds a telling
// spelling inside it, is left out of the list. It stands before the first document is drawn.
func SetLists(english, given, family []string) {
	englishWords.listed, givenNames.listed, familyNames.listed = listedOf(englishWords, english), listedOf(givenNames, given), listedOf(familyNames, family)
}

// listedOf reads a list as the words a vocabulary draws from.
func listedOf(v *vocabulary, list []string) []string {
	var kept []string
	for _, word := range list {
		if len(word) >= v.shortest && !tells([]byte(word)) {
			kept = append(kept, word)
		}
	}
	return kept
}

// longest is how many letters the longest word built of the tables holds: the longest spelling
// of each place, as many times as a word holds the place.
func (v *vocabulary) longest() int {
	hold := func(s *spread) int {
		longest := 0
		for _, text := range s.texts {
			longest = max(longest, len(text))
		}
		return longest
	}
	groups := len(v.lengths.texts)
	return hold(&v.initial) + groups*hold(&v.vowels) + (groups-1)*hold(&v.junctions) + hold(&v.final)
}

// telling are the spellings that name a bait or a trap, in the stem their forms share, by the
// letter a word holds before the stem — nothing, or a letter the list names. A word that holds
// a stem inside it says of itself that it was set out to be taken, and is never drawn.
var telling = [letters][][]byte{
	'b' - 'a': {[]byte("bait"), []byte("bogus")},
	'c' - 'a': {[]byte("canar")},
	'd' - 'a': {[]byte("decoy"), []byte("dumm")},
	'f' - 'a': {[]byte("fake")},
	'l' - 'a': {[]byte("lure")},
	'm' - 'a': {[]byte("mock")},
	'p' - 'a': {[]byte("phoni")},
	's' - 'a': {[]byte("sham")},
}

// tells says whether a word — lowercase letters, as every vocabulary draws — holds a spelling
// that names a bait or a trap: at every letter it reads the stems that begin with that letter
// alone.
func tells(word []byte) bool {
	for i, c := range word {
		for _, stem := range telling[c-'a'] {
			if bytes.HasPrefix(word[i:], stem) {
				return true
			}
		}
	}
	return false
}

var (
	// englishWords is the vocabulary of the English words: measured over the 38 697 words of the
	// small list of the English Speller Database (app.aspell.net/create, size 35, the spelling of
	// the United States), the words that hold no group of vowels left out. The list holds words
	// of one letter.
	englishWords = &vocabulary{
		lengths: newLengths(4375, 15351, 11335, 5738, 1690),
		initial: newSpread(table{
			{"", 7228}, {"c", 2625}, {"r", 2295}, {"d", 2279}, {"p", 1888},
			{"m", 1886}, {"s", 1837}, {"b", 1533}, {"h", 1343}, {"f", 1258},
			{"l", 1172}, {"t", 1150}, {"pr", 835}, {"w", 811}, {"g", 718},
			{"n", 669}, {"st", 591}, {"v", 574}, {"tr", 501}, {"ch", 429},
			{"cr", 396}, {"gr", 392},
		}),
		vowels: newSpread(table{
			{"e", 29883}, {"i", 20177}, {"a", 17415}, {"o", 11344}, {"u", 6533},
			{"y", 2989}, {"ie", 2198}, {"io", 1908}, {"ea", 1521}, {"ou", 1262},
		}),
		junctions: newSpread(table{
			{"t", 5925}, {"r", 4206}, {"n", 3417}, {"l", 3254}, {"c", 2143},
			{"v", 2081}, {"m", 2043}, {"s", 1913}, {"d", 1814}, {"nt", 1341},
			{"g", 1263}, {"p", 1131}, {"ll", 1120}, {"st", 1061}, {"nd", 1000},
			{"nc", 957}, {"ss", 807}, {"f", 746}, {"b", 731}, {"ct", 700},
			{"z", 694},
		}),
		final: newSpread(table{
			{"", 6694}, {"d", 5091}, {"ng", 4967}, {"s", 4569}, {"r", 2190},
			{"n", 1624}, {"rs", 1246}, {"ns", 1099}, {"st", 1057}, {"l", 914},
			{"nt", 620}, {"t", 506}, {"ts", 439}, {"ls", 435}, {"nts", 401},
		}),
		shortest: 1,
	}
	// givenNames is the vocabulary of the given names: measured over the 8 397 given names of the lists
	// of first names and of middle names of random-name (github.com/dominictarr/random-name),
	// the names that hold no group of vowels left out. The shortest name of the lists holds two
	// letters.
	givenNames = &vocabulary{
		lengths: newLengths(828, 4846, 2322, 389),
		initial: newSpread(table{
			{"", 1450}, {"m", 672}, {"d", 463}, {"l", 461}, {"r", 457},
			{"c", 426}, {"j", 426}, {"b", 363}, {"k", 347}, {"g", 323},
			{"h", 302}, {"s", 266}, {"n", 254}, {"t", 252}, {"p", 185},
			{"w", 171}, {"f", 156}, {"v", 147}, {"br", 127}, {"sh", 125},
			{"ch", 99}, {"cl", 85},
		}),
		vowels: newSpread(table{
			{"a", 5358}, {"e", 4717}, {"i", 2875}, {"o", 2129}, {"y", 947},
			{"ie", 702}, {"u", 532}, {"ia", 428}, {"ee", 213},
		}),
		junctions: newSpread(table{
			{"n", 1113}, {"l", 1049}, {"r", 996}, {"ll", 447}, {"d", 417},
			{"nn", 362}, {"m", 342}, {"s", 286}, {"b", 258}, {"t", 248},
			{"v", 233}, {"tt", 230}, {"c", 229}, {"nd", 206}, {"rr", 195},
			{"st", 192}, {"rl", 177}, {"ss", 145}, {"g", 115}, {"rn", 114},
			{"th", 113},
		}),
		final: newSpread(table{
			{"", 4930}, {"n", 870}, {"s", 309}, {"r", 289}, {"l", 253},
			{"y", 240}, {"ll", 113}, {"d", 104}, {"rd", 98},
		}),
		shortest: 2,
	}
	// familyNames is the vocabulary of the surnames: measured over the 13 380 surnames of the list of
	// names of random-name, a name that stands among the given names left out, the names that
	// hold no group of vowels left out. The shortest name of the list holds two letters.
	familyNames = &vocabulary{
		lengths: newLengths(1748, 8191, 3145, 294),
		initial: newSpread(table{
			{"", 1833}, {"m", 870}, {"h", 803}, {"b", 794}, {"l", 762},
			{"s", 609}, {"r", 605}, {"c", 592}, {"d", 549}, {"g", 511},
			{"p", 499}, {"k", 451}, {"w", 416}, {"t", 369}, {"f", 359},
			{"n", 328}, {"j", 306}, {"v", 243}, {"ch", 158}, {"br", 157},
			{"z", 151}, {"st", 150}, {"sh", 148}, {"gr", 135},
		}),
		vowels: newSpread(table{
			{"a", 7905}, {"e", 7202}, {"o", 4088}, {"i", 3958}, {"u", 1586},
			{"y", 619}, {"ia", 432}, {"ie", 428}, {"ei", 300},
		}),
		junctions: newSpread(table{
			{"n", 1076}, {"r", 1047}, {"l", 938}, {"m", 580}, {"d", 546},
			{"ll", 512}, {"t", 446}, {"s", 426}, {"v", 402}, {"b", 338},
			{"g", 282}, {"c", 226}, {"nn", 224}, {"tt", 224}, {"rr", 213},
			{"k", 204}, {"nd", 197}, {"st", 168}, {"ld", 164}, {"nt", 154},
		}),
		final: newSpread(table{
			{"", 4681}, {"n", 1928}, {"r", 1228}, {"s", 702}, {"l", 378},
			{"y", 361}, {"ll", 273}, {"m", 198}, {"h", 180}, {"ck", 173},
			{"rd", 164}, {"ng", 160}, {"d", 152}, {"t", 142}, {"k", 137},
		}),
		shortest: 2,
	}
)
