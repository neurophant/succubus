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
	var catch string
	address := regexp.MustCompile(`catch_all="?([^"\s]+)"?`)
	require.Eventually(t, func() bool {
		if found := address.FindStringSubmatch(logs.String()); found != nil {
			catch = found[1]
		}
		return catch != ""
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

	// A SIGINT ends the run without cutting anything; nobody listens after it.
	raise(t, syscall.SIGINT)
	require.NoError(t, <-served)
	cancel()
	_, err = client.Get("http://" + catch + "/echo")
	require.Error(t, err, "nobody listens any more")
	goleak.VerifyNone(t)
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
