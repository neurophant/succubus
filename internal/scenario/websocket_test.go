// SPDX-License-Identifier: MIT

package scenario

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// streamed is a scenario of one state whose answer is a stream: each case of TestLoad_Stream
// changes one line of it.
const streamed = `id: fixture
name: fixture
routes:
  - when: { path: /a }
    goto: s0
states:
  s0:
    websocket:
      message_delay_ms: [100, 200]
      messages:
        - body: '{"type":"chat","user":"{{fake.username}}","text":"{{payload}}"}'
        - bloat: { kind: app_log, size_kb: 16, bait: "full log: /debug/logs" }
`

func TestLoad_Stream(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "scenario.yaml"), []byte(streamed), 0o600))
	res, err := load(t, dir, testLimits)
	require.NoError(t, err)
	require.Empty(t, res.Warnings)
	require.Len(t, res.Scenarios, 1)
	state := res.Scenarios[0].States["s0"]
	require.NotNil(t, state.WS)
	assert.Equal(t, Range{Min: 100, Max: 200}, state.WS.MessageDelayMS)
	require.Len(t, state.WS.Messages, 2)
	assert.Equal(t, `{"type":"chat","user":"{{fake.username}}","text":"{{payload}}"}`, *state.WS.Messages[0].Body)
	assert.Nil(t, state.WS.Messages[0].Bloat)
	assert.Equal(t, "app_log", state.WS.Messages[1].Bloat.Kind)
	assert.Nil(t, state.WS.Messages[1].Body)
	assert.Equal(t, 0, state.Status, "a stream answers with the switching of the protocol alone")
}

func TestLoad_Stream_Rules(t *testing.T) {
	const (
		delay  = "      message_delay_ms: [100, 200]"
		chat   = `        - body: '{"type":"chat","user":"{{fake.username}}","text":"{{payload}}"}'`
		listed = `        - bloat: { kind: app_log, size_kb: 16, bait: "full log: /debug/logs" }`
	)
	cases := []struct {
		name    string
		old     string
		instead string
		refused string // the finding after its rule and its place
	}{
		{name: "a field of an answer beside the stream", old: "    websocket:", instead: "    status: 200\n    websocket:",
			refused: "E14: fixture: state s0: a stream carries none of the fields of an answer; it carries status"},
		{name: "fields of an answer beside the stream", old: "    websocket:", instead: "    headers: { Content-Type: \"text/plain\" }\n    delay_ms: 5\n    websocket:",
			refused: "E14: fixture: state s0: a stream carries none of the fields of an answer; it carries headers, delay_ms"},
		{name: "a message with a body and a document", old: chat, instead: `        - body: "hello"` + "\n          bloat: { kind: app_log, size_kb: 16 }",
			refused: "E15: fixture: state s0: message 1: body and bloat are both set"},
		{name: "a message with neither", old: chat, instead: "        - {}",
			refused: "E15: fixture: state s0: message 1: neither body nor bloat is set"},
		{name: "no message", old: chat + "\n" + listed, instead: "",
			refused: "E15: fixture: state s0: the stream carries no message"},
		{name: "a pause over the limit of the hold", old: delay, instead: "      message_delay_ms: 6000",
			refused: "E19: fixture: state s0: message_delay_ms 6000 exceeds the hold limit of 5000"},
		{name: "a document over the limit of the configuration", old: "size_kb: 16", instead: "size_kb: 999",
			refused: "E7: fixture: state s0: message 2: size_kb 999 exceeds the limit of 64"},
		{name: "a bait with a line break", old: `bait: "full log: /debug/logs"`, instead: `bait: "full log:\n/debug/logs"`,
			refused: "E12: fixture: state s0: message 2: bait carries a line break"},
		{name: "an unknown placeholder in a message", old: "{{payload}}", instead: "{{nobody}}",
			refused: "E11: fixture: state s0: message 1: unknown placeholder {{nobody}}"},
		{name: "a field the message does not carry", old: chat, instead: `        - body: "hello"` + "\n          text: \"x\"",
			refused: "field: field text not found in type scenario.WSMessage"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Contains(t, streamed, tc.old)
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "scenario.yaml"), []byte(strings.Replace(streamed, tc.old, tc.instead, 1)), 0o600))
			_, err := load(t, dir, testLimits)
			require.Error(t, err)
			assert.ErrorContains(t, err, tc.refused)
		})
	}
}

func TestLoad_Stream_IsReachedByATransition(t *testing.T) {
	// A stream may stand behind a transition: the request that takes the transition is the one
	// the stream goes over.
	const scenario = `id: fixture
name: fixture
routes:
  - when: { path: /a }
    goto: s0
states:
  s0:
    body: "ok"
    next:
      - when: 'x'
        goto: s1
  s1:
    websocket:
      message_delay_ms: 100
      messages:
        - body: "hello"
`
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "scenario.yaml"), []byte(scenario), 0o600))
	res, err := load(t, dir, testLimits)
	require.NoError(t, err)
	require.Empty(t, res.Warnings)
	states := res.Scenarios[0].States
	assert.Equal(t, 1, states["s1"].Depth, "the stream has the depth of the state it is led from, plus one")
}

func TestLoad_Stream_NothingLeadsToIt(t *testing.T) {
	const scenario = `id: fixture
name: fixture
routes:
  - when: { path: /a }
    goto: s0
states:
  s0:
    body: "ok"
  s1:
    websocket:
      message_delay_ms: 100
      messages:
        - body: "hello"
`
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "scenario.yaml"), []byte(scenario), 0o600))
	res, err := load(t, dir, testLimits)
	require.NoError(t, err, "a warning never keeps a set from loading")
	require.Len(t, res.Warnings, 1)
	assert.Equal(t, "W1", res.Warnings[0].Rule)
	assert.Contains(t, res.Warnings[0].Message, "state s1: nothing leads to it")
}
