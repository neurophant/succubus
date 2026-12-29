// SPDX-License-Identifier: MIT

package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestFallback_Page is the page a request no route takes gets: the one the operator set,
// byte for byte, on every fast answer — no route, a request left alone, robots.txt not
// served — and the factory one while none is set.
func TestFallback_Page(t *testing.T) {
	page := "<!DOCTYPE html>\n<html>\n<head><title>Page not found</title></head>\n<body>\n<h1>Nothing stands at this address</h1>\n</body>\n</html>\n"

	t.Run("the page the operator set", func(t *testing.T) {
		cfg := testConfig()
		cfg.NotFoundPage = page
		cfg.ServeRobots = false
		h, _ := newHandler(t, cfg, "testdata")

		answers := map[string]*httptest.ResponseRecorder{
			"no route takes it":     serve(t, h, http.MethodGet, "/no/such/path"),
			"a request left alone":  serve(t, h, http.MethodGet, "/probe/who", withHeader("User-Agent", "Pingdom.com_bot_version_1.1")),
			"robots.txt not served": serve(t, h, http.MethodGet, "/robots.txt"),
		}
		for name, res := range answers {
			require.Equal(t, http.StatusNotFound, res.Code, name)
			assert.Equal(t, page, res.Body.String(), name)
			assert.Equal(t, "text/html; charset=utf-8", res.Header().Get("Content-Type"), name)
		}
	})

	t.Run("the factory page", func(t *testing.T) {
		h, _ := newHandler(t, testConfig(), "testdata")

		res := serve(t, h, http.MethodGet, "/no/such/path")
		require.Equal(t, http.StatusNotFound, res.Code)
		assert.Equal(t, notFoundBody, res.Body.String())
	})
}

// TestFallback_Robots is robots.txt: the text the operator set, byte for byte, while
// robots.txt is served; the factory text while none is set; and the page of forty-four —
// the one set, or the factory one — while robots.txt is not served, whatever text stands.
func TestFallback_Robots(t *testing.T) {
	const text = "User-agent: *\nDisallow: /admin/\nDisallow: /api/\n\nUser-agent: Bingbot\nDisallow: /\n"

	t.Run("the text the operator set", func(t *testing.T) {
		cfg := testConfig()
		cfg.Robots = text
		h, _ := newHandler(t, cfg, "testdata")

		res := serve(t, h, http.MethodGet, "/robots.txt")
		require.Equal(t, http.StatusOK, res.Code)
		assert.Equal(t, text, res.Body.String())
		assert.Equal(t, plainText, res.Header().Get("Content-Type"))
	})

	t.Run("the factory text", func(t *testing.T) {
		h, _ := newHandler(t, testConfig(), "testdata")

		res := serve(t, h, http.MethodGet, "/robots.txt")
		require.Equal(t, http.StatusOK, res.Code)
		assert.Equal(t, robotsBody, res.Body.String())
	})

	t.Run("not served, whatever text stands", func(t *testing.T) {
		const page = "<!DOCTYPE html>\n<html><body><h1>Nothing here</h1></body></html>\n"
		cfg := testConfig()
		cfg.ServeRobots = false
		cfg.Robots = text
		cfg.NotFoundPage = page
		h, _ := newHandler(t, cfg, "testdata")

		res := serve(t, h, http.MethodGet, "/robots.txt")
		require.Equal(t, http.StatusNotFound, res.Code)
		assert.Equal(t, page, res.Body.String())
	})
}
