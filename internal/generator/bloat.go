// SPDX-License-Identifier: MIT

package generator

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"slices"
	"sort"
	"time"
)

// slackBytes is how far a document may run over its size: one record and the closing of
// the document — the owner's design decision.
const slackBytes = 8 * 1024

// bytesPerKB is how many bytes a kilobyte of a document's size holds.
const bytesPerKB = 1024

// BloatRequest names the document to make.
type BloatRequest struct {
	Kind     string // the sort of the document
	MinKB    int    // the smallest size the scenario asks for, in kilobytes
	MaxKB    int    // the largest one; the seed picks a size in the range
	Seed     uint64 // the seed of the answer: every record of the document draws from it
	SiteSeed uint64 // the seed of the names of the labyrinth: its domain, the family of its log and its timeline stand on it, the same in every answer of the labyrinth
	Now      time.Time
	Part     int    // the number of the part the document is in what the labyrinth serves — the visit of the state, the message of a stream — from one; zero when it is no part
	Bait     string // the bait, rendered for the response; empty when the scenario gives none

	Domains []string // the domains the invented hosts of the document stand under
}

// kind is one sort of document: how it opens, how one record is written, how it closes
// over a number of records, and the record that carries the bait in place of another one.
type kind struct {
	open        func(d *draft)
	record      func(d *draft)
	close       func(d *draft, records int)
	bait        func(d *draft, record []byte)
	contentType string
}

// Kinds returns the sorts of documents the generator makes, by name.
func Kinds() []string {
	return slices.Sorted(maps.Keys(kinds))
}

// Bound returns the most bytes the document of a request takes, its room over the size
// included: what a caller sets aside for the document before it is made.
func (br BloatRequest) Bound() int {
	return max(br.MaxKB, 1)*bytesPerKB + slackBytes
}

// Generate writes the document a request names to a writer and returns how many bytes
// the writer took: the document is at least the size the seed picks in the request's
// range and less than that and one record's room more, with the bait once inside where
// the sort of the document takes one. The same request always gives the same bytes.
func Generate(w io.Writer, br BloatRequest) (int64, error) {
	k, known := kinds[br.Kind]
	if !known {
		return 0, fmt.Errorf("the generator makes no document of kind %q", br.Kind)
	}
	if br.MinKB < 1 || br.MaxKB < br.MinKB {
		return 0, fmt.Errorf("the size of a document is from one kilobyte to the largest asked, and not from %d to %d kilobytes", br.MinKB, br.MaxKB)
	}
	d := newDraft(br)
	target := br.MinKB * bytesPerKB
	if br.MaxKB > br.MinKB {
		target += d.rng.IntN(br.MaxKB-br.MinKB+1) * bytesPerKB
	}
	d.buf = make([]byte, 0, target+slackBytes)
	k.open(d)
	// A document has a record whatever its size: the bait needs one to stand in.
	for len(d.starts) == 0 || len(d.buf) < target {
		d.starts = append(d.starts, len(d.buf))
		k.record(d)
	}
	d.baited(k, target)
	k.close(d, len(d.starts))
	return whole(w, d.buf)
}

// whole writes a document to a writer and returns how many bytes the writer took: a
// writer that stops early without an error is a short write. The copier of the standard
// library writes a document of bytes in one call and leaves that to the caller.
func whole(w io.Writer, document []byte) (int64, error) {
	n, err := io.Copy(w, bytes.NewReader(document))
	if err == nil && n < int64(len(document)) {
		err = io.ErrShortWrite
	}
	return n, err
}

// baited puts the bait inside one record of the document, the record drawn from the
// seed, and gives up the records at the end that the bait pushes over the room — never
// one whose loss would leave the document short of its size.
func (d *draft) baited(k kind, target int) {
	for d.bait != "" && k.bait != nil {
		i := d.rng.IntN(len(d.starts))
		plain := d.record(i)
		mark, clockMark := len(d.buf), len(d.clocks)
		k.bait(d, plain)
		// With the baited record in place of the plain one, the document would be this long.
		size := len(d.buf) - len(plain)
		if size < target+slackBytes || len(d.starts) == 1 || d.starts[len(d.starts)-1] < target {
			d.splice(i, plain, mark, clockMark)
			return
		}
		d.buf, d.clocks = d.buf[:mark], d.clocks[:clockMark]
		d.dropLastRecord()
	}
}

// splice moves what the document gained since a mark in place of one of its records. The
// timestamps follow: those that came with the bait stand where the record stood, and those
// of the record, which the bait keeps after it, and of the records after it move by the
// difference of the lengths.
func (d *draft) splice(i int, plain []byte, mark, clockMark int) {
	a, b := d.starts[i], d.starts[i]+len(plain)
	with := slices.Clone(d.buf[mark:])
	shift := len(with) - len(plain)

	replaced := d.clockAt(a) // the timestamps of the replaced record start here
	clocks := make([]int, 0, len(d.clocks))
	clocks = append(clocks, d.clocks[:replaced]...)
	for _, at := range d.clocks[clockMark:] {
		clocks = append(clocks, at-mark+a)
	}
	for _, at := range d.clocks[replaced:clockMark] {
		clocks = append(clocks, at+shift)
	}
	d.clocks = clocks

	d.buf = slices.Grow(d.buf, max(shift, 0))[:mark+shift]
	copy(d.buf[b+shift:mark+shift], d.buf[b:mark])
	copy(d.buf[a:], with)
	for j := i + 1; j < len(d.starts); j++ {
		d.starts[j] += shift
	}
}

// dropLastRecord removes the last record of the document and its timestamps.
func (d *draft) dropLastRecord() {
	last := d.starts[len(d.starts)-1]
	d.buf, d.clocks = d.buf[:last], d.clocks[:d.clockAt(last)]
	d.starts = d.starts[:len(d.starts)-1]
}

// record returns the bytes of one record of the document.
func (d *draft) record(i int) []byte {
	end := len(d.buf)
	if i+1 < len(d.starts) {
		end = d.starts[i+1]
	}
	return d.buf[d.starts[i]:end]
}

// clockAt returns how many of the document's timestamps stand before an offset.
func (d *draft) clockAt(offset int) int {
	return sort.Search(len(d.clocks), func(i int) bool { return d.clocks[i] >= offset })
}
