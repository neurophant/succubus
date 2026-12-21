// SPDX-License-Identifier: MIT

package server

import (
	"context"
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/scenario"
)

func TestGracefulShutdown(t *testing.T) {
	cfg := testConfig()
	cfg.DelayScale = 1
	cfg.Listen, cfg.Management.Listen = "127.0.0.1:0", "127.0.0.1:0"
	loaded := scenarios(t, cfg, "testdata")
	store := engine.NewStore(engine.StoreOptions{Seed: 1, SessionTTL: time.Hour})
	srv, err := New(cfg, loaded, store, testLogger(), Build{Seed: 1}, nil)
	require.NoError(t, err)
	require.NoError(t, srv.Listen())
	catch, management := srv.Addresses()

	ctx, stop := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ctx, 10*time.Second) }()
	client := oneClient()
	defer client.CloseIdleConnections()

	res, err := client.Get("http://" + management + "/healthz")
	require.NoError(t, err)
	body, err := io.ReadAll(res.Body)
	require.NoError(t, err)
	require.NoError(t, res.Body.Close())
	require.Equal(t, "ok", string(body), "the report answers while the tarpit runs")

	// A slow answer is in flight when the stop comes: it ends whole, and nothing else is
	// answered after it.
	first, res, cancel := takesOnePart(t, client, "http://"+catch+"/probe/slow")
	stop()
	rest, err := io.ReadAll(res.Body)
	require.NoError(t, err, "the client in flight gets its answer whole")
	require.NoError(t, res.Body.Close())
	cancel()
	var slow *scenario.State
	for _, sc := range loaded {
		slow = sc.States["slow"]
	}
	assert.Equal(t, *slow.Body, string(first)+string(rest), "the answer ends whole")
	require.NoError(t, <-served)

	_, err = client.Get("http://" + catch + "/probe/who")
	require.Error(t, err, "nobody listens any more")
	goleak.VerifyNone(t)
}

func TestListen_Fails(t *testing.T) {
	// An address another listener holds cannot be opened, whatever the privileges.
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = taken.Close() }()
	cfg := testConfig()
	cfg.Listen = taken.Addr().String()
	store := engine.NewStore(engine.StoreOptions{Seed: 1, SessionTTL: time.Hour})
	srv, err := New(cfg, scenarios(t, cfg, "testdata"), store, testLogger(), Build{Seed: 1}, nil)
	require.NoError(t, err)
	require.Error(t, srv.Listen())
}
