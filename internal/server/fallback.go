// SPDX-License-Identifier: MIT

package server

import (
	"io"
	"net/http"
)

// notFoundBody is the page of a request that gets no answer from a scenario: neutral,
// minimal, and naming nothing of the tarpit.
const notFoundBody = "<!DOCTYPE html>\n<html>\n<head><title>404 Not Found</title></head>\n<body>\n<h1>Not Found</h1>\n<p>The requested URL was not found on this server.</p>\n</body>\n</html>\n"

// robotsBody tells a crawler that nothing on the site is for it.
const robotsBody = "User-agent: *\nDisallow: /\n"

// notFound answers the fast way: robots.txt to whoever asks for it when the operator
// wants it served, and otherwise a page that says nothing was found. No session is made
// and no time is held. The status of the answer and how many bytes of its body the client
// took come back for the journal.
func notFound(w http.ResponseWriter, r *http.Request, serveRobots bool) (status int, body uint64) {
	if serveRobots && r.URL.Path == "/robots.txt" {
		w.Header().Set("Content-Type", plainText)
		hygiene(w.Header(), plainText)
		n, _ := io.WriteString(w, robotsBody)
		return http.StatusOK, uint64(n) //nolint:gosec // a write reports no count below zero
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	hygiene(w.Header(), "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	n, _ := io.WriteString(w, notFoundBody)
	return http.StatusNotFound, uint64(n) //nolint:gosec // a write reports no count below zero
}
