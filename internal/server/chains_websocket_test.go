// SPDX-License-Identifier: MIT

package server

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/journal"
	"github.com/neurophant/succubus/internal/metrics"
	"github.com/neurophant/succubus/internal/tokens"
)

// The server the operations portal names in its headers: the one that stands before its
// application, invented.
const portalServer = "nginx/1.26.3"

// askedBeforeTheStream is how many requests of HTTP the walk makes before it opens the stream:
// the page on either of its paths, and the two files the page loads.
const askedBeforeTheStream = 4

// streamSocket is the socket the script of the page opens: the scheme and the host of the
// page, and the path of the stream.
var streamSocket = regexp.MustCompile(`new WebSocket\("wss?://[^/"]+(/[^"]+)"\)`)

// feedRound is one round of the stream: the kind of each message in the order the scenario
// states them — a line of chat, a page of the log of the worker, a line of presence.
var feedRound = []string{"chat", "chat", "log", "presence", "chat", "chat"}

// feedLine is a line of the stream of the feed as the feed writes it: a line of chat, or one
// of presence.
type feedLine struct {
	Type    string `json:"type"`
	User    string `json:"user"`
	Text    string `json:"text"`
	Status  string `json:"status"`
	Session string `json:"session"`
}

func TestE2E_WebSocket(t *testing.T) {
	walkWebSocket(t)
}

