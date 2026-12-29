// SPDX-License-Identifier: MIT

package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"
)

// The labyrinths of the tests. The probe: a page that pauses and opens a deeper state by a
// header, a state with a generated document whose bait leads to the stream, and a state that
// streams over WebSocket. The double answers one word and counts as an alarm; it stands on an
// address of its own, and the check does not walk it through the address of the site. The walled
// labyrinth holds a state nothing opens. The locked one is entered by a route no plain GET
// takes. The lost one carries a bait that leads nowhere. The mirror reflects the query raw.
const (
	probe = `id: probe
name: "The probe"
routes:
  - when: { path: /probe }
    goto: page
  - when: { path: /socket }
    goto: live
states:
  page:
    headers: { Content-Type: "text/plain; charset=utf-8" }
    delay_ms: [300, 900]
    body: |-
      the next page opens with the header X-Step, at /probe
    next:
      - when: { header: X-Step, header_regex: '.+' }
        goto: deeper
  deeper:
    depth: 1
    bloat:
      kind: env_dump
      size_kb: 1
      bait: "the stream of the worker is /socket"
  live:
    depth: 1
    websocket:
      message_delay_ms: [50, 100]
      messages:
        - body: one
`
	twice = `id: twice
name: "The double"
tripwire: true
routes:
  - when: { path: /twice }
    goto: one
states:
  one:
    body: twice
`
	walled = `id: walled
name: "The walled labyrinth"
routes:
  - when: { path: /walled }
    goto: one
states:
  one:
    body: one
  two:
    depth: 1
    body: two
`
	locked = `id: locked
name: "The locked labyrinth"
routes:
  - when: { path_regex: '^/locked$', query_regex: '^token=[0-9]{4}$' }
    goto: one
states:
  one:
    body: one
`
	lost = `id: lost
name: "The lost bait"
routes:
  - when: { path: /lost }
    goto: one
states:
  one:
    bloat:
      kind: env_dump
      size_kb: 1
      bait: "the way on is /nowhere-at-all"
`
	mirror = `id: mirror
name: "The mirror"
routes:
  - when: { path: /mirror }
    goto: one
states:
  one:
    headers: { Content-Type: "text/plain; charset=utf-8" }
    reflect: raw
    body: "you asked for {{payload}}"
`
)

// quick is the configuration the runs of the tests stand on: the ports the system gives, no
// table on the terminal, the listener of the management on the loopback, and every pause at
// the thousandth of its length — a check of the tests waits for no pause.
const quick = "listen: \"127.0.0.1:0\"\nmanagement: { listen: \"127.0.0.1:0\" }\ndashboard: { enabled: false }\ndelay_scale: 0.001\n"

// run is a run of the tarpit a test checks.
type run struct {
	catch, management string // where the run answers: the site and the listener of the management
	config, scenarios string // the file of its configuration and the directory of its set
	stop              func() error
}

// running stands a run of the tarpit from the configuration and the labyrinths given and
// returns where it answers. The run ends with the test, or sooner by stop.
func running(t *testing.T, config string, labyrinths ...string) *run {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "scenarios")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	for i, text := range labyrinths {
		require.NoError(t, os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.yaml", i+1)), []byte(text), 0o600))
	}
	path := filepath.Join(root, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(config), 0o600))
	var logs lockedBuffer
	opts := Options{ConfigPath: path, ScenariosDir: dir, Err: &logs}
	standing, err := Load(opts)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, opts, standing, nil) }()
	r := &run{config: path, scenarios: dir}
	var once sync.Once
	r.stop = func() error {
		var err error
		once.Do(func() {
			cancel()
			err = <-served
		})
		return err
	}
	t.Cleanup(func() { assert.NoError(t, r.stop()) })

	catch, report := regexp.MustCompile(`catch_all="?([^"\s]+)"?`), regexp.MustCompile(`management="?([^"\s]+)"?`)
	require.Eventually(t, func() bool {
		log := logs.String()
		if found := catch.FindStringSubmatch(log); found != nil {
			r.catch = found[1]
		}
		if found := report.FindStringSubmatch(log); found != nil {
			r.management = found[1]
		}
		return r.catch != "" && r.management != ""
	}, time.Second, time.Millisecond, "the log of the run:\n%s", logs.String)
	return r
}

