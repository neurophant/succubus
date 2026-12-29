// SPDX-License-Identifier: MIT

package server

import (
	"io"
	"net/http"
)

// notFoundBody is the factory page of a request that gets no answer from a scenario: the
// one served while the operator sets none of their own — neutral, minimal, and naming
// nothing of the tarpit.
const notFoundBody = "<!DOCTYPE html>\n<html>\n<head><title>404 Not Found</title></head>\n<body>\n<h1>Not Found</h1>\n<p>The requested URL was not found on this server.</p>\n</body>\n</html>\n"

// robotsBody is the factory text of robots.txt — the one served while the operator sets
// none of their own. It tells a crawler that nothing on the site is for it.
const robotsBody = "User-agent: *\nDisallow: /\n"

// pageType is the content type of the page that says nothing was found.
const pageType = "text/html; charset=utf-8"

// notFound answers the fast way: robots.txt to whoever asks for it while its text is set —
// the text the operator set, or the factory one — and otherwise the page that says nothing
// was found — the page given, which the operator set or the factory one — under the policy
// every page in HTML carries. No session is made and no time is held. The status of the
// answer and how many bytes of its body the client took come back for the journal.
func notFound(w http.ResponseWriter, r *http.Request, robots, page string) (status int, body uint64) {
	if robots != "" && r.URL.Path == "/robots.txt" {
		w.Header().Set("Content-Type", plainText)
		n, _ := io.WriteString(w, robots)
		return http.StatusOK, uint64(n) //nolint:gosec // a write reports no count below zero
	}
	w.Header().Set("Content-Type", pageType)
	policy(w.Header(), pageType)
	w.WriteHeader(http.StatusNotFound)
	n, _ := io.WriteString(w, page)
	return http.StatusNotFound, uint64(n) //nolint:gosec // a write reports no count below zero
}
