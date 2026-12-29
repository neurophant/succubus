// SPDX-License-Identifier: MIT

package app

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/walk"
)

// stream reads C4: a state that streams over WebSocket takes the handshake and gives its
// first message after its pause, and a plain request to its path gets the fallback.
func (c *checker) stream() {
	if !c.site {
		c.noSite("C4")
		return
	}
	if len(c.streams()) == 0 {
		c.skipped("C4", "the set has no stream")
		return
	}
	ways := c.streamWays()
	if len(ways) == 0 {
		c.skipped("C4", "no way into a stream is a plain path, and none was named with --path")
		return
	}
	way := ways[0]
	address := "ws" + strings.TrimPrefix(c.target, "http") + way.path
	// The client of the site holds an answer for as long as the run may; the stream is bounded
	// by the context alone, for the handshake takes the connection out of a client's hands.
	dialling := &http.Client{Transport: c.client.Transport}
	ctx, cancel := context.WithTimeout(c.ctx, c.hold)
	defer cancel()
	started := time.Now()
	conn, res, err := websocket.Dial(ctx, address, &websocket.DialOptions{HTTPClient: dialling})
	if err != nil {
		c.add("C4", Fail, fmt.Sprintf("%s: the handshake is not taken: %v", address, err),
			"make the proxy pass the switching of the protocol — the headers of the upgrade and a timeout past the pause — as the recipes of the proxies do")
		return
	}
	defer func() { _ = conn.CloseNow() }()
	conn.SetReadLimit(-1)
	_, _, err = conn.Read(ctx)
	took := time.Since(started)
	if err != nil {
		c.add("C4", Fail, fmt.Sprintf("%s: the handshake was answered %d and no message came within %s: %v", address, res.StatusCode, c.hold, err),
			"raise the timeouts of the proxy past the pause of the stream, and make it pass the frames")
		return
	}
	if pause := scaled(time.Duration(way.stream.WS.MessageDelayMS.Min)*time.Millisecond, c.cfg.DelayScale); took < pause {
		c.add("C4", Fail, fmt.Sprintf("%s: the first message came in %s, and the stream pauses %s at least: the proxy buffers", address, took.Round(time.Millisecond), pause), "")
		return
	}
	plain := c.asks()(walk.Ask{Method: http.MethodGet, URL: way.path, Agent: c.agent("plain")})
	if plain.Err != nil || plain.Status != http.StatusNotFound {
		c.add("C4", Fail, fmt.Sprintf("%s asked without the handshake: %d, and the fallback of the tarpit is 404", address, plain.Status),
			"the proxy answers for the tarpit where the tarpit answers 404: read its rules for the path")
		return
	}
	c.add("C4", Pass, fmt.Sprintf("%s: %d, the first message after %s; without the handshake %d", address, res.StatusCode, took.Round(time.Millisecond), plain.Status), "")
}

// streams are the states of the labyrinths of the set that stream over WebSocket, in the order
// of the set: a double is not asked through the address of the site.
func (c *checker) streams() []*scenario.State {
	var states []*scenario.State
	for _, sc := range c.labyrinths() {
		states = append(states, walk.Streams(sc)...)
	}
	return states
}

// wayIn is a plain way into a state that streams: its path and the stream it leads to.
type wayIn struct {
	path   string
	stream *scenario.State
}

// streamWays are the plain ways into the streams of the set: the paths the walk asked and a
// stream answered, then the literal paths of the routes that lead to a stream.
func (c *checker) streamWays() []wayIn {
	var ways []wayIn
	take := func(path string, stream *scenario.State) {
		if !slices.ContainsFunc(ways, func(way wayIn) bool { return way.path == path }) {
			ways = append(ways, wayIn{path: path, stream: stream})
		}
	}
	for _, step := range c.steps {
		if step.Promised != nil && step.Promised.WS != nil {
			take(step.Ask.URL, step.Promised)
		}
	}
	for _, sc := range c.labyrinths() {
		for _, route := range sc.Routes {
			if state := sc.States[route.Goto]; state != nil && state.WS != nil && route.When.M != nil && route.When.M.Path != "" {
				take(route.When.M.Path, state)
			}
		}
	}
	return ways
}