// against are the options of a check of the run as it stands: its site, its configuration,
// its set and its listener of the management.
func (r *run) against() CheckOptions {
	return CheckOptions{
		Options:    Options{ConfigPath: r.config, ScenariosDir: r.scenarios},
		Target:     "http://" + r.catch,
		Management: r.management,
	}
}

// lines are the lines of a check by the number of their check, in their order.
type lines map[string][]Line

// checked runs the check and returns its lines.
func checked(t *testing.T, opts CheckOptions) lines {
	t.Helper()
	got, err := Check(context.Background(), opts)
	require.NoError(t, err)
	byID := lines{}
	for _, line := range got {
		byID[line.ID] = append(byID[line.ID], line)
	}
	return byID
}

// stands asserts that a check said something, that every line of it came with the result
// given — the checks that say one line, or lines of one kind — and, where facts are named,
// that one of them holds every fact.
func (l lines) stands(t *testing.T, id, result string, fact ...string) {
	t.Helper()
	got := l[id]
	require.NotEmpty(t, got, "%s: the check says nothing", id)
	for _, line := range got {
		assert.Equal(t, result, line.Result, "%s: %s", id, line.Fact)
	}
	if len(fact) > 0 {
		assert.True(t, slices.ContainsFunc(got, func(line Line) bool { return holds(line.Fact, fact) }),
			"%s: no line holds %q; the lines are %v", id, fact, got)
	}
}

// says asserts that a check — one that says a line by labyrinth — has a line with the result
// given which holds every fact named.
func (l lines) says(t *testing.T, id, result string, fact ...string) {
	t.Helper()
	got := l[id]
	require.NotEmpty(t, got, "%s: the check says nothing", id)
	assert.True(t, slices.ContainsFunc(got, func(line Line) bool { return line.Result == result && holds(line.Fact, fact) }),
		"%s: no line of %s holds %q; the lines are %v", id, result, fact, got)
}

// holds says whether a fact holds every text given.
func holds(fact string, texts []string) bool {
	for _, text := range texts {
		if !strings.Contains(fact, text) {
			return false
		}
	}
	return true
}

// sprawl is a labyrinth of a number of states, each behind a path of its own: one request
// reaches one state, and nothing teaches the next.
func sprawl(count int) string {
	text := "id: sprawl\nname: \"The sprawl\"\nroutes:\n"
	for i := 1; i <= count; i++ {
		text += fmt.Sprintf("  - when: { path: /s%d }\n    goto: s%d\n", i, i)
	}
	text += "states:\n"
	for i := 1; i <= count; i++ {
		text += fmt.Sprintf("  s%d:\n    body: %d\n", i, i)
	}
	return text
}

// left is the lines of a configuration that leave agents alone.
func left(agents ...string) string {
	quoted := make([]string, len(agents))
	for i, agent := range agents {
		quoted[i] = strconv.Quote(agent)
	}
	return "exclude:\n  user_agents: [" + strings.Join(quoted, ", ") + "]\n"
}

// front stands a server before the run for the check to ask, standing in for a proxy: what it
// answers is the caller's.
func front(t *testing.T, answer http.HandlerFunc) string {
	t.Helper()
	srv := httptest.NewServer(answer)
	t.Cleanup(srv.Close)
	return srv.URL
}

// passed is a proxy that passes the site as it is, naming the client at the address given
// when one is given, and naming none otherwise.
func passed(t *testing.T, site, client string) string {
	t.Helper()
	target, err := url.Parse(site)
	require.NoError(t, err)
	proxy := &httputil.ReverseProxy{Rewrite: func(pr *httputil.ProxyRequest) {
		pr.SetURL(target)
		pr.Out.Header.Del("X-Real-IP")
		if client != "" {
			pr.Out.Header.Set("X-Real-IP", client)
		}
	}}
	return front(t, proxy.ServeHTTP)
}

// said is a proxy that answers for the site with a status, a type and a body of its own.
func said(status int, contentType, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

// cut is a proxy that names a length and gives less: a body cut on the way.
func cut(length int64, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Length", strconv.FormatInt(length, 10))
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, body)
	}
}

