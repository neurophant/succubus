// SPDX-License-Identifier: MIT

package dashboard

import (
	"bytes"
	"context"
	"math"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/metrics"
)

func TestCount(t *testing.T) {
	for _, tc := range []struct {
		n    uint64
		want string
	}{
		{0, "0"},
		{999, "999"},
		{9999, "9999"},
		{10000, "10 000"},
		{1284301, "1 284 301"},
		{math.MaxUint64, "18 446 744 073 709 551 615"},
	} {
		assert.Equal(t, tc.want, count(tc.n))
	}
}

func TestSize(t *testing.T) {
	for _, tc := range []struct {
		bytes uint64
		want  string
	}{
		{0, "0 B"},
		{412, "412 B"},
		{1023, "1023 B"},
		{1024, "1.00 KiB"},
		{1536, "1.50 KiB"},
		{65536, "64.0 KiB"},
		{1023*1024 + 512, "1.00 MiB"}, // what rounds up to the step of its unit
		{4928307, "4.70 MiB"},
		{1 << 30, "1.00 GiB"},
		{1 << 40, "1.00 TiB"},
		{math.MaxUint64, "16777216 TiB"},
	} {
		assert.Equal(t, tc.want, size(tc.bytes))
	}
}

func TestClock(t *testing.T) {
	for _, tc := range []struct {
		span time.Duration
		want string
	}{
		{0, "00:00:00"},
		{-time.Second, "00:00:00"},
		{2832 * time.Second, "00:47:12"},
		{1870*time.Second + 900*time.Millisecond, "00:31:10"},
		{100*time.Hour + 59*time.Minute + 59*time.Second, "100:59:59"},
	} {
		assert.Equal(t, tc.want, clock(tc.span))
	}
}

func TestAgent(t *testing.T) {
	assert.Equal(t, "python-requests/2.32", agent("python-requests/2.32.3"), "the first characters of the agent")
	const wide = "Ж" // two bytes in UTF-8
	shown := agent(strings.Repeat(wide, agentWidth+5))
	assert.Equal(t, strings.Repeat(wide, agentWidth), shown)
	assert.True(t, len(shown) == agentWidth*len(wide), "whole characters, never a half of one")
}

// shown is the view of the tests of a frame: a run of the numbers of the plan's example.
func shown() View {
	const (
		firstSeen = 41*time.Minute + 55*time.Second // how long before the frame the first session was seen
	)
	view := View{
		StreamsActive: 5,
		Report: metrics.Report{
			Version:       "0.1.0",
			UptimeSeconds: 2*3600 + 22*60 + 7,
			Seed:          "0x9f3a71c2",
			Totals: metrics.Totals{
				Requests:        9,
				BytesSent:       4928307,
				TokensEstimated: 1284301,
				HoldSeconds:     2832.4,
				ClientAborts:    1,
				Sessions:        3,
			},
			Scenarios: []metrics.ScenarioStats{
				{
					ID:              "wp-sqli-trap",
					Requests:        9,
					BytesSent:       2341,
					TokensEstimated: 2341,
					HoldSeconds:     164,
					MaxDepthReached: 3,
					MaxDepth:        5,
					States:          map[string]uint64{"w1_index": 4, "w8_debuglog": 5},
				},
				{
					ID:              "api-sqli-maze",
					Requests:        41,
					BytesSent:       2314567,
					TokensEstimated: 712340,
					HoldSeconds:     723.1,
					MaxDepthReached: 5,
					MaxDepth:        7,
					States:          map[string]uint64{"s0_ok": 3, "s6_download": 22},
				},
			},
			Sessions: []metrics.SessionStats{{
				IP:              "203.0.113.7",
				UserAgent:       "python-requests/2.32.3",
				FirstSeen:       time.Date(2026, time.December, 20, 10, 21, 3, 0, time.UTC),
				LastSeen:        time.Date(2026, time.December, 20, 10, 21, 3, 0, time.UTC).Add(firstSeen),
				Requests:        77,
				BytesSent:       4120000,
				TokensEstimated: 1100000,
				HoldSeconds:     1870.2,
			}},
		},
	}
	return view
}

func TestFrame(t *testing.T) {
	frame := Frame(shown(), "0.1.0")
	lines := strings.Split(strings.TrimSuffix(frame, "\n"), "\n")
	for _, line := range lines {
		t.Logf("%s", line)
	}
	require.Len(t, lines, 10)
	assert.Equal(t, "   SUCCUBUS v0.1.0   up 02:22:07   sessions 3   streams 5   seed 0x9f3a71c2", lines[0])
	assert.Equal(t, "   TIME HELD   00:47:12   ≈ TOKENS DELIVERED   1 284 301   BYTES SENT   4.70 MiB", lines[2])
	assert.Equal(t, "   SCENARIO        STATE         REQ   ≈ TOKENS   HELD       DEPTH", lines[4])
	assert.Equal(t, "   api-sqli-maze   s6_download   41    712 340    00:12:03   5/7", lines[5],
		"the most delivered first, its busiest state, and the depth reached of the deepest")
	assert.Equal(t, "   wp-sqli-trap    w8_debuglog   9     2341       00:02:44   3/5", lines[6])
	assert.Equal(t, "   SESSION       USER AGENT             REQ   ≈ TOKENS    HELD       ENGAGED", lines[8])
	assert.Equal(t, "   203.0.113.7   python-requests/2.32   77    1 100 000   00:31:10   00:41:55", lines[9],
		"the user agent cut to its first characters, and the time the session was engaged")
	var widest int
	for _, line := range lines {
		widest = max(widest, len([]rune(line)))
	}
	for _, rule := range []string{lines[1], lines[3], lines[7]} {
		assert.Equal(t, " "+strings.Repeat("─", widest-1), rule, "a rule as wide as the widest line")
	}
	for _, frame := range []string{frame, Frame(shown(), "dev")} {
		assert.Contains(t, frame, "≈ TOKENS", "an estimate is always marked as one")
	}
	assert.Contains(t, Frame(shown(), "dev"), "SUCCUBUS dev", "a development build names itself")
}

func TestFrame_NothingCounted(t *testing.T) {
	frame := Frame(View{}, "0.1.0")
	for _, heading := range []string{"SUCCUBUS v0.1.0", "up 00:00:00", "sessions 0", "streams 0", "SCENARIO", "SESSION", "0 B"} {
		assert.Contains(t, frame, heading)
	}
	assert.Len(t, strings.Split(strings.TrimSuffix(frame, "\n"), "\n"), 7, "the headings alone, each table under its rule")
}

// lockedBuffer is a writer one goroutine writes to while another reads what was written.
type lockedBuffer struct {
	mu    sync.Mutex
	lines bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.lines.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.lines.String()
}

func TestRun(t *testing.T) {
	out := &lockedBuffer{}
	d := New(out, "0.1.0", time.Millisecond)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		d.Run(ctx, func() View { return View{} })
	}()

	require.Eventually(t, func() bool {
		return strings.Count(out.String(), clearScreen) >= 3
	}, time.Second, time.Millisecond, "a frame at once, and another at every interval")
	cancel()
	<-done

	drawn := out.String()
	assert.True(t, strings.HasPrefix(drawn, clearScreen), "every frame clears the terminal first")
	assert.Contains(t, drawn, "SUCCUBUS v0.1.0")
	assert.True(t, strings.HasSuffix(drawn, "\n"), "the last frame stands whole")
}
