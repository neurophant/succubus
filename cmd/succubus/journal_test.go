// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"
)

// echo is a scenario answering one word on /echo.
const echo = `id: echo
name: "The echo of the test"
routes:
  - when: { path: /echo }
    goto: one
states:
  one:
    body: "one"
`

// configuration is the start of every configuration of the test: the ports the system
// gives, and a table of the statistics that refreshes often.
const configuration = "listen: \"127.0.0.1:0\"\nmanagement: { listen: \"127.0.0.1:0\" }\ndashboard: { interval: \"10ms\" }\n"

// lockedBuffer is a writer one goroutine writes to while another reads.
type lockedBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// files are the scenarios and the configuration of one run of the test, in a directory of
// their own.
type files struct {
	root      string
	config    string
	scenarios string
}

// prepared makes the files of a run: the configuration is the one of the test with what the
// caller adds to it.
func prepared(t *testing.T, add string) files {
	t.Helper()
	f := files{root: t.TempDir()}
	f.scenarios = filepath.Join(f.root, "scenarios")
	require.NoError(t, os.MkdirAll(f.scenarios, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(f.scenarios, "echo.yaml"), []byte(echo), 0o600))
	f.config = filepath.Join(f.root, "config.yaml")
	require.NoError(t, os.WriteFile(f.config, []byte(configuration+add), 0o600))
	return f
}

// serveCommand is the command serve on files of a run, logging to the buffer given.
func (f files) serveCommand(logs *lockedBuffer) *cobra.Command {
	cmd := newRootCommand()
	cmd.SetArgs([]string{"serve", "--config", f.config, "--scenarios", f.scenarios})
	cmd.SetErr(logs)
	return cmd
}

// demoCommand is the command serve on the configuration of files of a run, answering from the
// samples embedded in the binary, logging to the buffer given.
func (f files) demoCommand(logs *lockedBuffer) *cobra.Command {
	cmd := newRootCommand()
	cmd.SetArgs([]string{"serve", "--config", f.config, "--demo"})
	cmd.SetErr(logs)
	return cmd
}

// run is a command serve started by the test and listening: what it logs, where its end
// comes by and where it listens.
type run struct {
	logs       *lockedBuffer
	ended      chan error
	catch      string
	management string
}

// startServe runs the command serve on files of a run until it listens.
func startServe(t *testing.T, f files) run {
	t.Helper()
	return start(t, f.serveCommand)
}

// start runs the command serve as the builder makes it, until it listens.
func start(t *testing.T, build func(*lockedBuffer) *cobra.Command) run {
	t.Helper()
	var logs lockedBuffer
	ended := make(chan error, 1)
	go func() { ended <- build(&logs).Execute() }()

	var catch, management string
	address := regexp.MustCompile(`catch_all="?([^"\s]+)"?`)
	report := regexp.MustCompile(`management="?([^"\s]+)"?`)
	require.Eventually(t, func() bool {
		if found := address.FindStringSubmatch(logs.String()); found != nil {
			catch = found[1]
		}
		if found := report.FindStringSubmatch(logs.String()); found != nil {
			management = found[1]
		}
		return catch != "" && management != ""
	}, time.Second, time.Millisecond, "the log of the run:\n%s", logs.String())
	return run{logs: &logs, ended: ended, catch: catch, management: management}
}

// raise sends a signal to the test's own process, where the run under test listens.
func raise(t *testing.T, signal syscall.Signal) {
	t.Helper()
	require.NoError(t, syscall.Kill(syscall.Getpid(), signal))
}

// isOpen reports whether a descriptor of this process still has the file open.
func isOpen(path string) bool {
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		return false
	}
	for _, entry := range entries {
		target, err := os.Readlink(filepath.Join("/proc/self/fd", entry.Name()))
		if err == nil && target == path {
			return true
		}
	}
	return false
}

func TestJournal_Lifecycle(t *testing.T) {
	t.Run("a named file opens before the listeners and closes after the stop", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "requests.jsonl")
		served := startServe(t, prepared(t, "log: { requests_file: \""+path+"\" }\n"))

		// The journal stood before the first request: the file is the operator's alone, and
		// it holds nothing until a request ends.
		info, err := os.Stat(path)
		require.NoError(t, err, "the journal opens before the tarpit listens")
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
		assert.Zero(t, info.Size())
		assert.True(t, isOpen(path), "the run keeps the file open")
		assert.Contains(t, served.logs.String(), "the journal of the requests is kept")

		client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
		defer client.CloseIdleConnections()
		res, err := client.Get("http://" + served.catch + "/echo")
		require.NoError(t, err)
		body, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		require.Equal(t, "one", string(body))

		// The line is written once the answer ended.
		var text []byte
		require.Eventually(t, func() bool {
			text, err = os.ReadFile(path) //nolint:gosec // the path is the test's own, under its temporary directory
			return err == nil && strings.Count(string(text), "\n") == 1
		}, time.Second, time.Millisecond, "the line of the request:\n%s", text)
		var line map[string]any
		require.NoError(t, json.Unmarshal(text, &line))
		assert.Equal(t, "answer", line["outcome"])
		assert.Equal(t, "/echo", line["path"])
		assert.Equal(t, "GET", line["method"])

		// A SIGINT ends the run; the file is closed with it and nobody listens any more.
		raise(t, syscall.SIGINT)
		require.NoError(t, <-served.ended)
		assert.False(t, isOpen(path), "the journal closed with the run")
		_, err = client.Get("http://" + served.catch + "/echo")
		require.Error(t, err, "nobody listens any more")
	})

	t.Run("an empty path keeps no file", func(t *testing.T) {
		f := prepared(t, "")
		served := startServe(t, f)
		raise(t, syscall.SIGINT)
		require.NoError(t, <-served.ended)

		// Only what the test made stands: the configuration and the scenarios.
		kept, err := os.ReadDir(f.root)
		require.NoError(t, err)
		require.Len(t, kept, 2)
		assert.Equal(t, "config.yaml", kept[0].Name())
		assert.Equal(t, "scenarios", kept[1].Name())
		assert.NotContains(t, served.logs.String(), "the journal of the requests is kept")
	})

	t.Run("a file that cannot be opened costs the start, and names the file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "no", "such", "dir", "requests.jsonl")
		f := prepared(t, "log: { requests_file: \""+path+"\" }\n")
		var logs lockedBuffer

		err := f.serveCommand(&logs).Execute()
		require.Error(t, err)
		assert.ErrorContains(t, err, path)
		assert.NotContains(t, logs.String(), "the tarpit listens", "nothing listened: the journal opens before the listeners")
		_, err = os.Stat(path)
		require.ErrorIs(t, err, os.ErrNotExist)
	})

	goleak.VerifyNone(t)
}