// TestCheck_Site reads C1 and what follows where the site answers not.
func TestCheck_Site(t *testing.T) {
	r := running(t, quick, probe, twice)
	checked(t, r.against()).stands(t, "C1", Pass, "answers 404")

	// Nobody listens where the target says: the checks that ask the site are not judged, and
	// the listener of the management is read all the same.
	closed := httptest.NewServer(http.NotFoundHandler())
	address := closed.Listener.Addr().String()
	closed.Close()
	opts := r.against()
	opts.Target = "http://" + address
	got := checked(t, opts)
	got.stands(t, "C1", Fail, "does not answer")
	for _, id := range []string{"C2", "C3", "C4", "C7", "C12"} {
		got.stands(t, id, Skip, "the site does not answer")
	}
	got.stands(t, "C10", Pass)
}

// TestCheck_Promised reads C2: the answers as promised, the pause not judged without a
// configuration, a status and a type rewritten on the way, and a pause a proxy takes away.
func TestCheck_Promised(t *testing.T) {
	r := running(t, quick, probe)
	checked(t, r.against()).says(t, "C2", Pass, "probe:", "answers as promised", "the first byte after the pause promised")

	opts := r.against()
	opts.ConfigPath = ""
	checked(t, opts).says(t, "C2", Pass, "the pauses not judged without --config")

	opts = r.against()
	opts.Target = front(t, said(http.StatusTeapot, "text/plain; charset=utf-8", "teapot"))
	checked(t, opts).says(t, "C2", Fail, "GET /probe: 418", "promises 200")

	opts = r.against()
	opts.Target = front(t, said(http.StatusOK, "text/html; charset=utf-8", "<p>a page</p>"))
	checked(t, opts).says(t, "C2", Fail, "text/html", "promises text/plain")

	// The pauses of a run stand whole, and a proxy that answers at once takes them away.
	slow := running(t, strings.Replace(quick, "0.001", "1", 1), probe)
	checked(t, slow.against()).says(t, "C2", Pass, "the first byte after the pause promised")
	opts = slow.against()
	opts.Target = front(t, said(http.StatusOK, "text/plain; charset=utf-8", "the next page opens with the header X-Step, at /probe"))
	checked(t, opts).says(t, "C2", Fail, "the first byte came in", "pauses 300ms at least")
}

// TestCheck_Whole reads C3: the bodies whole, one short of the size the state promises, and
// one short of the length the answer names.
func TestCheck_Whole(t *testing.T) {
	r := running(t, quick, probe)
	checked(t, r.against()).says(t, "C3", Pass, "probe: 2 bodies came whole")

	opts := r.against()
	opts.Target = front(t, said(http.StatusOK, "text/plain; charset=utf-8", "short"))
	checked(t, opts).says(t, "C3", Fail, "the body is 5 bytes", "promises from 1024 bytes")

	opts = r.against()
	opts.Target = front(t, cut(2000, "cut"))
	checked(t, opts).says(t, "C3", Fail, "the answer did not come whole")
}

// TestCheck_Stream reads C4: the stream opens and gives its message, a proxy takes the
// handshake for a plain request, and a set without a stream.
func TestCheck_Stream(t *testing.T) {
	r := running(t, quick, probe)
	checked(t, r.against()).stands(t, "C4", Pass, "/socket: 101", "without the handshake 404")

	opts := r.against()
	opts.Target = front(t, said(http.StatusOK, "text/plain; charset=utf-8", "no stream here"))
	checked(t, opts).stands(t, "C4", Fail, "the handshake is not taken")

	bare := running(t, quick, twice)
	checked(t, bare.against()).stands(t, "C4", Skip, "the set has no stream")
}

// TestCheck_Longest reads C5: skipped without --deep, the longest pause passing, and a proxy
// that cuts the hold with a status of its own.
func TestCheck_Longest(t *testing.T) {
	r := running(t, quick, probe)
	checked(t, r.against()).stands(t, "C5", Skip, "--deep")

	opts := r.against()
	opts.Deep = true
	checked(t, opts).stands(t, "C5", Pass, "GET /probe: 200")

	opts.Target = front(t, said(http.StatusGatewayTimeout, "text/plain; charset=utf-8", "timeout"))
	checked(t, opts).stands(t, "C5", Fail, "the proxy answered 504")
}

