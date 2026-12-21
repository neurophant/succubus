// SPDX-License-Identifier: MIT

package generator

import (
	"fmt"
	"io"
	"testing"
)

func BenchmarkGenerate(b *testing.B) {
	var subjects []struct {
		label string
		br    BloatRequest
	}
	for _, name := range Kinds() {
		for _, kb := range documentSizes {
			// Both kinds of a loose object are measured: their contents are made differently.
			names := []string{name}
			if name == "git_object" {
				names = []string{"git_object(tree)", "git_object(commit)"}
			}
			for _, label := range names {
				br := request(name, kb, 7)
				if label == "git_object(tree)" {
					br.Hash = treeName
				}
				subjects = append(subjects, struct {
					label string
					br    BloatRequest
				}{fmt.Sprintf("%s/%dKB", label, kb), br})
			}
		}
	}

	for _, subject := range subjects {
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
