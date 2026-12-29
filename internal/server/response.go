// SPDX-License-Identifier: MIT

package server

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/generator"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/tarpit"
	"github.com/neurophant/succubus/internal/tokens"
)

// plainText is the content type of plain text: of an inline body of a state that names
// none, of robots.txt and of the health of the run.
const plainText = "text/plain; charset=utf-8"

// contentPolicy is what an answer in HTML allows its client to run: a script of the page's
// own origin alone.
const contentPolicy = "script-src 'self'"

// errNoBudget says that no memory was set aside for a body in the time a body waits.
var errNoBudget = errors.New("no memory for the body in the time a body waits")

// build makes the answer of a step: the status, the headers and the body of its state,
// every template rendered from the seed of the step, and the pauses stated as the tarpit
// takes them; it tells too the sort of the content of the body, for the estimate of its
// tokens. A generated body holds memory from the limits until the function released with
// the answer is called.
func (s *set) build(r *http.Request, req *scenario.Request, ip string, step *engine.Step, now time.Time) (*tarpit.Response, tokens.Kind, func(), error) {
	state := step.State
	raw := state.Reflect == scenario.Raw
	in := s.facts(r, req, ip, step, step.Seed, now)
	in.Raw = raw
	renderer := generator.NewRenderer(in)

	contentType := plainText
	if state.Bloat != nil {
		contentType = generator.ContentType(state.Bloat.Kind)
	}
	header := make(http.Header, len(state.Headers))
	for name, value := range state.Headers {
		// A value of a header is rendered as it stands: the renderer strips what would
		// break the line of a header, and nothing in a header is escaped for a document.
		rendered, err := renderer.Render("", value)
		if err != nil {
			return nil, 0, nil, err
		}
		if http.CanonicalHeaderKey(name) == "Content-Type" {
			contentType = string(rendered)
			continue
		}
		header.Set(name, string(rendered))
	}
	header.Set("Content-Type", contentType)
	policy(header, contentType)
	if raw {
		// A state that reflects the payload raw answers without a policy of content: the
		// scenario asked for a page that lets its scripts run.
		header.Del("Content-Security-Policy")
	}

	release := func() {}
	var body []byte
	switch {
	case state.Bloat != nil:
		br, err := documentRequest(in, renderer, state.Bloat, step.Seed, step.Visit)
		if err != nil {
			return nil, 0, nil, err
		}
		body, release, err = s.document(r.Context(), br)
		if err != nil {
			return nil, 0, nil, err
		}
	default:
		rendered, err := renderer.Render(contentType, *state.Body)
		if err != nil {
			return nil, 0, nil, err
		}
		body = rendered
	}

	resp := &tarpit.Response{Status: state.Status, Header: header, Body: body, Delay: window(state.DelayMS)}
	if state.Stream != nil {
		resp.Stream = &tarpit.Stream{ChunkBytes: state.Stream.ChunkBytes, ChunkDelay: window(state.Stream.ChunkDelayMS)}
	}
	return resp, contentKind(state, contentType), release, nil
}

// facts is what one response of a step is rendered from — an answer of its state, or a
// message of its stream: the host and the scheme the request was sent by, the address it
// came from, the
// payload as the guard that matched extracted it, the number of the visit, the domains the
// invented hosts stand under and the seed of the names of the labyrinth — from the seed and
// the moment given.
func (s *set) facts(r *http.Request, req *scenario.Request, ip string, step *engine.Step, seed uint64, now time.Time) generator.RenderInput {
	return generator.RenderInput{
		Seed:       seed,
		SiteSeed:   step.SiteSeed,
		Now:        now,
		Host:       r.Host,
		Scheme:     scheme(r, s.trusted),
		RemoteAddr: ip,
		Payload:    scenario.Payload(step.Guard, req),
		Visit:      step.Visit,
		VisitNext:  step.VisitNext,
		Domains:    s.domains,
	}
}

// documentRequest returns what the generator needs to make the document of a bloat: its
// sort, its size, its seeds — the one of the answer and the one of the names of its
// labyrinth — its number as a part of what the labyrinth serves, its moment and the domains
// of its invented hosts, taken from the facts of the answer, with the bait rendered by the
// renderer of the answer.
func documentRequest(in generator.RenderInput, renderer *generator.Renderer, bloat *scenario.Bloat, seed uint64, part int) (generator.BloatRequest, error) {
	bait, err := renderer.Render("", bloat.Bait)
	if err != nil {
		return generator.BloatRequest{}, err
	}
	if len(bait) > scenario.BaitMaxBytes {
		return generator.BloatRequest{}, fmt.Errorf("the bait renders to %d bytes, over the %d the format allows", len(bait), scenario.BaitMaxBytes)
	}
	br := generator.BloatRequest{
		Kind:     bloat.Kind,
		MinKB:    bloat.SizeKB.Min,
		MaxKB:    bloat.SizeKB.Max,
		Seed:     seed,
		SiteSeed: in.SiteSeed,
		Now:      in.Now,
		Part:     part,
		Bait:     string(bait),
		Domains:  in.Domains,
	}
	return br, nil
}

// document makes a document under the memory the limits give it: the memory is set aside
// before the document is made — waiting for it no longer than the configuration lets a
// body wait — and given back by the function returned with the document. An error says the
// document was not made: no memory came for it in time, or the generator failed.
func (s *set) document(ctx context.Context, br generator.BloatRequest) (body []byte, release func(), err error) {
	bound := int64(br.Bound())
	setAside, ok := s.limits.body(ctx, bound)
	if !ok {
		return nil, nil, errNoBudget
	}
	s.metrics.SetAside(bound)
	release = func() {
		setAside()
		s.metrics.Released(bound)
	}
	var buf bytes.Buffer
	if _, err = generator.Generate(&buf, br); err != nil {
		release()
		return nil, nil, err
	}
	return buf.Bytes(), release, nil
}

// contentKind says of which sort of content the body of a state is, as far as its tokens
// go: the sort of the document it generates or, for an inline body, JSON or text by its
// content type.
func contentKind(state *scenario.State, contentType string) tokens.Kind {
	if state.Bloat != nil {
		if kind, known := tokens.Parse(state.Bloat.Kind); known {
			return kind
		}
	}
	if mediaType, _, err := mime.ParseMediaType(contentType); err == nil && mediaType == "application/json" {
		return tokens.JSON
	}
	return tokens.Text
}

// window turns a range of milliseconds into the span of time the tarpit draws a pause from.
func window(rangeMS scenario.Range) tarpit.Window {
	return tarpit.Window{
		Least: max(time.Duration(rangeMS.Min), 0) * time.Millisecond,
		Most:  max(time.Duration(rangeMS.Max), 0) * time.Millisecond,
	}
}

// policy sets the policy of an answer in HTML: one that lets a script of the page's own
// origin alone run. An answer carries no header of the tarpit's own beside it: the type of
// its content and the headers its state names, as a client expects them from the service
// the state stands for.
func policy(header http.Header, contentType string) {
	if strings.HasPrefix(contentType, "text/html") {
		header.Set("Content-Security-Policy", contentPolicy)
	}
}