// TestCheck_ClientAddress reads C6: the run sees the client behind a proxy it trusts, the
// proxy itself behind one it does not, and the address of the proxy and of the check alike —
// a warning, not a failure — where the check stands where the proxy stands.
func TestCheck_ClientAddress(t *testing.T) {
	r := running(t, quick, probe)
	opts := r.against()
	site := opts.Target
	checked(t, opts).stands(t, "C6", Skip, "--proxy-ip")

	opts.Target, opts.ProxyIP = passed(t, site, "203.0.113.7"), "127.0.0.1"
	checked(t, opts).stands(t, "C6", Pass, "the run sees the check at 203.0.113.7")

	// The proxy trusted, the check on its host: the header carries the address of the check,
	// which is the address of the proxy — the line warns and names the mend.
	opts.Target, opts.ProxyIP = passed(t, site, "127.0.0.1"), "127.0.0.1"
	checked(t, opts).stands(t, "C6", Warn, "the address of the proxy and of the check alike")

	blind := running(t, quick+"trusted_proxies: []\n", probe)
	opts = blind.against()
	opts.Target, opts.ProxyIP = passed(t, opts.Target, "203.0.113.7"), "127.0.0.1"
	checked(t, opts).stands(t, "C6", Fail, "the proxy itself")

	// The proxy not trusted, the check on its host: the run sees the proxy, and fails.
	opts.Target, opts.ProxyIP = passed(t, opts.Target, "127.0.0.1"), "127.0.0.1"
	checked(t, opts).stands(t, "C6", Fail, "the proxy itself")
}

// TestLocal reads the test of the host: the loopback is the host of the check, in both
// families, and an address of no interface of it is not; what parses not is not.
func TestLocal(t *testing.T) {
	for _, address := range []string{"127.0.0.1", "127.4.5.6", "::1"} {
		require.True(t, local(address), address)
	}
	for _, address := range []string{"203.0.113.9", "::ffff:203.0.113.9", "not an address", ""} {
		require.False(t, local(address), address)
	}
}

// TestCheck_Allowlist reads C7: the agents of the operator and the crawler left alone, an
// agent of the operator answered, the crawler held where the configuration leaves it out, and
// held where the configuration names it.
func TestCheck_Allowlist(t *testing.T) {
	r := running(t, quick+left("MyMonitor/1.0", "(?i)googlebot"), probe)
	opts := r.against()
	opts.OwnAgents = []string{"MyMonitor/1.0"}
	checked(t, opts).stands(t, "C7", Pass, "agents asked: 2")

	r = running(t, quick+left("(?i)googlebot"), probe)
	opts = r.against()
	opts.OwnAgents = []string{"MyMonitor/1.0"}
	checked(t, opts).stands(t, "C7", Fail, `"MyMonitor/1.0" was answered 200`)

	// The configuration leaves the crawler out by itself: the crawler held is a warning.
	r = running(t, quick+left("MyMonitor/1.0"), probe)
	opts = r.against()
	opts.OwnAgents = []string{"MyMonitor/1.0"}
	checked(t, opts).stands(t, "C7", Warn, "was answered 200", "the search crawler will be held")

	// Without a configuration the crawler held is a failure.
	opts.ConfigPath = ""
	checked(t, opts).stands(t, "C7", Fail, "Googlebot", "was answered 200")

	// The configuration names the crawler, and the run holds it all the same: the run stands
	// on another configuration, or was not reloaded.
	named := filepath.Join(filepath.Dir(r.config), "named.yaml")
	require.NoError(t, os.WriteFile(named, []byte(quick+left("(?i)googlebot")+"\n"), 0o600))
	opts = r.against()
	opts.ConfigPath = named
	checked(t, opts).stands(t, "C7", Fail, "Googlebot", "was answered 200")
}

// TestCheck_Depth reads C8: every labyrinth walked to its depth, one stopped short, and no
// listener of the management named. A double is not counted.
func TestCheck_Depth(t *testing.T) {
	r := running(t, quick, probe, twice)
	checked(t, r.against()).stands(t, "C8", Pass, "1 labyrinth took a step")

	r = running(t, quick, twice)
	checked(t, r.against()).stands(t, "C8", Skip, "a double alone")

	r = running(t, quick, probe, walled)
	checked(t, r.against()).stands(t, "C8", Fail, "walled reached the depth 0 of 1")

	opts := r.against()
	opts.Management, opts.ConfigPath = "", ""
	checked(t, opts).stands(t, "C8", Skip, "--management")
}

