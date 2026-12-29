// SPDX-License-Identifier: MIT

package server

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// siteLabyrinth is a labyrinth that names itself in every state — by one name, and by a
// second of its own — beside a fake value: what the test reads out of its answers.
func siteLabyrinth(id, prefix string) string {
	return "id: " + id + "\nname: \"The names of " + id + "\"\n" +
		"routes:\n" +
		"  - when: { path: " + prefix + "/a }\n" +
		"    goto: a\n" +
		"  - when: { path: " + prefix + "/b }\n" +
		"    goto: b\n" +
		"states:\n" +
		"  a:\n" +
		"    body: \"site={{site.domain}} second={{site.domain.2}} fake={{fake.domain}}\"\n" +
		"  b:\n" +
		"    body: \"before={{site.name}} site={{site.domain}} fake={{fake.name}}\"\n"
}

// siteField is a key and its value in an answer of the labyrinth above.
var siteField = regexp.MustCompile(`(\w+)=(\S+)`)

// soleValue returns the one value a set holds.
func soleValue(values map[string]bool) string {
	for value := range values {
		return value
	}
	return ""
}

// TestSiteNames is the names of a labyrinth in the answers of the server: one value in every
// answer of the labyrinth — over every session, every state, every visit and a reload — while
// the fake values are drawn anew by every answer; another labyrinth carries other names.
func TestSiteNames(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "names.yaml"), []byte(siteLabyrinth("names", "/names")), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "other.yaml"), []byte(siteLabyrinth("other", "/other")), 0o600))
	cfg := testConfig()
	h, _ := newHandler(t, cfg, dir)

	// Every value a key of a labyrinth's answers carried: by labyrinth and key.
	seen := map[string]map[string]bool{}
	another := func(r *http.Request) { r.RemoteAddr = "203.0.113.8:1234" }
	walk := func() {
		for _, client := range []func(*http.Request){nil, another} {
			for _, target := range []string{"/names/a", "/names/b", "/names/a", "/other/a", "/other/b"} {
				var set []func(*http.Request)
				if client != nil {
					set = append(set, client)
				}
				res := serve(t, h, http.MethodGet, target, set...)
				require.Equal(t, http.StatusOK, res.Code, target)
				labyrinth := strings.SplitN(target, "/", 3)[1]
				for _, found := range siteField.FindAllStringSubmatch(res.Body.String(), -1) {
					key := labyrinth + "/" + found[1]
					if seen[key] == nil {
						seen[key] = map[string]bool{}
					}
					seen[key][found[2]] = true
				}
			}
		}
	}
	walk()
	require.NoError(t, h.Reload(testConfig(), scenarios(t, cfg, dir)))
	walk()

	for _, labyrinth := range []string{"names", "other"} {
		for _, name := range []string{"site", "second", "before"} {
			assert.Len(t, seen[labyrinth+"/"+name], 1, "%s {{site.…}}: one value over every session, state, visit and the reload", labyrinth)
		}
		assert.NotEqual(t, soleValue(seen[labyrinth+"/site"]), soleValue(seen[labyrinth+"/second"]), "a suffix gives a name a value of its own")
		assert.Greater(t, len(seen[labyrinth+"/fake"]), 1, "the fake values are drawn anew by every answer")
	}
	assert.NotEqual(t, soleValue(seen["names/site"]), soleValue(seen["other/site"]), "another labyrinth, other names")
}
