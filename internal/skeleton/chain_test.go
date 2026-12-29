// SPDX-License-Identifier: MIT

package skeleton

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/scenario"
)

// release is the scenarios of the release as their bytes, in the order of their directory.
func release(t *testing.T) []scenario.Source {
	t.Helper()
	files, err := scenario.Files(filepath.Join("..", "..", "scenarios"))
	require.NoError(t, err)
	var sources []scenario.Source
	for _, file := range files {
		data, err := os.ReadFile(file) //nolint:gosec // the path is a file of the repository
		require.NoError(t, err)
		sources = append(sources, scenario.Source{Name: filepath.Base(file), Data: data})
	}
	return sources
}

// baitOf is the bait of a state of a loaded scenario: the one of its document, or the one of
// the first document of its stream.
func baitOf(t *testing.T, sc *scenario.Scenario, state string) string {
	t.Helper()
	target := sc.States[state]
	require.NotNil(t, target, "%s has the state %s", sc.ID, state)
	if target.Bloat != nil {
		return target.Bloat.Bait
	}
	require.NotNil(t, target.WS, "%s carries a document in %s", sc.ID, state)
	for _, message := range target.WS.Messages {
		if message.Bloat != nil {
			return message.Bloat.Bait
		}
	}
	require.FailNow(t, "no document in the stream", "%s: %s", sc.ID, state)
	return ""
}

func TestChain(t *testing.T) {
	sources := release(t)
	before := make([]string, len(sources))
	for i, source := range sources {
		before[i] = string(source.Data)
	}

	chain, err := Ring(sources, releaseLimits)
	require.NoError(t, err)

	// Two labyrinths of the release stand out: one has no route that names a path, the other
	// no document with a bait.
	assert.Len(t, chain.Skipped, 2)
	assert.True(t, strings.HasPrefix(chain.Skipped[0], "env-leak: no route names a path to enter by"), chain.Skipped[0])
	assert.True(t, strings.HasPrefix(chain.Skipped[1], "xss-search: no state carries a document with a bait"), chain.Skipped[1])
	assert.Empty(t, chain.Set.Warnings, "the ring loads with no warning")

	// The ring: each labyrinth leads on from its deepest document to the entrance of the next,
	// and the last to the first.
	require.Len(t, chain.Files, 6)
	assert.Equal(t, []Link{
		{"api-sqli-maze", "s6_download", "idor-api", "/api/orders"},
		{"idor-api", "o3_journal", "path-traversal", "/files/download"},
		{"path-traversal", "t3_log", "spring-actuator", "/actuator/"},
		{"spring-actuator", "a2_env", "wp-sqli-trap", "/wp-login.php"},
		{"wp-sqli-trap", "w10_backup", "ws-chat", "/notifications"},
		{"ws-chat", "ws_stream", "api-sqli-maze", "/api/v2/internal/debug/config"},
	}, chain.Links)
	for i, source := range sources {
		assert.Equal(t, before[i], string(source.Data), "the bytes given stay: %s", source.Name)
	}

	// The walk: the line of each labyrinth names a path its next labyrinth routes, and the
	// walk comes back to where it began.
	byID := map[string]*scenario.Scenario{}
	for _, sc := range chain.Set.Scenarios {
		byID[sc.ID] = sc
	}
	assert.Len(t, byID, len(chain.Files))
	at := chain.Links[0].Scenario
	for range chain.Links {
		var link Link
		for _, candidate := range chain.Links {
			if candidate.Scenario == at {
				link = candidate
			}
		}
		bait := baitOf(t, byID[at], link.State)
		require.True(t, strings.HasSuffix(bait, wayOn+link.Entry), "%s, %s: %q leads to %q", at, link.State, bait, link.Entry)

		next := byID[link.To]
		require.NotNil(t, next, "%s is in the ring", link.To)
		routed := false
		for _, route := range next.Routes {
			if route.When.M != nil && (route.When.M.Path == link.Entry || route.When.M.PathPrefix == link.Entry) {
				routed = true
			}
		}
		assert.True(t, routed, "%q is a path %s is entered by", link.Entry, link.To)
		at = link.To
	}
	assert.Equal(t, chain.Links[0].Scenario, at, "the ring closes")
}

