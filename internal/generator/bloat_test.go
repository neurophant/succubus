// SPDX-License-Identifier: MIT

package generator

import (
	"bytes"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// bait is the bait the documents carry in the tests: a way to go on, as a scenario of the
// labyrinth states one.
var bait = "settings backup: /wp-config.php.bak, then /wp-content/debug.log"

// documentSeeds is the number of seeds the documents are read over in the tests: the
// acceptance criterion names fifty for the positions of the bait, and on them every sort
// of document puts its bait at more than one place.
const documentSeeds = 50

// documentSizes are the sizes of a document the tests and the benchmark read, in kilobytes:
// the sizes the acceptance criterion names, from the least a scenario of the release asks
// to the most a scenario may ask.
var documentSizes = []int{16, 64, 512}

// request names a document of a kind and of a size in kilobytes at a seed; a loose object
// is named after a commit.
func request(kind string, kb int, seed uint64) BloatRequest {
	return BloatRequest{
		Kind:  kind,
		MinKB: kb,
		MaxKB: kb,
		Seed:  seed,
		Now:   moment,
		Bait:  bait,
		Hash:  commitName,
	}
}

// generate makes the document of a request and reads that the count of bytes the generator
// returns is the count it wrote.
func generate(t *testing.T, br BloatRequest) []byte {
	t.Helper()
	out := &bytes.Buffer{}
	n, err := Generate(out, br)
	require.NoError(t, err)
	require.Equal(t, out.Len(), int(n), "the bytes the generator counts are the bytes it wrote")
	return out.Bytes()
}

func TestGenerate_Determinism(t *testing.T) {
	for _, name := range Kinds() {
		for _, kb := range documentSizes {
			// The least size is read over every seed, and every size over one seed: the
			// seed is what a document draws everything from, and the size is one of its draws.
			seeds := documentSeeds
			if kb != slices.Min(documentSizes) {
				seeds = 1
			}
			for seed := range seeds {
				br := request(name, kb, uint64(seed))
				first := generate(t, br)
				require.Equal(t, first, generate(t, br), "%s at %d KB, seed %d: the same request, other bytes", name, kb, seed)
				if seed == 0 {
					other := request(name, kb, uint64(seed)+uint64(documentSeeds))
					require.NotEqual(t, first, generate(t, other), "%s at %d KB: other seeds, one document", name, kb)
				}
			}
		}
	}
}

// TestGenerate_SizeBounds reads the guarantee of the size on every sort of document at
// every size the criterion names: at least the size asked and less than that and one
// record's room more.
func TestGenerate_SizeBounds(t *testing.T) {
	for _, name := range Kinds() {
		for _, kb := range documentSizes {
			for seed := range documentSeeds {
				out := generate(t, request(name, kb, uint64(seed)))
				target := kb * bytesPerKB
				require.GreaterOrEqual(t, len(out), target, "%s at %d KB, seed %d", name, kb, seed)
				require.Less(t, len(out), target+slackBytes, "%s at %d KB, seed %d", name, kb, seed)
			}
		}
	}

	// A range of sizes: the seed picks one in it.
	br := request("users_json", 0, 0)
	br.MinKB, br.MaxKB = 64, 128
	out := generate(t, br)
	require.GreaterOrEqual(t, len(out), 64*bytesPerKB)
	require.Less(t, len(out), 128*bytesPerKB+slackBytes)
}

// TestBait reads that every sort of document that takes a bait carries it exactly once,
// and that over the seeds the bait stands in the first half of the document for some seed
// and in the second half for another; a sort that takes no bait carries none. The middle
// size is read: its documents hold from dozens to thousands of records to stand in.
func TestBait(t *testing.T) {
	kb := documentSizes[len(documentSizes)/2]
	for _, name := range Kinds() {
		if kinds[name].bait == nil {
			require.NotContains(t, string(generate(t, request(name, kb, 0))), bait, "%s takes no bait", name)
			continue
		}

		written := bait
		if name == "refs" {
			written = strings.ReplaceAll(bait, " ", "-")
		}
		var places []float64
		for seed := range documentSeeds {
			out := string(generate(t, request(name, kb, uint64(seed))))
			require.Equal(t, 1, strings.Count(out, written), "%s, seed %d: the bait exactly once", name, seed)
			if written != bait {
				require.NotContains(t, out, bait, "%s, seed %d", name, seed)
			}
			places = append(places, float64(strings.Index(out, written))/float64(len(out)))
		}

		slices.Sort(places)
		require.Greater(t, len(slices.Compact(places)), 1, "%s: one place whatever the seed", name)
		require.Less(t, slices.Min(places), 0.5, "%s: never in the first half", name)
		require.Greater(t, slices.Max(places), 0.5, "%s: never in the second half", name)
	}
}

// stoppingWriter is a writer that takes no more than it has room for and reports what
// it took, without an error.
type stoppingWriter struct{ room int }

func (w *stoppingWriter) Write(p []byte) (int, error) {
	n := min(len(p), w.room)
	w.room -= n
	return n, nil
}

// failingWriter is a writer that takes nothing and fails with its error.
type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestGenerate_Errors(t *testing.T) {
	_, err := Generate(io.Discard, request("no-such-document", 16, 0))
	require.ErrorContains(t, err, `"no-such-document"`)

	for _, sizes := range [][2]int{{0, 0}, {16, 8}} {
		br := request("users_json", 0, 0)
		br.MinKB, br.MaxKB = sizes[0], sizes[1]
		_, err := Generate(io.Discard, br)
		require.ErrorContains(t, err, "the size of a document", "%d to %d kilobytes", sizes[0], sizes[1])
	}

	br := request("git_object", 16, 0)
	br.Hash = strings.Repeat("a", hashHex-1) + "g"
	_, err = Generate(io.Discard, br)
	require.ErrorContains(t, err, "does not end in a hexadecimal digit")

	// What the writer takes is what the generator counts: a failing writer takes nothing,
	// and one that stops reports where it stopped.
	n, err := Generate(failingWriter{io.ErrClosedPipe}, request("users_json", 16, 0))
	require.ErrorIs(t, err, io.ErrClosedPipe)
	require.Zero(t, n)

	n, err = Generate(&stoppingWriter{bytesPerKB}, request("users_json", 16, 0))
	require.ErrorIs(t, err, io.ErrShortWrite)
	require.Equal(t, int64(bytesPerKB), n)
}
