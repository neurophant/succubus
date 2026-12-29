// SPDX-License-Identifier: MIT

package app

import (
	"bytes"
	"context"
	"fmt"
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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/neurophant/succubus/internal/config"
)

// lockedBuffer is a writer one goroutine writes to while another reads.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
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

// echo is a scenario answering one word on /echo, with the word of the caller's choice.
const echo = `id: echo
name: "The echo of the test"
routes:
  - when: { path: /echo }
    goto: one
states:
  one:
    body: %s
`

// raise sends a signal to the test's own process, where the run under test listens.
func raise(t *testing.T, signal syscall.Signal) {
	t.Helper()
	require.NoError(t, syscall.Kill(syscall.Getpid(), signal))
}

func TestSignals(t *testing.T) {
	// A run of its own on the ports the system gives: a scenario that answers a word, a
	// configuration that names no seed and listens on the loopback.
	root := t.TempDir()
	scenarios := filepath.Join(root, "scenarios")
	configs := filepath.Join(root, "config")
	require.NoError(t, os.MkdirAll(scenarios, 0o700))
	require.NoError(t, os.MkdirAll(configs, 0o700))
	probe := filepath.Join(scenarios, "echo.yaml")
	write := func(text string) { require.NoError(t, os.WriteFile(probe, []byte(text), 0o600)) }
	write(fmt.Sprintf(echo, "one"))
	configPath := filepath.Join(configs, "config.yaml")
	require.NoError(t, os.WriteFile(configPath, []byte("listen: \"127.0.0.1:0\"\nmanagement: { listen: \"127.0.0.1:0\" }\ndashboard: { interval: \"10ms\" }\n"), 0o600))

	var logs, screen lockedBuffer
	on := true
	opts := Options{ConfigPath: configPath, ScenariosDir: scenarios, Err: &logs, Out: &screen, Dashboard: &on, Version: "0.1.0"}
	standing, err := Load(opts)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, opts, standing, nil) }()

	// The log names where the tarpit listens, and the seed it drew.
	var catch, management string
	address := regexp.MustCompile(`catch_all="?([^"\s]+)"?`)
	report := regexp.MustCompile(`management="?([^"\s]+)"?`)
	require.Eventually(t, func() bool {
		log := logs.String()
		if found := address.FindStringSubmatch(log); found != nil {
			catch = found[1]
		}
		if found := report.FindStringSubmatch(log); found != nil {
			management = found[1]
		}
		return catch != "" && management != ""
	}, time.Second, time.Millisecond, "the log of the run:\n%s", func() string { return logs.String() })
	assert.Regexp(t, `seed=[0-9]+`, logs.String(), "a seed of zero is drawn and printed")
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	defer client.CloseIdleConnections()
	get := func() string {
		t.Helper()
		res, err := client.Get("http://" + catch + "/echo")
		require.NoError(t, err)
		out, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		return string(out)
	}
	require.Equal(t, "one", get())

	// The statistics are drawn on the output of the operator — the scenario, and what it
	// answered — and the log stays apart from the picture.
	require.Eventually(t, func() bool {
		frame := screen.String()
		return strings.Contains(frame, "SUCCUBUS v0.1.0") && strings.Contains(frame, "echo") && strings.Contains(frame, "≈ TOKENS")
	}, time.Second, time.Millisecond, "the frame of the statistics:\n%s", screen.String())
	assert.NotContains(t, logs.String(), "SUCCUBUS", "the log carries no frame")
	assert.NotContains(t, screen.String(), "the tarpit listens", "the frame carries no log")

	// A SIGHUP puts what loads in place of the standing set.
	write(fmt.Sprintf(echo, "two"))
	raise(t, syscall.SIGHUP)
	require.Eventually(t, func() bool { return strings.Contains(logs.String(), "reloaded") }, time.Second, time.Millisecond)
	require.Eventually(t, func() bool { return get() == "two" }, time.Second, 5*time.Millisecond)

	// A SIGHUP that finds a set that does not load leaves the standing set in place.
	write(strings.Replace(fmt.Sprintf(echo, "three"), "goto: one", "goto: nowhere", 1))
	raise(t, syscall.SIGHUP)
	require.Eventually(t, func() bool { return strings.Contains(logs.String(), "the standing set stays") }, time.Second, time.Millisecond)
	assert.Equal(t, "two", get())

	// The listener of the management reloads on a POST on /reload — the same reload: what
	// loads goes in place of the standing set, with the count in the answer.
	ask := func() (int, string) {
		t.Helper()
		res, err := client.Post("http://"+management+"/reload", "application/json", nil)
		require.NoError(t, err)
		out, err := io.ReadAll(res.Body)
		require.NoError(t, err)
		require.NoError(t, res.Body.Close())
		return res.StatusCode, string(out)
	}
	write(fmt.Sprintf(echo, "four"))
	status, answer := ask()
	require.Equal(t, http.StatusOK, status, answer)
	assert.JSONEq(t, `{"reloaded":true,"scenarios":1}`, answer)
	require.Equal(t, "four", get())

	// What does not load leaves the standing set in place, and the answer names the error.
	write(strings.Replace(fmt.Sprintf(echo, "five"), "goto: one", "goto: nowhere", 1))
	status, answer = ask()
	require.Equal(t, http.StatusInternalServerError, status, answer)
	assert.Contains(t, answer, `"error":`)
	assert.Equal(t, "four", get())

	// A SIGINT ends the run without cutting anything; nobody listens after it.
	raise(t, syscall.SIGINT)
	require.NoError(t, <-served)
	cancel()
	_, err = client.Get("http://" + catch + "/echo")
	require.Error(t, err, "nobody listens any more")
	goleak.VerifyNone(t)
}

