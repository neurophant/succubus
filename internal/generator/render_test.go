// SPDX-License-Identifier: MIT

package generator

import (
	"encoding/hex"
	"encoding/json"
	"html"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/scenario"
)

var response = RenderInput{
	Seed:       7,
	Now:        time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC),
	Host:       "api.corp.internal",
	Scheme:     "https",
	RemoteAddr: "10.0.0.7",
	Visit:      3,
	VisitNext:  4,
}

// hostile is the payload of the acceptance criterion: line breaks, ten kilobytes, HTML
// tags and JSON quotes.
var hostile = "<img src=x onerror=alert(1)>\"}\\\r\n\t" + strings.Repeat("0123456789", 1024)

func render(t *testing.T, in RenderInput, contentType, template string) string {
	t.Helper()
	out, err := NewRenderer(in).Render(contentType, template)
	require.NoError(t, err)
	return string(out)
}

func carrying(payload string) RenderInput {
	in := response
	in.Payload = payload
	return in
}

func TestRender(t *testing.T) {
	for _, tc := range []struct {
		name     string
		template string
		want     string
		wantErr  string // the text of the error; empty when none is wanted
	}{
		{name: "host", template: "{{host}}", want: "api.corp.internal"},
		{name: "origin", template: "{{origin}}", want: "https://api.corp.internal"},
		{name: "remote address", template: "{{remote_addr}}", want: "10.0.0.7"},
		{name: "moment in RFC 3339", template: "{{now_rfc3339}}", want: "2026-01-02T03:04:05Z"},
		{name: "moment in seconds", template: "{{now_unix}}", want: "1767323045"},
		{name: "visits", template: "visit {{visit}} of {{visit_next}}", want: "visit 3 of 4"},
		{name: "text around a placeholder", template: "Host: {{host}}!", want: "Host: api.corp.internal!"},
		{name: "a name empty of text is an error", template: "{{}}", wantErr: `placeholder "" is not one the renderer knows`},
		{
			name:     "an unknown name is an error with the name in it",
			template: "a {{fake.credit_card}} b",
			wantErr:  `placeholder "fake.credit_card" is not one the renderer knows`,
		},
		{name: "an unclosed brace is text", template: "{{fake.uuid", want: "{{fake.uuid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, err := NewRenderer(response).Render("", tc.template)
			if tc.wantErr != "" {
				require.EqualError(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, string(out))
		})
	}
}

func TestRender_EveryUnknownNameIsReported(t *testing.T) {
	_, err := NewRenderer(response).Render("", "{{alpha}} {{omega}}")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "alpha")
	assert.Contains(t, err.Error(), "omega")
}

func TestRender_RemembersAName(t *testing.T) {
	renderer := NewRenderer(response)
	one, err := renderer.Render("", "{{fake.uuid}} {{fake.uuid}}")
	require.NoError(t, err)
	parts := strings.Split(string(one), " ")
	require.Len(t, parts, 2)
	assert.NotEmpty(t, parts[0])
	assert.Equal(t, parts[0], parts[1])

	two, err := renderer.Render("text/html", "<b>{{fake.uuid}}</b>")
	require.NoError(t, err)
	assert.Equal(t, "<b>"+parts[0]+"</b>", string(two), "a name keeps its value across the parts of one response")
}

func TestRender_SuffixGivesAnIndependentValue(t *testing.T) {
	parts := strings.Split(render(t, response, "", "{{fake.uuid}}|{{fake.uuid.2}}|{{fake.uuid.2}}"), "|")
	require.Len(t, parts, 3)
	assert.NotEqual(t, parts[0], parts[1])
	assert.Equal(t, parts[1], parts[2])
	assert.NotEqual(t, parts[1], render(t, response, "", "{{fake.uuid.3}}"))
}

// TestRender_Domains is the domains of the invented hosts in a rendered body: set in the
// facts of the response, every host and every address of a placeholder stands under one of
// them; none set, under the zones that are not delegated. The same facts render the same
// bytes.
func TestRender_Domains(t *testing.T) {
	const template = "{{fake.domain}} {{fake.email}} {{fake.domain.2}} {{fake.email.2}}"
	given := []string{"corp.example.com", "internal.example.net"}

	hostsOf := func(body string) []string {
		var hosts []string
		for _, field := range strings.Fields(body) {
			if _, host, found := strings.Cut(field, "@"); found {
				field = host
			}
			hosts = append(hosts, field)
		}
		return hosts
	}

	for seed := uint64(1); seed <= seedCount; seed++ {
		in := response
		in.Seed = seed
		in.Domains = given
		body := render(t, in, "", template)
		hosts := hostsOf(body)
		require.Len(t, hosts, 4)
		for _, host := range hosts {
			assertHostUnder(t, host, given...)
		}
		assert.Equal(t, body, render(t, in, "", template), "seed %d", seed)

		in.Domains = nil
		for _, host := range hostsOf(render(t, in, "", template)) {
			assertHostUnder(t, host)
		}
	}
}

