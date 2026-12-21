// SPDX-License-Identifier: MIT

package main

import (
	"cmp"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/pkoukk/tiktoken-go"
	"golang.org/x/sync/errgroup"

	"github.com/neurophant/succubus/internal/tokens"
)

// place tells the groups apart: a sort of content, a size and a tokenizer.
type place struct {
	kind      tokens.Kind
	kilobytes int // the size of a generated document; none for an inline body
	encoding  string
}

// group is what was counted at one place: per body, the estimate over the real count, and
// the bytes of the body per its real token.
type group struct {
	place
	ratios  []float64
	density []float64
}

// count counts the tokens of every body with every tokenizer named, the bodies side by
// side, and returns what was counted at every place, in the order of their places.
func count(samples []sample, encodings []string) ([]group, error) {
	codecs := make(map[string]*tiktoken.Tiktoken, len(encodings))
	for _, name := range encodings {
		codec, err := tiktoken.GetEncoding(name)
		if err != nil {
			return nil, fmt.Errorf("the tokenizer %s: %w", name, err)
		}
		codecs[name] = codec
	}

	var (
		mu      sync.Mutex
		index   = map[place]*group{}
		workers errgroup.Group
	)
	workers.SetLimit(runtime.GOMAXPROCS(0))
	for _, s := range samples {
		workers.Go(func() error {
			for _, name := range encodings {
				counted := len(codecs[name].EncodeOrdinary(string(s.body)))
				mu.Lock()
				key := place{kind: s.kind, kilobytes: s.kilobytes, encoding: name}
				g, known := index[key]
				if !known {
					g = &group{place: key, ratios: []float64{}, density: []float64{}}
					index[key] = g
				}
				g.ratios = append(g.ratios, float64(tokens.Estimate(s.kind, uint64(len(s.body))))/float64(counted))
				g.density = append(g.density, float64(len(s.body))/float64(counted))
				mu.Unlock()
			}
			return nil
		})
	}
	if err := workers.Wait(); err != nil {
		return nil, err
	}

	groups := make([]group, 0, len(index))
	for _, g := range index {
		groups = append(groups, *g)
	}
	slices.SortFunc(groups, func(a, b group) int {
		return cmp.Or(
			cmp.Compare(a.kind, b.kind),
			cmp.Compare(a.kilobytes, b.kilobytes),
			strings.Compare(a.encoding, b.encoding),
		)
	})
	return groups, nil
}
