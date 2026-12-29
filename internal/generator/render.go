// SPDX-License-Identifier: MIT

package generator

import (
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"mime"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// payloadMaxBytes is the most of the attacker's input that a response or a log line
// carries: the owner's design decision.
const payloadMaxBytes = 256

// requestIDWidth is the width of a request identifier in hexadecimal characters: the
// owner's design decision.
const requestIDWidth = 16

// RenderInput names the facts of one response that its templates are rendered from.
type RenderInput struct {
	Seed       uint64    // the seed every random value of the response derives from
	SiteSeed   uint64    // the seed of the names of the labyrinth: the same in every answer of the labyrinth
	Now        time.Time // the moment of the response
	Host       string    // the host the request was sent to
	Scheme     string    // http, or https when the site was asked so
	RemoteAddr string    // the address the request came from
	Payload    string    // the attacker's input, as extracted from the request
	Visit      int       // the number of this visit of the state
	VisitNext  int       // the number of the next visit
	Raw        bool      // the payload is repeated as the client sent it, escaped for no type of content
	Domains    []string  // the domains the invented hosts of the response stand under
}

// placeholder matches a placeholder of a template and captures its name.
var placeholder = regexp.MustCompile(`\{\{([^{}]*)\}\}`)

// independent is the suffix that gives a name a value of its own: {{fake.uuid.2}}.
var independent = regexp.MustCompile(`\.\d+$`)

// Renderer renders the templates of one response — the values of its headers and its
// body — from the facts and the seed of the response. A name keeps one value across all
// of them, and every random value is a function of the seed, so the same seed renders the
// same bytes. The names of the labyrinth, under "site.", are drawn from the seed of the
// labyrinth: the same in every answer of it.
type Renderer struct {
	in    RenderInput
	fake  Fake
	site  siteNames
	base  string // the attacker's input, cut and without control characters
	value map[string]string
}

// NewRenderer returns the renderer of one response.
func NewRenderer(in RenderInput) *Renderer {
	return &Renderer{
		in:    in,
		fake:  NewFake(in.Seed, in.Now, in.Domains),
		site:  newSiteNames(in.SiteSeed, in.Now, in.Domains),
		base:  Sanitize(in.Payload),
		value: map[string]string{},
	}
}

// Render returns the template with every placeholder replaced by its value. contentType
// is the media type of what is rendered, which decides how the attacker's payload is
// escaped unless the input asks for it raw; a header value is rendered with it empty and
// escapes nothing.
func (r *Renderer) Render(contentType, template string) ([]byte, error) {
	var errs []error
	out := placeholder.ReplaceAllStringFunc(template, func(found string) string {
		value, err := r.valueOf(found[2:len(found)-2], contentType)
		if err != nil {
			errs = append(errs, err)
		}
		return value
	})
	return []byte(out), errors.Join(errs...)
}

// valueOf returns the value a placeholder name stands for in this response, drawing it
// at its first use and keeping it for the next ones. The payload alone is not kept: its
// escaping belongs to the part it is rendered into.
func (r *Renderer) valueOf(name, contentType string) (string, error) {
	bare := independent.ReplaceAllString(name, "")
	if bare == "payload" {
		if r.in.Raw {
			return r.base, nil
		}
		return escape(r.base, contentType), nil
	}
	if value, kept := r.value[name]; kept {
		return value, nil
	}
	value, err := r.draw(name)
	if err != nil {
		return "", err
	}
	r.value[name] = value
	return value, nil
}

// values are the values a placeholder asks for by its own name, each drawn from the
// renderer; the fake values come under "fake.", and an address among them — a login of the
// response at the domain of the labyrinth.
var values = map[string]func(*Renderer) string{
	"request_id":  func(r *Renderer) string { return fmt.Sprintf("%0*x", requestIDWidth, r.fake.Word()) },
	"host":        func(r *Renderer) string { return r.in.Host },
	"origin":      func(r *Renderer) string { return r.in.Scheme + "://" + r.in.Host },
	"remote_addr": func(r *Renderer) string { return r.in.RemoteAddr },
	"now_rfc3339": func(r *Renderer) string { return r.in.Now.UTC().Format(time.RFC3339) },
	"now_unix":    func(r *Renderer) string { return strconv.FormatInt(r.in.Now.Unix(), 10) },
	"visit":       func(r *Renderer) string { return strconv.Itoa(r.in.Visit) },
	"visit_next":  func(r *Renderer) string { return strconv.Itoa(r.in.VisitNext) },
	"fake." + addressKind: func(r *Renderer) string {
		domain, _ := r.site.Value("site.domain")
		return r.fake.Username() + "@" + domain
	},
}

// PlaceholderNames returns every name a placeholder can carry: the payload, the values
// of a response, each fake value under "fake." and each name of a labyrinth under "site.".
func PlaceholderNames() []string {
	names := []string{"payload"}
	for name := range values {
		names = append(names, name)
	}
	for kind := range fakeKinds {
		names = append(names, "fake."+kind, "site."+kind)
	}
	names = append(names, "site."+addressKind)
	slices.Sort(names)
	return names
}

// draw returns the value of a name. The values of a response and the fake values are drawn
// by the name without its suffix; a name of the labyrinth is drawn by its whole name, so that
// its suffix makes it a name of its own.
func (r *Renderer) draw(name string) (string, error) {
	bare := independent.ReplaceAllString(name, "")
	if value, known := values[bare]; known {
		return value(r), nil
	}
	if kind, isFake := strings.CutPrefix(bare, "fake."); isFake {
		if value, known := r.fake.Value(kind); known {
			return value, nil
		}
	}
	if strings.HasPrefix(name, "site.") {
		if value, known := r.site.Value(name); known {
			return value, nil
		}
	}
	return "", fmt.Errorf("placeholder %q is not one the renderer knows", name)
}

// Sanitize makes the attacker's input fit to be repeated. A control character and a
// line break become a space, a byte that is no part of a character becomes the
// replacement character, and nothing beyond the limit is kept, the cut falling on the
// boundary of a character.
func Sanitize(payload string) string {
	plain := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '\u2028' || r == '\u2029' {
			return ' '
		}
		return r
	}, payload)
	if len(plain) <= payloadMaxBytes {
		return plain
	}
	end := payloadMaxBytes
	for !utf8.RuneStart(plain[end]) {
		end--
	}
	return plain[:end]
}

// escape makes the sanitized input safe inside the format of a part: a JSON document
// keeps it inside the string whatever it holds, an HTML document shows it as text, and
// anything else repeats it as it is.
func escape(plain, contentType string) string {
	mediaType, _, err := mime.ParseMediaType(contentType)
	switch {
	case err != nil:
		return plain
	case mediaType == "application/json" || strings.HasSuffix(mediaType, "+json"):
		quoted, _ := json.Marshal(plain) // a string always marshals
		return string(quoted[1 : len(quoted)-1])
	case mediaType == "text/html":
		return html.EscapeString(plain)
	}
	return plain
}