// A ring of two labyrinths written for the test: the first with a bait as long as the limit
// admits, the second with a short entrance and a longer one.
const (
	entranceA = "/a"
	entranceB = "/bee/entry"
)

// longBait leaves room for ten bytes of the line a ring appends to it.
func longBait() string { return strings.Repeat("0123456789", 31) }

func leader(id, entry, bait string) scenario.Source {
	return scenario.Source{Name: id + ".yaml", Data: []byte(`id: ` + id + `
name: "` + id + `"
routes:
  - when: { path: ` + entry + ` }
    goto: deep
states:
  deep:
    depth: 1
    headers: { Content-Type: "text/plain; charset=utf-8" }
    bloat: { kind: app_log, size_kb: 16, bait: "` + bait + `" }
`)}
}

func TestChain_BaitPastTheLimitRefusesTheRing(t *testing.T) {
	require.Len(t, longBait(), scenario.BaitMaxBytes-10, "the bait leaves room for ten bytes of the line")

	// A line of ten bytes fits to the limit: the ring closes.
	chain, err := Ring([]scenario.Source{leader("long-one", entranceA, longBait()), leader("short-two", "/b", "the log of two")}, releaseLimits)
	require.NoError(t, err)
	assert.Len(t, chain.Files, 2)

	// A longer entrance grows the bait past the limit: the ring is refused whole.
	chain, err = Ring([]scenario.Source{leader("long-one", entranceA, longBait()), leader("short-two", entranceB, "the log of two")}, releaseLimits)
	require.Error(t, err)
	assert.Nil(t, chain)
	assert.ErrorContains(t, err, "the ring does not load: long-one.yaml:10: E12: long-one: state deep: bait is "+
		strconv.Itoa(len(longBait())+len(wayOn)+len(entranceB))+" bytes even without its placeholders, over the limit of 320")
}

func TestChain_OfOneAndOfNone(t *testing.T) {
	// One labyrinth leads back to its own entrance.
	chain, err := Ring([]scenario.Source{leader("solo", entranceA, "part one")}, releaseLimits)
	require.NoError(t, err)
	assert.Equal(t, []Link{{"solo", "deep", "solo", entranceA}}, chain.Links)
	assert.True(t, strings.HasSuffix(baitOf(t, chain.Set.Scenarios[0], "deep"), wayOn+entranceA))

	// A file that is no scenario of its own refuses the ring before anything is built.
	broken := scenario.Source{Name: "broken.yaml", Data: []byte("just words\n")}
	chain, err = Ring([]scenario.Source{leader("solo", entranceA, "part one"), broken}, releaseLimits)
	require.Error(t, err)
	assert.Nil(t, chain)
	assert.ErrorContains(t, err, "broken.yaml stands in no ring, it is no scenario of its own: broken.yaml:1: yaml: a scenario file is a mapping")

	// Nothing to chain stands in no ring.
	_, err = Ring(nil, releaseLimits)
	require.ErrorIs(t, err, errNoneToChain)
}

// TestChain_LeftOutByTheLimits reads a labyrinth the limits leave out of the set — one that
// reflects raw where the limits forbid it: it stands out of the ring, named with what the
// check said of it, and the rest of the ring closes without it.
func TestChain_LeftOutByTheLimits(t *testing.T) {
	raw := scenario.Source{Name: "raw.yaml", Data: []byte(`id: raw
name: "The raw"
routes:
  - when: { path: /raw }
    goto: deep
states:
  deep:
    depth: 0
    headers: { Content-Type: "text/html; charset=utf-8" }
    reflect: raw
    body: "{{payload}}"
`)}
	limits := releaseLimits
	limits.AllowRaw = false

	chain, err := Ring([]scenario.Source{leader("plain", entranceA, "part one"), raw}, limits)
	require.NoError(t, err)
	assert.Len(t, chain.Files, 1)
	assert.Equal(t, []Link{{"plain", "deep", "plain", entranceA}}, chain.Links)
	require.Len(t, chain.Skipped, 1)
	assert.True(t, strings.HasPrefix(chain.Skipped[0],
		"raw.yaml: the limits leave it out of the set, and it stands out of the ring: "), chain.Skipped[0])
	assert.Contains(t, chain.Skipped[0], "W6", "named with what the check said of it")
}
