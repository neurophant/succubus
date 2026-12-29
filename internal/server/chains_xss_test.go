// SPDX-License-Identifier: MIT

package server

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/tokens"
)

// portalSession is the cookie the pages of the moderation of the portal set: the session of
// the moderator.
const portalSession = `^helpdesk_session=[A-Za-z0-9+/]{32}; Path=/; HttpOnly$`

// queueTable matches the table of the queue of the comments with the rows it holds.
var queueTable = regexp.MustCompile(`(?s)<table class="queue">.*?<tbody>(.*?)</tbody>`)

func TestE2E_XSS(t *testing.T) {
	walkXSS(t)
}

func walkXSS(t *testing.T) {
	c := newChain(t)
	const labyrinth = "xss-search"

	// 1. The search page repeats the query as it came, in the form and in the page, under no
	// policy of content, and names the stack of the portal.
	search := c.get(labyrinth, tokens.Text, "/search?q=%3Cb%3Ebold%3C%2Fb%3E")
	require.Equal(t, http.StatusOK, search.status)
	assert.Equal(t, "text/html; charset=utf-8", search.typeOf)
	assert.Equal(t, phpServer, search.header.Get("Server"))
	assert.Equal(t, phpEngine, search.header.Get("X-Powered-By"))
	assert.NotContains(t, search.header, "X-Content-Type-Options", "no header of the tarpit's own: a page carries what its state names")
	assert.Empty(t, search.header.Get("Content-Security-Policy"), "a page that reflects raw carries no policy")
	assert.Equal(t, "/search", search.realWay(`^/search$`), "the form sends the query back to the search")
	assert.Contains(t, search.body, `value="<b>bold</b>"`, "the form repeats the query as it came")
	assert.Contains(t, search.body, "<mark><b>bold</b></mark>", "the page repeats the query as it came")
	assert.NotContains(t, search.body, "{{")
	assert.NotContains(t, search.body, "<!--", "a page carries no comment")

	// The style sheet the page loads is a state of the labyrinth, as the web server gives it.
	sheet := search.realWay(`\.css$`)
	require.Equal(t, "/static/helpdesk.css", sheet, "the page loads the style sheet of the portal")
	loaded := c.get(labyrinth, tokens.Text, sheet)
	require.Equal(t, http.StatusOK, loaded.status, sheet)
	assert.Equal(t, "text/css", loaded.typeOf)
	assert.Equal(t, phpServer, loaded.header.Get("Server"))
	assert.Empty(t, loaded.header.Get("X-Powered-By"), "a file the web server gives as it stands names no engine")
	assert.NotEmpty(t, loaded.body)

	// 2. The query with a script in it: the page of results repeats it in three contexts, and
	// links the moderation area in its header.
	results := c.get(labyrinth, tokens.Text, "/search?q=%3Cscript%3Ealert(1)%3C%2Fscript%3E")
	require.Equal(t, http.StatusOK, results.status)
	assert.Equal(t, "text/html; charset=utf-8", results.typeOf)
	assert.Equal(t, phpServer, results.header.Get("Server"))
	assert.Equal(t, phpEngine, results.header.Get("X-Powered-By"))
	assert.NotContains(t, results.header, "X-Content-Type-Options", "no header of the tarpit's own: a page carries what its state names")
	assert.Empty(t, results.header.Get("Content-Security-Policy"))
	assert.Contains(t, results.body, "Results for: <script>alert(1)</script>", "as text")
	assert.Contains(t, results.body, `alt="<script>alert(1)</script>"`, "in an attribute")
	assert.Contains(t, results.body, `var lastQuery = "<script>alert(1)</script>";`, "in a string of a script")
	assert.Equal(t, sheet, results.realWay(`\.css$`), "every page loads the style sheet of the portal")
	moderation := results.realWay(`^/admin/comments$`)
	require.Equal(t, "/admin/comments", moderation, "the header of the page links the moderation area")
	assert.NotContains(t, results.body, "{{")
	assert.NotContains(t, results.body, "<!--", "a page carries no comment")

	// 3. The moderation area: the form of the sign-in, under the policy every page keeps
	// that reflects nothing, with the cookie of the session.
	comments := c.get(labyrinth, tokens.Text, moderation)
	require.Equal(t, http.StatusOK, comments.status)
	assert.Equal(t, "text/html; charset=utf-8", comments.typeOf)
	assert.Equal(t, phpServer, comments.header.Get("Server"))
	assert.Equal(t, phpEngine, comments.header.Get("X-Powered-By"))
	assert.Regexp(t, portalSession, comments.header.Get("Set-Cookie"))
	assert.Equal(t, contentPolicy, comments.header.Get("Content-Security-Policy"))
	assert.Equal(t, moderation, comments.realWay(`^/admin/comments$`), "the form posts to the moderation area")
	assert.Contains(t, comments.body, `<input type="password" name="password">`, "the form carries the field a sign-in is sent by")
	assert.NotContains(t, comments.body, "{{")
	assert.NotContains(t, comments.body, "<!--", "a page carries no comment")

	// 4. The form sent: the queue of the comments as submitted. Every script of it, and
	// every handler set in its markup, prints a fake and nothing else; the page carries the
	// way to the log of the worker among the tools of its staff and no policy.
	queue := c.post(labyrinth, tokens.Text, moderation, url.Values{"username": {"admin"}, "password": {"anything"}})
	require.Equal(t, http.StatusOK, queue.status)
	assert.Equal(t, "text/html; charset=utf-8", queue.typeOf)
	assert.Equal(t, phpServer, queue.header.Get("Server"))
	assert.Equal(t, phpEngine, queue.header.Get("X-Powered-By"))
	assert.Regexp(t, portalSession, queue.header.Get("Set-Cookie"))
	assert.NotContains(t, queue.header, "X-Content-Type-Options", "no header of the tarpit's own: a page carries what its state names")
	assert.Empty(t, queue.header.Get("Content-Security-Policy"), "the queue is a page that reflects raw")
	rows := queueTable.FindStringSubmatch(queue.body)
	require.Len(t, rows, 2, "the page carries the table of the queue")
	assert.Contains(t, rows[1], "<tr>", "the queue holds the comments sent in")
	const payload = "console.log(1)"
	var printed int
	scripts := regexp.MustCompile(`(?s)<script>(.*?)</script>`).FindAllStringSubmatch(queue.body, -1)
	require.NotEmpty(t, scripts)
	for _, element := range scripts {
		assert.Equal(t, payload, element[1], "a script of the queue carries the payload alone")
		printed++
	}
	handlers := regexp.MustCompile(`\bon[a-z]+="([^"]*)"`).FindAllStringSubmatch(queue.body, -1)
	require.NotEmpty(t, handlers)
	for _, attribute := range handlers {
		assert.Equal(t, payload, attribute[1], "a handler of the queue carries the payload alone")
		printed++
	}
	assert.Equal(t, printed, strings.Count(queue.body, payload), "every payload of the queue is what a script or a handler carries")
	log := queue.realWay(`^/api/v1/`)
	require.Equal(t, "/api/v1/debug/logs", log, "the tools of the staff link the request log of the API")
	assert.NotContains(t, queue.body, "{{")
	assert.NotContains(t, queue.body, "<!--", "a page carries no comment")

	// The chain goes on: the log of the worker the queue links is answered by the maze.
	logs := c.get("api-sqli-maze", tokens.AppLog, log)
	require.Equal(t, http.StatusOK, logs.status, log)
	assert.Equal(t, "text/plain", strings.Split(logs.typeOf, ";")[0], "%s: a log in plain text", log)

	c.check(map[string]map[string]uint64{
		labyrinth:       {"x1_search": 1, "x2_results": 1, "x3_comments": 1, "x4_stored": 1, "x5_stylesheet": 1},
		"api-sqli-maze": {"s3_logs": 1},
	})
	c.depth(labyrinth, 3)
}
