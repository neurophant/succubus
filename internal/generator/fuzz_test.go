// SPDX-License-Identifier: MIT

package generator

import (
	"encoding/json"
	"html"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func FuzzRender(f *testing.F) {
	f.Add("{{payload}}", "1 UNION SELECT", "application/json", uint64(1))
	f.Add("{{fake.uuid}} {{payload}}", "<script>\r\n\x00", "text/html", uint64(2))
	f.Add(`{"q":"{{payload}}"`, "a\":\"b", "application/vnd.api+json; charset=utf-8", uint64(3))
	f.Add("{{payload}}", "\xff\xfe", "", uint64(4))
	f.Add("{{{{payload}}}}", "ж", "text/html", uint64(5))
	f.Fuzz(func(t *testing.T, template, payload, contentType string, seed uint64) {
		renderer := NewRenderer(RenderInput{Seed: seed, Now: time.Unix(0, 0), Payload: payload})

		// A template of any shape renders or names its unknown placeholder; it never panics.
		if _, err := renderer.Render(contentType, template); err != nil {
			require.ErrorContains(t, err, "is not one the renderer knows")
		}

		// Whatever the payload, a part closes around the rendered value.
		out, err := renderer.Render("application/json", `["{{payload}}"]`)
		require.NoError(t, err)
		assert.True(t, json.Valid(out), "the payload breaks no JSON string: %q", out)

		out, err = renderer.Render("text/html", "<p>{{payload}}</p>")
		require.NoError(t, err)
		assert.Equal(t, "<p>"+html.EscapeString(Sanitize(payload))+"</p>", string(out))

		out, err = renderer.Render("", "{{payload}}")
		require.NoError(t, err)
		assert.True(t, utf8.ValidString(string(out)))
		assert.LessOrEqual(t, len(out), payloadMaxBytes)
		for _, r := range string(out) {
			assert.False(t, unicode.IsControl(r), "%q stays in the payload", r)
		}
	})
}
