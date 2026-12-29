// SPDX-License-Identifier: MIT

package generator

import (
	"fmt"
	"io"
	"os"
	"testing"

	"github.com/neurophant/succubus/internal/language"
)

// BenchmarkGenerate makes every sort of document at every size with the words built of the
// tables of the vocabularies.
func BenchmarkGenerate(b *testing.B) {
	measure(b, documents())
}

// BenchmarkGenerate_Lists makes the same documents with the lists of words installed: the
// directory of the lists is named by SUCCUBUS_LANGUAGE_DIR, and without it nothing is
// measured. A word is then one draw of the generator, where a word built is seven.
func BenchmarkGenerate_Lists(b *testing.B) {
	dir := os.Getenv("SUCCUBUS_LANGUAGE_DIR")
	if dir == "" {
		b.Skip("SUCCUBUS_LANGUAGE_DIR names no directory of lists")
	}
	lists, _, err := language.Load(dir)
	if err != nil {
		b.Fatal(err)
	}
	SetLists(lists.English, lists.Given, lists.Family)
	b.Cleanup(func() { SetLists(nil, nil, nil) })
	measure(b, documents())
}

// document is what the benchmarks make: a sort of document at a size.
type document struct {
	label string
	br    BloatRequest
}

// documents are every sort of document at every size; the seed is the same for every size.
func documents() []document {
	var subjects []document
	for _, name := range Kinds() {
		for _, kb := range documentSizes {
			subjects = append(subjects, document{fmt.Sprintf("%s/%dKB", name, kb), request(name, kb, 7)})
		}
	}
	return subjects
}

// measure makes every document of a sub-benchmark as many times as the benchmark asks.
func measure(b *testing.B, documents []document) {
	for _, subject := range documents {
		b.Run(subject.label, func(b *testing.B) {
			b.SetBytes(int64(subject.br.MinKB) * bytesPerKB)
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Generate(io.Discard, subject.br); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