// TestCheck_Tripwire reads C9: the counter of a double rises, stays where the path is no
// double's, and is not read without a path.
func TestCheck_Tripwire(t *testing.T) {
	r := running(t, quick, probe, twice)
	opts := r.against()
	checked(t, opts).stands(t, "C9", Skip, "--touch")

	opts.Touches = []string{"/twice"}
	checked(t, opts).stands(t, "C9", Pass, "/twice", "rose from")

	opts.Touches = []string{"/probe"}
	checked(t, opts).stands(t, "C9", Fail, "/probe", "did not rise")
}

// TestCheck_DoubleStandsApart reads that a double is not walked through the address of the
// site: a proxy that answers the path of the double as the site would and passes the rest
// gives no line of failure for the double — a skip names it — and the double is asked on the
// address of its own, the listener of the run, with --touch and no set named.
func TestCheck_DoubleStandsApart(t *testing.T) {
	r := running(t, quick, probe, twice)
	site := r.against()
	target, err := url.Parse(site.Target)
	require.NoError(t, err)
	proxy := &httputil.ReverseProxy{Rewrite: func(pr *httputil.ProxyRequest) { pr.SetURL(target) }}
	opts := r.against()
	opts.Target = front(t, func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/twice" {
			said(http.StatusOK, "text/html; charset=utf-8", "<html>a page of the site</html>")(w, req)
			return
		}
		proxy.ServeHTTP(w, req)
	})
	got := checked(t, opts)
	for id, line := range got {
		for _, one := range line {
			if one.Result == Fail && strings.Contains(one.Fact, "twice") {
				t.Errorf("%s fails on the double: %s", id, one.Fact)
			}
		}
	}
	got.says(t, "C12", Skip, "twice:", "a double stands on an address of its own")
	for _, id := range []string{"C2", "C3", "C8"} {
		for _, one := range got[id] {
			assert.NotContains(t, one.Fact, "twice", "%s says nothing of the double", id)
		}
	}
	got.says(t, "C12", Pass, "probe: 2 of 2 states reached")

	alone := r.against()
	alone.ScenariosDir, alone.Touches = "", []string{"/twice"}
	checked(t, alone).says(t, "C9", Pass, "/twice", "rose from")
}

// TestCheck_Exposition reads C10: the metrics exposed, something else at the address of the
// management, and no address named.
func TestCheck_Exposition(t *testing.T) {
	r := running(t, quick, probe)
	checked(t, r.against()).stands(t, "C10", Pass, "lines of the series succubus_")

	opts := r.against()
	opts.Management = strings.TrimPrefix(front(t, said(http.StatusOK, "text/plain; charset=utf-8", "nothing to read")), "http://")
	checked(t, opts).stands(t, "C10", Fail, "no series succubus_")

	opts = r.against()
	opts.Management, opts.ConfigPath = "", ""
	checked(t, opts).stands(t, "C10", Skip, "--management")
}

// TestCheck_Closed reads C11: the listener of the management on the loopback, on every
// interface, and no configuration named.
func TestCheck_Closed(t *testing.T) {
	r := running(t, quick, probe)
	checked(t, r.against()).stands(t, "C11", Pass, "on the loopback")

	open := filepath.Join(filepath.Dir(r.config), "open.yaml")
	require.NoError(t, os.WriteFile(open, []byte(strings.Replace(quick, `"127.0.0.1:0" }`, `"0.0.0.0:0" }`, 1)), 0o600))
	opts := r.against()
	opts.ConfigPath = open
	checked(t, opts).stands(t, "C11", Fail, "open from the outside")

	opts = r.against()
	opts.ConfigPath = ""
	checked(t, opts).stands(t, "C11", Skip, "--config")
}

