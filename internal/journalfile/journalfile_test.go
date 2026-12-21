// SPDX-License-Identifier: MIT

package journalfile

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/neurophant/succubus/internal/journal"
)

// said is what the journal says when a write fails.
const said = "the journal of the requests takes nothing"

// loggerOf returns a logger writing to a buffer, and the buffer.
func loggerOf() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	return slog.New(slog.NewTextHandler(&buf, nil)), &buf
}

// lines splits what a journal wrote into its entries: one a request, none torn.
func lines(t *testing.T, text []byte) []map[string]any {
	t.Helper()
	var read []map[string]any
	for line := range strings.Lines(string(text)) {
		var entry map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &entry), "a line is one whole document:\n%s", line)
		read = append(read, entry)
	}
	return read
}

// flaky is a writer that takes nothing while it is broken.
type flaky struct {
	broken bool
	out    bytes.Buffer
}

func (f *flaky) Write(p []byte) (int, error) {
	if f.broken {
		return 0, errors.New("no disk left")
	}
	return f.out.Write(p)
}

func TestFile_KeepsOneLineARequest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "requests.jsonl")
	log, logs := loggerOf()
	f, err := Open(path, log)
	require.NoError(t, err)

	at := time.Date(2026, time.December, 20, 12, 0, 0, 500_000_000, time.UTC)
	// A decoded path may hold a line break: it must not end the line of the journal.
	f.Record(journal.Entry{At: at, Method: "GET", Path: "/a\nb", Query: `q="x"`, HTTPVersion: "HTTP/1.1", Host: "legacy.example.internal",
		IP: "203.0.113.7", RemoteAddr: "127.0.0.1:40000", ClientPort: 40000,
		Headers: [][2]string{{"Cookie", "session=succubus-fake"}, {"User-Agent", "curl/8.5"}},
		Body:    "a=b", BodyRead: 3, BodyLength: 3, Payload: "1' UNION", Session: "203.0.113.7\x00curl/8.5",
		Scenario: "probe", State: "who", Depth: 1, Outcome: journal.Answer, Status: 200, Bytes: 38, TokensEstimated: 9,
		HoldMS: 1500, Aborted: true, DurationMS: 1501})
	f.Record(journal.Entry{At: at.Add(time.Second), Method: "POST", Path: "/no/such/path", IP: "203.0.113.7",
		Headers: [][2]string{}, BodyLength: -1, Outcome: journal.Fallback, Status: 404, Bytes: 4})
	require.NoError(t, f.Close())
	assert.Empty(t, logs.String(), "nothing failed, nothing is said")

	// The file is the operator's alone: nobody else reads it or writes to it.
	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	text, err := os.ReadFile(path) //nolint:gosec // the path is the test's own, under its temporary directory
	require.NoError(t, err)
	read := lines(t, text)
	require.Len(t, read, 2)
	keys := make([]string, 0, len(read[0]))
	for key := range read[0] {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	assert.Equal(t, []string{"aborted", "at", "body", "body_length", "body_read", "bytes", "client_port", "depth", "duration_ms",
		"headers", "hold_ms", "host", "http_version", "ip", "method", "outcome", "path", "payload", "query", "reason",
		"remote_addr", "scenario", "session", "state", "status", "tokens_estimated", "tripwire"}, keys, "the names of the entry are its keys")
	assert.Equal(t, map[string]any{
		"at": "2026-12-20T12:00:00.5Z", "method": "GET", "path": "/a\nb", "query": `q="x"`, "http_version": "HTTP/1.1",
		"host": "legacy.example.internal", "ip": "203.0.113.7", "remote_addr": "127.0.0.1:40000", "client_port": float64(40000),
		"headers": []any{[]any{"Cookie", "session=succubus-fake"}, []any{"User-Agent", "curl/8.5"}},
		"body":    "a=b", "body_read": float64(3), "body_length": float64(3), "payload": "1' UNION", "session": "203.0.113.7\x00curl/8.5",
		"scenario": "probe", "state": "who", "depth": float64(1), "outcome": "answer", "reason": "", "status": float64(200),
		"bytes": float64(38), "tokens_estimated": float64(9), "hold_ms": float64(1500), "aborted": true, "tripwire": false,
		"duration_ms": float64(1501),
	}, read[0])
	assert.Equal(t, map[string]any{
		"at": "2026-12-20T12:00:01.5Z", "method": "POST", "path": "/no/such/path", "query": "", "http_version": "", "host": "",
		"ip": "203.0.113.7", "remote_addr": "", "client_port": float64(0), "headers": []any{},
		"body": "", "body_read": float64(0), "body_length": float64(-1), "payload": "", "session": "",
		"scenario": "", "state": "", "depth": float64(0), "outcome": "fallback", "reason": "", "status": float64(404),
		"bytes": float64(4), "tokens_estimated": float64(0), "hold_ms": float64(0), "aborted": false, "tripwire": false,
		"duration_ms": float64(0),
	}, read[1])
	goleak.VerifyNone(t)
}