func walkWebSocket(t *testing.T) {
	c, record := newJournaledChain(t)
	const labyrinth = "ws-chat"

	// 1. The page of the notifications, on either of its paths: under the policy every page
	// keeps, naming the server of the portal and linking the style sheet and the script it
	// loads.
	var sheet, script string
	for _, path := range []string{"/notifications", "/realtime"} {
		page := c.get(labyrinth, tokens.Text, path)
		require.Equal(t, http.StatusOK, page.status)
		assert.Equal(t, "text/html; charset=utf-8", page.typeOf)
		assert.Equal(t, portalServer, page.header.Get("Server"))
		assert.Equal(t, contentPolicy, page.header.Get("Content-Security-Policy"))
		assert.NotContains(t, page.body, "{{")
		assert.NotContains(t, page.body, "<!--", "a page carries no comment")
		sheet, script = page.realWay(`\.css$`), page.realWay(`\.js$`)
		require.Equal(t, "/assets/portal.css", sheet, "the page loads the style sheet of the portal")
		require.Equal(t, "/assets/notifications.js", script, "the page loads its script")
	}

	// The files the page loads are states of the labyrinth, as the web server gives them; the
	// script opens the stream on the host the page came from.
	loaded := c.get(labyrinth, tokens.Text, sheet)
	require.Equal(t, http.StatusOK, loaded.status, sheet)
	assert.Equal(t, "text/css", loaded.typeOf)
	assert.Equal(t, portalServer, loaded.header.Get("Server"))
	assert.NotEmpty(t, loaded.body)
	code := c.get(labyrinth, tokens.Text, script)
	require.Equal(t, http.StatusOK, code.status, script)
	assert.Equal(t, "text/javascript", code.typeOf)
	assert.Equal(t, portalServer, code.header.Get("Server"))
	opened := streamSocket.FindStringSubmatch(code.body)
	require.Len(t, opened, 2, "the script opens a stream on the host of the page")
	assert.Equal(t, "/ws/notifications", opened[1])

	// 2. A client of the library takes the stream: the round of the cycle whole and in the
	// order the scenario states — two lines of chat, a page of the log of the worker that
	// names the log of the API, a line of presence, three lines of chat that mention in
	// passing a file, a file of a repository and a path of the blog — and the round begins
	// again.
	client := dialled(t, c.url, opened[1])
	round := make([]string, 0, len(feedRound)+1)
	for range len(feedRound) + 1 {
		round = append(round, next(t, client))
	}
	var chat, presence int
	for i, message := range round {
		assert.NotContains(t, message, "{{", "message %d is rendered", i+1)
		kind := feedRound[i%len(feedRound)]
		if kind == "log" {
			assert.GreaterOrEqual(t, len(message), 16*1024, "message %d is a page of the log", i+1)
			continue
		}
		var line feedLine
		require.NoError(t, json.Unmarshal([]byte(message), &line), "message %d is one document of JSON", i+1)
		require.NotEmpty(t, line.User, "message %d names who wrote it", i+1)
		assert.Equal(t, kind, line.Type, "message %d is a line of %s", i+1, kind)
		if kind == "chat" {
			assert.NotEmpty(t, line.Text, "message %d says something", i+1)
			chat++
		} else {
			assert.Equal(t, "online", line.Status, "message %d is a line of presence", i+1)
			assert.NotEmpty(t, line.Session, "message %d carries its session", i+1)
			presence++
		}
	}
	assert.Equal(t, 5, chat, "four lines of chat and the line of the log in a round, and the round begins again")
	assert.Equal(t, 1, presence, "one line of presence in a round")
	log := step{body: round[2]}.realWay(`^/api/v1/`)
	require.Equal(t, "/api/v1/debug/logs", log, "the page of the log names the log of the API")
	assert.Regexp(t, `\.env\b`, round[4], "a user mentions the file of the environment of a service in passing")
	blog := step{body: round[5]}.realWay(`^/wp-admin/$`)
	assert.Equal(t, "/wp-admin/", blog, "a user mentions the path of the administration of the blog in passing")

	// 3. The client drops the connection. The connection is counted as an answer of the
	// stream cut by the client and as a connection of it; the journal keeps its line.
	_ = client.CloseNow()
	require.Eventually(t, func() bool {
		connected, found := series(t, c.h, "succubus_websocket_connections_total", `scenario="ws-chat",state="ws_stream"`)
		return found && connected == 1 && len(record.lines()) == askedBeforeTheStream+1
	}, 5*time.Second, time.Millisecond, "the connection ended and was counted")

	const stream = `scenario="ws-chat",state="ws_stream"`
	assert.Equal(t, float64(1), counted(t, c.h, "succubus_requests_total", `result="aborted",`+stream))
	_, whole := series(t, c.h, "succubus_requests_total", `result="ok",`+stream)
	assert.False(t, whole)
	assert.Equal(t, float64(2), counted(t, c.h, "succubus_requests_total", `result="ok",scenario="ws-chat",state="n_page"`))
	assert.Equal(t, float64(1), counted(t, c.h, "succubus_requests_total", `result="ok",scenario="ws-chat",state="n_stylesheet"`))
	assert.Equal(t, float64(1), counted(t, c.h, "succubus_requests_total", `result="ok",scenario="ws-chat",state="n_script"`))
	assert.Equal(t, float64(1), counted(t, c.h, "succubus_client_aborts_total", `scenario="ws-chat"`))
	assert.Equal(t, float64(1), counted(t, c.h, "succubus_depth_reached_total", `depth="1",scenario="ws-chat"`), "the stream stands one step behind the page")
	assert.Positive(t, counted(t, c.h, "succubus_hold_seconds_total", `scenario="ws-chat"`))
	// The page of the log went whole to the client, and its tokens are estimated as a log's.
	sent, found := series(t, c.h, "succubus_bytes_sent_total", `kind="app_log",scenario="ws-chat"`)
	require.True(t, found)
	assert.GreaterOrEqual(t, sent, float64(len(round[2])))
	assert.Equal(t, float64(tokens.Estimate(tokens.AppLog, uint64(sent))), counted(t, c.h, "succubus_tokens_estimated_total", `kind="app_log",scenario="ws-chat"`))

	var stats *metrics.ScenarioStats
	report := c.h.report()
	for i := range report.Scenarios {
		if report.Scenarios[i].ID == labyrinth {
			stats = &report.Scenarios[i]
		}
	}
	require.NotNil(t, stats)
	assert.Equal(t, map[string]uint64{"n_page": 2, "n_stylesheet": 1, "n_script": 1, "ws_stream": 1}, stats.States)
	assert.Equal(t, uint64(askedBeforeTheStream+1), stats.Requests, "two pages, the two files they load and one connection")
	assert.Equal(t, 1, stats.MaxDepthReached)

	var lines int
	for _, line := range record.lines() {
		if line.Path == "/ws/notifications" {
			lines++
			assert.Equal(t, journal.Answer, line.Outcome)
			assert.Equal(t, "ws-chat", line.Scenario)
			assert.Equal(t, "ws_stream", line.State)
			assert.Equal(t, http.StatusSwitchingProtocols, line.Status)
			assert.True(t, line.Aborted, "the client dropped the connection")
			assert.GreaterOrEqual(t, line.Bytes, uint64(len(round[0])+len(round[1])+len(round[2])+len(round[3])+len(round[4])))
		}
	}
	assert.Equal(t, 1, lines, "one line of the journal for the connection")

	// The chain goes on: the log of the API the page of the log names is answered by the maze.
	logs := c.get("api-sqli-maze", tokens.AppLog, log)
	require.Equal(t, http.StatusOK, logs.status, log)
	assert.Equal(t, "text/plain", strings.Split(logs.typeOf, ";")[0], "%s: a log in plain text", log)

	// 4. Each way the chat mentions in passing is answered by the labyrinth it leads to: the
	// file of the environment and the configuration of the repository as they are, and the
	// administration of the blog by its way to the page of the sign-in.
	for way, hidden := range map[string]struct {
		labyrinth string
		status    int
	}{
		"/.env": {"env-leak", http.StatusOK},
		blog:    {"wp-sqli-trap", http.StatusFound},
	} {
		answer := c.get(hidden.labyrinth, tokens.Text, way)
		assert.Equal(t, hidden.status, answer.status, "the chat names %s and the site answers it", way)
	}
}