func TestRender_RequestID(t *testing.T) {
	out := render(t, response, "", "{{request_id}} {{request_id}}")
	first, second, _ := strings.Cut(out, " ")
	assert.Len(t, first, requestIDWidth)
	_, err := hex.DecodeString(first)
	require.NoError(t, err, "the identifier is hexadecimal")
	assert.Equal(t, first, second)

	other := response
	other.Seed++
	assert.NotEqual(t, first, render(t, other, "", "{{request_id}}"), "a response gets its own identifier")
}

func TestRender_SameSeedRendersTheSameBytes(t *testing.T) {
	const template = "{{request_id}} {{fake.uuid}} {{fake.email}} {{fake.jwt}}"
	first := render(t, response, "application/json", template)
	assert.Equal(t, first, render(t, response, "application/json", template))

	other := response
	other.Seed++
	assert.NotEqual(t, first, render(t, other, "application/json", template))
}

func TestRender_Payload(t *testing.T) {
	in := carrying(hostile)
	plain := Sanitize(hostile)
	require.LessOrEqual(t, len(plain), payloadMaxBytes)
	assert.True(t, utf8.ValidString(plain))
	for _, r := range plain {
		assert.False(t, unicode.IsControl(r), "%q stays in the payload", r)
	}

	for _, contentType := range []string{"", "text/plain; charset=utf-8"} {
		assert.Equal(t, plain, render(t, in, contentType, "{{payload}}"), "content type %q", contentType)
	}

	out := render(t, in, "text/html", "<p>{{payload}}</p>")
	assert.Equal(t, "<p>"+html.EscapeString(plain)+"</p>", out)
	assert.NotContains(t, out, "<img")

	for _, contentType := range []string{"application/json", "application/vnd.api+json; charset=utf-8"} {
		out := render(t, in, contentType, `{"q":"{{payload}}","ok":true}`)
		var document struct {
			Q  string `json:"q"`
			OK bool   `json:"ok"`
		}
		require.NoError(t, json.Unmarshal([]byte(out), &document), "content type %q", contentType)
		assert.Equal(t, plain, document.Q)
		assert.True(t, document.OK, "the payload opens no field of its own")
	}
}

func TestRender_Raw(t *testing.T) {
	const template = `<input value="{{payload}}"> {{payload}}`
	const script = `<script>alert(1)</script>`
	in := carrying(script)
	assert.Equal(t, `<input value="&lt;script&gt;alert(1)&lt;/script&gt;"> &lt;script&gt;alert(1)&lt;/script&gt;`,
		render(t, in, "text/html", template), "without the flag the payload is escaped")

	in.Raw = true
	assert.Equal(t, `<input value="<script>alert(1)</script>"> <script>alert(1)</script>`,
		render(t, in, "text/html", template), "the flag repeats the payload as it came")

	// The making-safe of the payload stays: a control character becomes a space, and nothing
	// past the limit is kept.
	in.Payload = "<b>\r\n\t</b>"
	assert.Equal(t, "<b>   </b>", render(t, in, "text/html", "{{payload}}"))
	in.Payload = script + strings.Repeat("x", 1024)
	assert.Len(t, render(t, in, "text/html", "{{payload}}"), payloadMaxBytes)
}

func TestRender_PayloadIsCutOnACharacter(t *testing.T) {
	const two = "ж" // two bytes in UTF-8
	payload := strings.Repeat(two, payloadMaxBytes)
	out := render(t, carrying(payload), "", "{{payload}}")
	assert.True(t, utf8.ValidString(out))
	assert.True(t, strings.HasPrefix(payload, out), "the cut keeps the beginning")
	assert.Len(t, out, payloadMaxBytes)
	assert.Len(t, []rune(out), payloadMaxBytes/len(two))
}

func TestSanitize_InvalidByte(t *testing.T) {
	assert.Equal(t, "\uFFFDabc", Sanitize("\xffabc"))
}

func TestPlaceholders_AgreeWithScenario(t *testing.T) {
	known := map[string]bool{}
	for _, name := range PlaceholderNames() {
		known[name] = true
	}
	assert.Equal(t, scenario.Placeholders, known)

	renderer := NewRenderer(carrying(hostile))
	for name := range scenario.Placeholders {
		out, err := renderer.Render("application/json", "{{"+name+"}}")
		require.NoError(t, err, name)
		assert.NotEmpty(t, out, name)
	}
}
