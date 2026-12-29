// SPDX-License-Identifier: MIT

package server

import (
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// partsLabyrinth is a labyrinth whose log comes in parts — an answer of a visit — and whose
// file of settings is a document of a visit: what the tests read out of its answers.
func partsLabyrinth() string {
	return "id: parts\nname: \"The parts of a log\"\n" +
		"routes:\n" +
		"  - when: { path: /parts/log }\n" +
		"    goto: log\n" +
		"  - when: { path: /parts/env }\n" +
		"    goto: env\n" +
		"states:\n" +
		"  log:\n" +
		"    headers: { Content-Type: \"text/plain; charset=utf-8\" }\n" +
		"    bloat: { kind: app_log, size_kb: 16 }\n" +
		"  env:\n" +
		"    headers: { Content-Type: \"text/plain; charset=utf-8\" }\n" +
		"    bloat: { kind: env_dump, size_kb: 16 }\n"
}

// documentStamp is the layout of the timestamp a line of a log opens with.
const documentStamp = "2006-01-02T15:04:05.000Z"

var (
	logHeadShape  = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z) (?:INFO |DEBUG|WARN |ERROR) \[[^\]]+\] (\S+) - (.*)$`)
	logRetryShape = regexp.MustCompile(`^Retry [0-9]+/([0-9]+) `)
)

// visits is the answers of two visits of a path, by a session and by another: the answers of
// a session in a row.
func visits(t *testing.T, h http.Handler, path string) [][]string {
	t.Helper()
	var answers [][]string
	for _, session := range []func(*http.Request){
		nil, func(r *http.Request) { r.RemoteAddr = "203.0.113.8:1234" },
	} {
		for range 2 {
			var set []func(*http.Request)
			if session != nil {
				set = append(set, session)
			}
			res := serve(t, h, http.MethodGet, path, set...)
			require.Equal(t, http.StatusOK, res.Code, path)
			answers = append(answers, strings.Split(strings.TrimSuffix(res.Body.String(), "\n"), "\n"))
		}
	}
	return answers
}

// TestLog_IsOneLog reads the log of a labyrinth over two sessions and two visits of each: a
// part opens no earlier than the one before it closed, and every answer is one application's
// — the same loggers, the same limit of retries, and a company of the labyrinth's own.
func TestLog_IsOneLog(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "parts.yaml"), []byte(partsLabyrinth()), 0o600))
	h, _ := newHandler(t, testConfig(), dir)
	h.now = func() time.Time { return time.Date(2026, time.December, 20, 12, 0, 0, 0, time.UTC) }

	var application []string
	limits := map[string]bool{}
	var closed time.Time
	for i, answer := range visits(t, h, "/parts/log") {
		var loggers []string
		var stamps []time.Time
		for _, line := range answer {
			m := logHeadShape.FindStringSubmatch(line)
			if m == nil {
				continue // a frame of a stack trace
			}
			at, err := time.Parse(documentStamp, m[1])
			require.NoError(t, err, "answer %d: %q", i, line)
			stamps = append(stamps, at)
			loggers = append(loggers, m[2])
			if retry := logRetryShape.FindStringSubmatch(m[3]); retry != nil {
				limits[retry[1]] = true
			}
		}
		require.NotEmpty(t, stamps, "answer %d carries lines of a head", i)
		assert.True(t, slices.IsSortedFunc(stamps, func(a, b time.Time) int { return a.Compare(b) }), "answer %d reads in the order of its lines", i)
		if i%2 == 1 {
			assert.True(t, stamps[0].After(closed), "answer %d, the next part, opens after the one before it closed", i)
		}
		closed = stamps[len(stamps)-1]

		slices.Sort(loggers)
		loggers = slices.Compact(loggers)
		require.NotEmpty(t, loggers, "answer %d names its loggers", i)
		if application == nil {
			application = loggers
		}
		assert.Equal(t, application, loggers, "answer %d is logged by the application of the labyrinth", i)
		assert.NotContains(t, strings.ToLower(strings.Join(answer, "\n")), "acme", "answer %d names no company but the labyrinth's", i)
	}
	require.NotEmpty(t, limits, "a line of a retry names the limit of the log")
	assert.Len(t, limits, 1, "one limit of retries in every answer of the labyrinth")
}

// TestEnvDump_NamesASettingOnce reads the file of settings of a labyrinth over two sessions
// and two visits of each: a document names a setting once.
func TestEnvDump_NamesASettingOnce(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "parts.yaml"), []byte(partsLabyrinth()), 0o600))
	h, _ := newHandler(t, testConfig(), dir)

	for i, answer := range visits(t, h, "/parts/env") {
		var keys []string
		for _, line := range answer {
			if strings.HasPrefix(line, "# ---- ") {
				continue
			}
			key, _, found := strings.Cut(line, "=")
			require.True(t, found, "answer %d: a setting of the dump: %q", i, line)
			keys = append(keys, key)
		}
		slices.Sort(keys)
		assert.Len(t, slices.Compact(keys), len(keys), "answer %d names a setting once", i)
	}
}