func TestFile_AppendsToWhatIsThere(t *testing.T) {
	path := filepath.Join(t.TempDir(), "requests.jsonl")
	log, _ := loggerOf()
	f, err := Open(path, log)
	require.NoError(t, err)
	f.Record(journal.Entry{Path: "/first", Outcome: journal.Fallback})
	require.NoError(t, f.Close())

	// A run that opens the file again goes on where the last one ended.
	f, err = Open(path, log)
	require.NoError(t, err)
	f.Record(journal.Entry{Path: "/second", Outcome: journal.Fallback})
	require.NoError(t, f.Close())
	text, err := os.ReadFile(path) //nolint:gosec // the path is the test's own, under its temporary directory
	require.NoError(t, err)
	read := lines(t, text)
	require.Len(t, read, 2)
	assert.Equal(t, "/first", read[0]["path"])
	assert.Equal(t, "/second", read[1]["path"])
}

func TestFile_LinesStayWholeUnderManyWriters(t *testing.T) {
	var out syncBuffer
	f := &File{out: &out, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	const writers, each = 16, 50
	var done sync.WaitGroup
	for w := range writers {
		done.Add(1)
		go func() {
			defer done.Done()
			for i := range each {
				f.Record(journal.Entry{Path: "/" + strconv.Itoa(w) + "/" + strconv.Itoa(i), Outcome: journal.Fallback})
			}
		}()
	}
	done.Wait()
	read := lines(t, out.Bytes())
	seen := map[string]struct{}{}
	for _, entry := range read {
		seen[entry["path"].(string)] = struct{}{} //nolint:errcheck // a path was written as a string or the line did not parse
	}
	assert.Len(t, seen, writers*each, "every entry stands whole in the journal, once")
}

// syncBuffer is a buffer several goroutines write to at once.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) Bytes() []byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Bytes()
}

func TestFile_AFailureIsSaidOnce(t *testing.T) {
	log, logs := loggerOf()
	out := &flaky{}
	f := &File{out: out, log: log}

	// A broken disk is one fact: said at the first write that fails, and at no other until
	// a write succeeds.
	out.broken = true
	for range 3 {
		f.Record(journal.Entry{Path: "/asked", Outcome: journal.Fallback})
	}
	assert.Equal(t, 1, strings.Count(logs.String(), said), "said once:\n%s", logs.String())
	assert.Empty(t, out.out.Bytes())

	// The disk is back: the entry is kept, and a failure after it is said again.
	out.broken = false
	f.Record(journal.Entry{Path: "/kept", Outcome: journal.Fallback})
	require.Len(t, lines(t, out.out.Bytes()), 1)
	out.broken = true
	for range 2 {
		f.Record(journal.Entry{Path: "/asked", Outcome: journal.Fallback})
	}
	assert.Equal(t, 2, strings.Count(logs.String(), said), "said again after a success:\n%s", logs.String())
	require.NoError(t, f.Close(), "a journal to a writer closes nothing")
}

func TestOpen_Fails(t *testing.T) {
	log, _ := loggerOf()
	_, err := Open(filepath.Join(t.TempDir(), "no", "such", "dir", "requests.jsonl"), log)
	require.Error(t, err, "a file in a directory that is not there cannot be opened")
}