// TestCheck_Labyrinth reads C12: every labyrinth walked to its last state with its baits
// leading somewhere; a state nothing opens; a bait that leads nowhere; a labyrinth no plain
// GET enters, opened by a way in named; the budget spent; and no set named.
func TestCheck_Labyrinth(t *testing.T) {
	r := running(t, quick, probe, twice)
	got := checked(t, r.against())
	got.says(t, "C12", Pass, "probe: 2 of 2 states reached")
	got.says(t, "C12", Skip, "twice: a double stands on an address of its own")
	got.says(t, "C12", Pass, "every path the baits of the set name is taken")

	r = running(t, quick, probe, walled)
	checked(t, r.against()).says(t, "C12", Fail, "walled: 1 of 2 states reached", "two, which nothing opened")

	r = running(t, quick, probe, lost)
	checked(t, r.against()).says(t, "C12", Fail, "the bait of lost, state one, names /nowhere-at-all, which no route of the set takes")

	r = running(t, quick, probe, locked)
	checked(t, r.against()).says(t, "C12", Fail, "locked: no route takes a plain GET")
	opts := r.against()
	opts.Paths = []string{"/locked?token=0000"}
	checked(t, opts).says(t, "C12", Pass, "locked: 1 of 1 states reached")

	r = running(t, quick, sprawl(walkBudget+5))
	checked(t, r.against()).says(t, "C12", Fail, "sprawl: 40 of 45 states reached", "the budget of 40 requests is spent")

	opts = r.against()
	opts.ScenariosDir = ""
	checked(t, opts).stands(t, "C12", Skip, "--scenarios")
}

// TestCheck_Realism reads C13: no warning where all is set, a warning by what is not, a
// labyrinth that reflects raw behind a proxy, one left out for reflecting raw, and no
// configuration named.
func TestCheck_Realism(t *testing.T) {
	all := quick + fmt.Sprintf("domains: [corp.example.com]\nrobots: |\n  User-agent: *\n  Disallow: /\nlog: { requests_file: %q }\n",
		filepath.Join(t.TempDir(), "requests.jsonl"))
	r := running(t, all, probe)
	checked(t, r.against()).stands(t, "C13", Pass, "no warning")

	r = running(t, quick, probe)
	got := checked(t, r.against())
	got.stands(t, "C13", Warn, "domains are not set")
	got.stands(t, "C13", Warn, "robots.txt is the text of the factory")
	got.stands(t, "C13", Warn, "the journal is off")

	r = running(t, quick+"raw_reflection: true\n", mirror)
	opts := r.against()
	opts.ProxyIP = "127.0.0.1"
	checked(t, opts).stands(t, "C13", Warn, "reflects raw stands in the set behind a proxy")

	r = running(t, quick, probe, mirror)
	checked(t, r.against()).stands(t, "C13", Warn, "the labyrinth is left out")

	opts = r.against()
	opts.ConfigPath = ""
	checked(t, opts).stands(t, "C13", Skip, "--config")
}

// TestCheck_Leaves reads that the check leaves nothing running behind it — no connection, no
// reader of a stream — once it has asked everything it can.
func TestCheck_Leaves(t *testing.T) {
	r := running(t, quick, probe, twice)
	opts := r.against()
	opts.Deep, opts.Touches, opts.OwnAgents = true, []string{"/twice"}, []string{"MyMonitor/1.0"}
	_, err := Check(context.Background(), opts)
	require.NoError(t, err)
	require.NoError(t, r.stop())
	goleak.VerifyNone(t)
}

// TestCheck_Failed reads what ends the binary: a failure does, a warning does not; a target
// that reads not; and where a site stands.
func TestCheck_Failed(t *testing.T) {
	assert.False(t, Failed([]Line{{Result: Pass}, {Result: Warn}, {Result: Skip}}))
	assert.True(t, Failed([]Line{{Result: Pass}, {Result: Fail}}))

	_, err := Check(context.Background(), CheckOptions{})
	assert.ErrorContains(t, err, "--target")
	for _, target := range []string{"ftp://127.0.0.1:8080", "http://127.0.0.1:8080/probe", "http://user@127.0.0.1:8080", "http://127.0.0.1:8080?x=1"} {
		_, err = Check(context.Background(), CheckOptions{Target: target})
		assert.Error(t, err, target)
	}
	// A site stands on the port of its scheme where none is written.
	for target, want := range map[string]string{
		"http://127.0.0.1:8080":      "http://127.0.0.1:8080",
		"127.0.0.1:8080":             "http://127.0.0.1:8080",
		"https://tarpit.example.com": "https://tarpit.example.com:443",
		"http://[::1]:8080":          "http://[::1]:8080",
		"http://[::1]":               "http://[::1]:80",
	} {
		got, err := siteOf(target)
		require.NoError(t, err, target)
		assert.Equal(t, want, got, target)
	}
}