func TestManagementListen(t *testing.T) {
	// The default of the configuration stands when no file does and the command line is silent.
	defaults := config.Default()
	address, err := ManagementListen(Options{})
	require.NoError(t, err)
	assert.Equal(t, defaults.Management.Listen, address)

	// The file names it; the command line stands over the file.
	file := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(file, []byte("management: { listen: \"127.0.0.1:1\" }\n"), 0o600))
	address, err = ManagementListen(Options{ConfigPath: file})
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1:1", address)
	stated := "127.0.0.1:2"
	address, err = ManagementListen(Options{ConfigPath: file, Management: &stated})
	require.NoError(t, err)
	assert.Equal(t, stated, address)

	// A file that does not hold is an error, as it is for a run: an address without a port.
	require.NoError(t, os.WriteFile(file, []byte("management: { listen: \"127.0.0.1\" }\n"), 0o600))
	_, err = ManagementListen(Options{ConfigPath: file})
	require.Error(t, err)
}

func TestLoad_Demo(t *testing.T) {
	// The samples embedded in the binary stand as the set, the one that reflects raw among
	// them: the demo takes it as it is, and the key stands for the run.
	demo, err := Load(Options{Demo: true})
	require.NoError(t, err)
	assert.True(t, demo.Config.RawReflection, "the key of the raw reflection stands for the run")
	for _, warning := range demo.Warnings {
		assert.NotEqual(t, "W6", warning.Rule, "no sample is left out")
	}

	// The demo set is the directory of the samples of the repository, loaded with the key on.
	raw := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(raw, []byte("raw_reflection: true\n"), 0o600))
	directory, err := Load(Options{ScenariosDir: filepath.Join("..", "..", "scenarios"), ConfigPath: raw})
	require.NoError(t, err)
	ids := func(standing *Standing) []string {
		var ids []string
		for _, sc := range standing.Scenarios {
			ids = append(ids, sc.ID)
		}
		return ids
	}
	assert.Equal(t, ids(directory), ids(demo))

	notice := DemoNotice(len(demo.Scenarios))
	assert.Equal(t, "the demo set stands: 8 samples, for a demo and for tests alone", notice)
}

func TestLoad_EmptySet(t *testing.T) {
	// A directory without a labyrinth is no set — empty, or holding a file that is no
	// scenario: a run would answer from nothing, and the error names the two ways to one.
	_, err := Load(Options{ScenariosDir: t.TempDir()})
	require.ErrorIs(t, err, errEmptySet)
	notes := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(notes, "notes.md"), []byte("no labyrinth\n"), 0o600))
	_, err = Load(Options{ScenariosDir: notes})
	require.ErrorIs(t, err, errEmptySet)

	// A directory that is not there is named as it is, with the two ways to a set beside it,
	// and is not taken for an empty set.
	_, err = Load(Options{ScenariosDir: filepath.Join(t.TempDir(), "no", "such", "directory")})
	require.ErrorIs(t, err, errNoDir)
	assert.ErrorContains(t, err, waysToSet)
	assert.NotErrorIs(t, err, errEmptySet)
}

func TestDashboardOn(t *testing.T) {
	// A character device stands for a terminal, as /dev/null is one; a buffer stands for a
	// pipe, or for a container that has no terminal.
	device, err := os.Open(os.DevNull)
	require.NoError(t, err)
	t.Cleanup(func() { _ = device.Close() })
	const frame = time.Second // whatever a configuration may state: the decision does not read it
	for _, tc := range []struct {
		name    string
		stated  *bool
		allowed bool
		out     io.Writer
		want    bool
	}{
		{name: "nothing stated: a terminal draws", allowed: true, out: device, want: true},
		{name: "nothing stated: a container without a terminal does not draw", allowed: true, out: &bytes.Buffer{}},
		{name: "nothing stated: the configuration turned it off", out: device},
		{name: "stated on the command line: it draws, whatever the configuration and the output", stated: &[]bool{true}[0], out: &bytes.Buffer{}, want: true},
		{name: "stated off on the command line: nothing draws", stated: &[]bool{false}[0], allowed: true, out: device},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.Default()
			cfg.Dashboard.Enabled = tc.allowed
			cfg.Dashboard.Interval = config.Duration{Duration: frame}
			assert.Equal(t, tc.want, dashboardOn(Options{Dashboard: tc.stated, Out: tc.out}, &cfg))
		})
	}
}
