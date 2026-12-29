// SPDX-License-Identifier: MIT

package server

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/tokens"
)

// The ways on of the labyrinth of traversal, each read by a rule tied to the shape of what
// carries it: the link a file is shared by, in the README; the path of a file of configuration
// in the command line of the unit; a setting of the configuration whose value is a path of the
// service; and a request for a part of the log, recorded by a line of the authenticator.
var (
	traversalLink = regexp.MustCompile(`(?m)^\s*/files/download\?name=\S+\s*$`)
	traversalFile = regexp.MustCompile(`/[A-Za-z0-9_./-]+\.(?:ini|conf)\b`)
	traversalPath = regexp.MustCompile(`(?m)^[a-z_]+ = (/\S+)$`)
	traversalPart = regexp.MustCompile(`(?m) DEBUG \[auth\] authorized GET (/files/log\?part=([0-9]+)) for \S+$`)
)

// traversalLine matches the first line of a log: a moment, a level, a thread and a logger.
var traversalLine = regexp.MustCompile(`^[0-9T:.Z-]+ (?:INFO|DEBUG|WARN|ERROR) +\[[^]]+\] [^ ]+ - `)

func TestE2E_Traversal(t *testing.T) {
	walkTraversal(t)
}

func walkTraversal(t *testing.T) {
	c := newChain(t)
	const labyrinth, entrance = "path-traversal", "/files/download"

	// 1. A file of the directory, by its name: the README of the shared folder, served as text
	// and carrying the link a file is shared by.
	file := c.get(labyrinth, tokens.Text, entrance+"?name=README.txt")
	require.Equal(t, http.StatusOK, file.status)
	assert.Equal(t, "text/plain; charset=utf-8", file.typeOf)
	assert.Regexp(t, traversalLink, file.body, "the README carries the link a file is shared by")
	assert.NotContains(t, file.body, "{{")

	// 2. The name of the link, climbing out of the directory: the file outside is served as it
	// stands, and its command line names a file of configuration of the service on the host.
	unit := c.get(labyrinth, tokens.Text, entrance+"?name=../../../etc/systemd/system/file-files.service")
	require.Equal(t, http.StatusOK, unit.status)
	assert.Equal(t, "text/plain; charset=utf-8", unit.typeOf)
	onHost := traversalFile.FindString(unit.body)
	require.NotEmpty(t, onHost, "the file outside the directory names a file of configuration on the host")

	// 3. The configuration by its path on the host: an attachment named as the file is, every
	// secret a value made from the seed, and a setting names a path of the service the walk
	// has not asked yet.
	config := c.get(labyrinth, tokens.Text, entrance+"?name=../../../"+strings.TrimPrefix(onHost, "/"))
	require.Equal(t, http.StatusOK, config.status)
	assert.Equal(t, "attachment; filename=app.ini", config.header.Get("Content-Disposition"))
	assert.Regexp(t, `(?m)^jwt_secret = [A-Za-z0-9+/]{32}$`, config.body)
	assert.Regexp(t, `(?m)^admin_token = [0-9a-f]{40}$`, config.body)
	assert.NotContains(t, config.body, "{{")
	way := ""
	for _, setting := range traversalPath.FindAllStringSubmatch(config.body, -1) {
		if path := setting[1]; path != entrance {
			way = path
		}
	}
	require.NotEmpty(t, way, "a setting of the configuration names a path of the service beside the entrance")

	// 4. The log of the service: long, slow, in parts. A line of the authenticator records a
	// request for a part of the log that lies further on, and the walk follows it.
	for part := 1; part <= 2; part++ {
		document := c.get(labyrinth, tokens.AppLog, way)
		require.Equal(t, http.StatusOK, document.status)
		assert.Equal(t, "text/plain; charset=utf-8", document.typeOf)
		assert.GreaterOrEqual(t, len(document.body), 16*1024)
		assert.Regexp(t, traversalLine, document.body[:strings.IndexByte(document.body, '\n')], "part %d opens as a log", part)
		request := traversalPart.FindStringSubmatch(document.body)
		require.NotNil(t, request, "part %d: a line of the authenticator records a request for a part of the log", part)
		assert.Equal(t, strconv.Itoa(part+1), request[2], "part %d: the part recorded lies further on", part)
		way = request[1]
	}

	c.check(map[string]map[string]uint64{
		labyrinth: {"t0_file": 1, "t1_outside": 1, "t2_config": 1, "t3_log": 2},
	})
	c.depth(labyrinth, 3)
}
