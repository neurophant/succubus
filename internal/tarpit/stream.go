// SPDX-License-Identifier: MIT

package tarpit

import (
	"context"
	"math/rand/v2"
	"net/http"
	"slices"
	"strconv"
	"time"
)

// Window is a span of time the seed draws a moment from: from its least to its most.
type Window struct {
	Least, Most time.Duration
}

// Stream is how a body is given in parts: the size of a part and the pauses between them.
type Stream struct {
	ChunkBytes int
	ChunkDelay Window
}

// Response is one answer as a scenario states it: the status, the headers, the body, the
// pause before the headers and — when the body is streamed — the size of a part and the
// pauses between the parts.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
	Delay  Window
	Stream *Stream // nil when the body goes in one part
}

// Result is what giving an answer came to.
type Result struct {
	BytesWritten uint64        // what the client took of the body
	Held         time.Duration // how long the client was held, from the start to its end
	Aborted      bool          // whether the client left before the answer was whole
}

// Serve gives an answer to a client: it waits the pause, states the status and the headers
// with the length of the body, and writes the body in parts with a flush after each and a
// pause between them — every pause drawn by the generator and multiplied by the scale. A
// client that ends its request, or a write that fails, ends the answer where it stands, and
// the result counts what the client took.
func Serve(ctx context.Context, w http.ResponseWriter, resp *Response, scale float64, rng *rand.Rand) Result {
	start := time.Now()
	var result Result
	done := func() Result {
		result.Held = time.Since(start)
		return result
	}

	if err := Delay(ctx, scaled(draw(rng, resp.Delay), scale)); err != nil {
		result.Aborted = true
		return done()
	}
	header := w.Header()
	for name, values := range resp.Header {
		header[http.CanonicalHeaderKey(name)] = slices.Clone(values)
	}
	header.Set("Content-Length", strconv.Itoa(len(resp.Body)))
	w.WriteHeader(resp.Status)

	part := len(resp.Body) // the whole body goes as one part when nothing streams it
	if resp.Stream != nil && resp.Stream.ChunkBytes > 0 {
		part = resp.Stream.ChunkBytes
	}
	for body := resp.Body; len(body) > 0; body = body[min(part, len(body)):] {
		n, err := w.Write(body[:min(part, len(body))])
		result.BytesWritten += uint64(n) //nolint:gosec // a write reports no count below zero
		if err != nil {
			result.Aborted = true
			return done()
		}
		if len(body) <= part {
			return done()
		}
		if err := http.NewResponseController(w).Flush(); err != nil {
			result.Aborted = true
			return done()
		}
		if err := Delay(ctx, scaled(draw(rng, resp.Stream.ChunkDelay), scale)); err != nil {
			result.Aborted = true
			return done()
		}
	}
	return done()
}

// draw returns a moment of a window by the generator: its least when the window is one
// moment, and one between its ends when it is wider.
func draw(rng *rand.Rand, window Window) time.Duration {
	if window.Most <= window.Least {
		return max(window.Least, 0)
	}
	return window.Least + time.Duration(rng.Int64N(int64(window.Most-window.Least)+1))
}

// scaled multiplies a pause by the scale of the delays.
func scaled(d time.Duration, scale float64) time.Duration {
	return time.Duration(float64(d) * scale)
}
