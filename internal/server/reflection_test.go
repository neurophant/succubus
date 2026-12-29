// SPDX-License-Identifier: MIT

package server

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestRawReflection is the switch of the raw reflection: off, the labyrinth whose states
// reflect raw is left out of the set, and its page is answered by the page of forty-four as
// any path no labyrinth takes; on, the page answers as the scenario says.
func TestRawReflection(t *testing.T) {
	cfg := testConfig()
	cfg.RawReflection = false
	h, _ := newHandler(t, cfg, release)

	res := serve(t, h, http.MethodGet, "/search?q=%3Cb%3E")
	require.Equal(t, http.StatusNotFound, res.Code)
	assert.Equal(t, notFoundBody, res.Body.String())

	h, _ = newHandler(t, testConfig(), release)
	res = serve(t, h, http.MethodGet, "/search?q=%3Cb%3E")
	require.Equal(t, http.StatusOK, res.Code)
	assert.Contains(t, res.Body.String(), "<b>", "the page reflects the payload as the client sent it")
}
