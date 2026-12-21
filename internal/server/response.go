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

// contentPolicy is what an answer in HTML allows its client to run: nothing of it.
const contentPolicy = "default-src 'none'"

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
	in := facts(r, req, ip, step, step.Seed, now)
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
	hygiene(header, contentType)
	if raw {
		// A state that reflects the payload raw answers without a policy of content: the
		// scenario asked for a page that lets its scripts run. Sniffing stays off.
		header.Del("Content-Security-Policy")
	}

	release := func() {}
	var body []byte
	switch {
	case state.Bloat != nil:
		br, err := documentRequest(renderer, state.Bloat, step.Seed, now, req.Path)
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
// message of its stream: the host the request was sent to, the address it came from, the
// payload as the guard that matched extracted it and the number of the visit — from the seed
// and the moment given.
func facts(r *http.Request, req *scenario.Request, ip string, step *engine.Step, seed uint64, now time.Time) generator.RenderInput {
	return generator.RenderInput{
		Seed:       seed,
		Now:        now,
		Host:       r.Host,
		RemoteAddr: ip,
		Payload:    scenario.Payload(step.Guard, req),
		Visit:      step.Visit,
		VisitNext:  step.VisitNext,
	}
}

// documentRequest returns what the generator needs to make the document of a bloat: its
// sort, its size, its seed and its moment, with the bait rendered. A loose object is asked
// for by the name the path gives.
func documentRequest(renderer *generator.Renderer, bloat *scenario.Bloat, seed uint64, now time.Time, path string) (generator.BloatRequest, error) {
	bait, err := renderer.Render("", bloat.Bait)
	if err != nil {
		return generator.BloatRequest{}, err
	}
	if len(bait) > scenario.BaitMaxBytes {
		return generator.BloatRequest{}, fmt.Errorf("the bait renders to %d bytes, over the %d the format allows", len(bait), scenario.BaitMaxBytes)
	}
	br := generator.BloatRequest{
		Kind:  bloat.Kind,
		MinKB: bloat.SizeKB.Min,
		MaxKB: bloat.SizeKB.Max,
		Seed:  seed,
		Now:   now,
		Bait:  string(bait),
	}
	if bloat.Kind == "git_object" {
		br.Hash = objectName(path)
		br.Seed = engine.Seed(seed, br.Hash)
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

// objectName returns the name a path asks a loose object of a repository by: the two last
// segments of the path, the way a repository stores the digest of an object.
func objectName(path string) string {
	segments := strings.Split(strings.Trim(path, "/"), "/")
	if len(segments) < 2 {
		return segments[0]
	}
	return segments[len(segments)-2] + segments[len(segments)-1]
}

// hygiene sets what every answer carries so a client takes it for what it is: no sniffing
// of the type, and for HTML a policy that lets nothing of it run.
func hygiene(header http.Header, contentType string) {
	header.Set("X-Content-Type-Options", "nosniff")
	if strings.HasPrefix(contentType, "text/html") {
		header.Set("Content-Security-Policy", contentPolicy)
	}
}
