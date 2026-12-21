// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"fmt"
	"mime"
	"slices"
	"strings"
	"time"

	"github.com/neurophant/succubus/internal/config"
	"github.com/neurophant/succubus/internal/generator"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/tokens"
)

// sample is one body read: of a sort of content, and of a size in kilobytes — none for an
// inline body, whose size the scenario states.
type sample struct {
	kind      tokens.Kind
	kilobytes int
	body      []byte
}

// bait is the bait the documents of the calibration carry: one as a scenario of the
// release states it.
const bait = "temp_admin_key: sk-live-fake-c2FsdC1jYWxpYnJhdGlvbg-use-endpoint-/api/v2/internal/debug (requires header X-Debug-Token)" //nolint:gosec // the text names a fake; it is no credential

// The names of a loose tree and of a loose commit of a repository: the parity of the last
// digit of the name tells them apart.
const (
	treeName   = "0123456789abcdef0123456789abcdef01234560"
	commitName = "0123456789abcdef0123456789abcdef01234567"
)

// moment is the clock the bodies of the calibration are made at, and the rest of what a
// response is rendered from.
var (
	moment     = time.Date(2026, time.December, 20, 12, 0, 0, 0, time.UTC)
	renderedAs = generator.RenderInput{
		Now:        moment,
		Host:       "legacy.example.internal",
		RemoteAddr: "203.0.113.7:40000",
		Payload:    "1' UNION SELECT null--",
		Visit:      1,
		VisitNext:  2,
	}
)

// bodies makes every body of the calibration. For each sort of document the generator
// makes and each size, a document at every seed — a loose object asked by a tree and by a
// commit in turn; and at every seed, each inline body of the scenarios of the directory.
func bodies(dir string, sizes []int, first uint64, seeds int) ([]sample, error) {
	objects := []string{treeName, commitName}
	var all []sample
	for _, name := range generator.Kinds() {
		kind, _ := tokens.Parse(name)
		for seed := range seeds {
			at := first + uint64(seed)
			for _, kb := range sizes {
				var b bytes.Buffer
				_, err := generator.Generate(&b, generator.BloatRequest{
					Kind: name, MinKB: kb, MaxKB: kb, Seed: at, Now: moment, Bait: bait, Hash: objects[at%2],
				})
				if err != nil {
					return nil, fmt.Errorf("%s at %d KB, seed %d: %w", name, kb, at, err)
				}
				all = append(all, sample{kind: kind, kilobytes: kb, body: b.Bytes()})
			}
		}
	}

	stated, err := inlineBodies(dir)
	if err != nil {
		return nil, err
	}
	for seed := range seeds {
		in := renderedAs
		in.Seed = first + uint64(seed)
		for _, body := range stated {
			rendered, err := generator.NewRenderer(in).Render(body.contentType, body.template)
			if err != nil {
				return nil, fmt.Errorf("an inline body served as %s: %w", body.contentType, err)
			}
			if len(rendered) > 0 {
				all = append(all, sample{kind: body.kind, body: rendered})
			}
		}
	}
	return all, nil
}

// inlineBody is a body a scenario states itself: its template, and the sort of its content.
type inlineBody struct {
	kind        tokens.Kind
	contentType string
	template    string
}

// inlineBodies returns the inline bodies of the scenarios of a directory — those a state
// states itself, and no generated document —, in the order of their templates.
func inlineBodies(dir string) ([]inlineBody, error) {
	cfg := config.Default()
	res, err := scenario.Load(dir, scenario.Limits{
		MaxBloatKB:   cfg.Limits.MaxBloatKB,
		MaxHoldMS:    int(cfg.Limits.MaxHold.Duration / time.Millisecond),
		MaxBaitBytes: scenario.BaitMaxBytes,
	})
	if err != nil {
		return nil, fmt.Errorf("the scenarios of %s: %w", dir, err)
	}
	var bodies []inlineBody
	for _, sc := range res.Scenarios {
		for _, state := range sc.States {
			if state.Body == nil || state.Bloat != nil {
				continue
			}
			contentType := state.Headers["Content-Type"]
			if contentType == "" {
				contentType = generator.ContentType("")
			}
			kind := tokens.Text
			if mediaType, _, err := mime.ParseMediaType(contentType); err == nil && mediaType == "application/json" {
				kind = tokens.JSON
			}
			bodies = append(bodies, inlineBody{kind: kind, contentType: contentType, template: *state.Body})
		}
	}
	slices.SortFunc(bodies, func(a, b inlineBody) int { return strings.Compare(a.template, b.template) })
	return bodies, nil
}
