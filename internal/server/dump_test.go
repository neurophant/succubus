// SPDX-License-Identifier: MIT

package server

import (
	"fmt"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/tokens"
)

// dumpVariable names the directory the dump of the answers is written into. It stands outside
// the tree: the dump is read, not committed.
const dumpVariable = "SUCCUBUS_DUMP_DIR"

// dumper writes what the client of a walk took into the directory the variable of the
// environment names: the answer of every step, a file a step; the messages of a stream; and at
// the end the states that answered. It stands nil outside TestDump_Responses and takes nothing
// then.
type dumper struct {
	t      *testing.T
	dir    string
	steps  int
	stream string
	chains []*chain
}

// dumping is the dumper of a run.
var dumping *dumper

// TestDump_Responses walks the release the way the walks of the chains do, asks besides the
// states no walk reaches, and writes what the client took into the directory SUCCUBUS_DUMP_DIR
// names: the dump the inventory of the weaknesses of the traps is read from. Without the
// variable nothing is written and the test passes.
func TestDump_Responses(t *testing.T) {
	dir := os.Getenv(dumpVariable)
	if dir == "" {
		return
	}
	require.NoError(t, os.MkdirAll(dir, 0o700)) //nolint:gosec // the directory is the one the variable of the environment names, chosen by whoever runs the test
	dumping = &dumper{t: t, dir: dir}
	t.Cleanup(func() {
		dumping.states()
		dumping = nil
	})

	walkEnvLeak(t)
	walkActuator(t)
	walkWP(t)
	walkXSS(t)
	walkWebSocket(t)
	walkTraversal(t)
	walkIDOR(t)

	// The states of the maze no walk reaches, each by the way of its route; the endpoint that
	// answers with a prohibition opens by the token its message asks for.
	c := newChain(t)
	c.get("api-sqli-maze", tokens.JSON, "/api/v1/users")
	c.get("api-sqli-maze", tokens.UsersJSON, "/api/v1/users?filter=1%27%20UNION%20SELECT%200x61646d696e--")
	c.get("api-sqli-maze", tokens.Text, "/api/v2/internal/debug/env")
	c.header.Set("X-Debug-Token", "anything")
	c.get("api-sqli-maze", tokens.AppLog, "/api/v2/internal/debug/env")
	c.get("api-sqli-maze", tokens.CSV, "/api/v2/internal/debug/s3")
	c.get("api-sqli-maze", tokens.SQLDump, "/api/v2/internal/debug/s3/download?key=full-backup-2026-11-30&part=1")
}

// started keeps a chain of the run: at the end its report names the states that answered.
func (d *dumper) started(c *chain) {
	if d == nil {
		return
	}
	d.chains = append(d.chains, c)
}

// answer writes the answer of a step: the scenario that answered, the request, the status, the
// headers and the body.
func (d *dumper) answer(scenario, method, target string, s step) {
	if d == nil {
		return
	}
	d.steps++
	var text strings.Builder
	fmt.Fprintf(&text, "scenario: %s\n> %s %s\n< %d %s\n", scenario, method, target, s.status, http.StatusText(s.status))
	for _, key := range slices.Sorted(maps.Keys(s.header)) {
		for _, value := range s.header[key] {
			fmt.Fprintf(&text, "%s: %s\n", key, value)
		}
	}
	text.WriteString("\n")
	text.WriteString(s.body)
	d.write(fmt.Sprintf("%03d_%s_%s.http", d.steps, method, fileName(target)), text.String())
}

// dial opens the file of the messages of a stream the client dials.
func (d *dumper) dial(path string) {
	if d == nil {
		return
	}
	d.steps++
	d.stream = fmt.Sprintf("%03d_STREAM_%s.txt", d.steps, fileName(path))
}

// message writes a message of the stream the client reads.
func (d *dumper) message(text string) {
	if d == nil {
		return
	}
	d.write(d.stream, text+"\n")
}

// states writes the states that answered over every walk of the run, a line a state, sorted and
// once.
func (d *dumper) states() {
	var lines []string
	for _, c := range d.chains {
		for _, s := range c.h.report().Scenarios {
			for state := range s.States {
				lines = append(lines, s.ID+" "+state)
			}
		}
	}
	slices.Sort(lines)
	d.write("states.txt", strings.Join(slices.Compact(lines), "\n")+"\n")
}

// write puts a text into a file of the directory.
func (d *dumper) write(name, text string) {
	require.NoError(d.t, os.WriteFile(filepath.Join(d.dir, name), []byte(text), 0o600))
}

// fileName turns a target into the name of a file: every character a name may not carry
// becomes an underscore.
func fileName(target string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			return r
		}
		return '_'
	}, target)
}
