// SPDX-License-Identifier: MIT

package server

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/engine"
)

func TestManagementReload(t *testing.T) {
	// A server of its own, as a run builds it: the listener of the management reaches the
	// reload set on the server and answers by what it did.
	cfg := testConfig()
	store := engine.NewStore(engine.StoreOptions{Seed: 1, SessionTTL: time.Hour})
	srv, err := New(cfg, scenarios(t, cfg, "testdata"), store, testLogger(), Build{Version: "0.1.0", Revision: "abcdef", Seed: 1}, nil)
	require.NoError(t, err)
	catch, management := srv.catch.Handler, srv.management.Handler

	// Before the run sets a reload, the listener says so and answers an error of the server.
	res := serve(t, management, http.MethodPost, "/reload")
	require.Equal(t, http.StatusInternalServerError, res.Code)
	assert.JSONEq(t, `{"error":"the run set no reload"}`, res.Body.String())

	// A reload that goes through is called once and answers with the count the run answers from;
	// the set stands on the catch-all.
	calls := 0
	srv.SetReload(func() (int, error) {
		calls++
		good := testConfig()
		next := scenarios(t, good, "testdata", "testdata/reload")
		require.NoError(t, srv.Reload(good, next))
		return len(next), nil
	})
	res = serve(t, management, http.MethodPost, "/reload")
	require.Equal(t, http.StatusOK, res.Code)
	assert.Equal(t, jsonType, res.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"reloaded":true,"scenarios":2}`, res.Body.String())
	assert.Equal(t, 1, calls, "one ask is one reload")
	res = serve(t, catch, http.MethodGet, "/second")
	require.Equal(t, http.StatusOK, res.Code)
	assert.Equal(t, "the second set", res.Body.String())

	// A reload that does not go through answers an error of the server, with what stood in
	// its way, and the standing set stays in place.
	srv.SetReload(func() (int, error) {
		bad := testConfig()
		bad.TrustedProxies = []string{"10.0.0.0/33"}
		return 0, srv.Reload(bad, nil)
	})
	res = serve(t, management, http.MethodPost, "/reload")
	require.Equal(t, http.StatusInternalServerError, res.Code)
	assert.Equal(t, jsonType, res.Header().Get("Content-Type"))
	assert.Contains(t, res.Body.String(), `"error":`, "the answer names the error")
	assert.Contains(t, res.Body.String(), "trusted_proxies", "and its text")
	res = serve(t, catch, http.MethodGet, "/second")
	require.Equal(t, http.StatusOK, res.Code)
	assert.Equal(t, "the second set", res.Body.String())

	// The path takes one method: the mux itself refuses the others, naming the one it takes.
	res = serve(t, management, http.MethodGet, "/reload")
	assert.Equal(t, http.StatusMethodNotAllowed, res.Code)
	assert.Equal(t, "POST", res.Header().Get("Allow"))
	assert.Equal(t, http.StatusMethodNotAllowed, serve(t, management, http.MethodPut, "/reload").Code)
	assert.Equal(t, http.StatusNotFound, serve(t, management, http.MethodPost, "/reload/").Code, "the path with a tail is not found")
}
