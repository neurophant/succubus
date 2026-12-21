// SPDX-License-Identifier: MIT

package server

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go.uber.org/goleak"

	"github.com/stretchr/testify/require"
)

// oneClient is a client that keeps no connection alive: nothing of it stays behind.
func oneClient() *http.Client {
	return &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
}

// takesOnePart starts a slow answer, reads the first part of its body and returns the
// part, the response and the context's cancel: the client is about to go.
func takesOnePart(t *testing.T, client *http.Client, url string) ([]byte, *http.Response, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	require.NoError(t, err)
	res, err := client.Do(r)
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	part := make([]byte, 4096) // the size of a part of the probe's slow answer
	_, err = io.ReadFull(res.Body, part)
	require.NoError(t, err)
	return part, res, cancel
}

func TestAbort_LeavesNothingBehind(t *testing.T) {
	// One stream answers at a time: a client that goes must give its place back at once,
	// or the next one is turned away for nothing.
	cfg := testConfig()
	cfg.DelayScale = 1
	cfg.Limits.MaxConcurrentStreams = 1
	h, _ := newHandler(t, cfg, "testdata")
	srv := httptest.NewServer(h)
	defer srv.Close()
	client := oneClient()
	defer client.CloseIdleConnections()

	for range 5 {
		_, _, cancel := takesOnePart(t, client, srv.URL+"/probe/slow")
		cancel()

		require.Eventually(t, func() bool {
			return serve(t, h, http.MethodGet, "/probe/who").Code == http.StatusOK
		}, time.Second, time.Millisecond, "the place of the stream is back")
	}

	// After the series of aborts no goroutine of an answer is left.
	srv.Close()
	goleak.VerifyNone(t)
}
