// SPDX-License-Identifier: MIT

package tarpit

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/generator"
)

// taker stands in for a client: it notes the status, the headers, every write and every
// flush, and fails the write it is told to.
type taker struct {
	header  http.Header
	status  int
	writes  []int // the bytes of every write, in their order
	flushes int
	failAt  int // the write that fails; none when zero
}

func newTaker() *taker { return &taker{header: http.Header{}} }

func (w *taker) Header() http.Header { return w.header }

func (w *taker) WriteHeader(status int) { w.status = status }

func (w *taker) Write(p []byte) (int, error) {
	w.writes = append(w.writes, len(p))
	if w.failAt == len(w.writes) {
		return 0, io.ErrClosedPipe
	}
	return len(p), nil
}

func (w *taker) Flush() { w.flushes++ }

// lostFlusher is a client whose flush fails: it is gone.
type lostFlusher struct{ taker }

func (w *lostFlusher) FlushError() error { return io.ErrClosedPipe }

// The windows of the answer the tests give: those of the reference scenario.
var (
	answerDelay  = Window{Least: 300 * time.Millisecond, Most: 900 * time.Millisecond}
	chunkPause   = Window{Least: 20 * time.Millisecond, Most: 60 * time.Millisecond}
	answerHeader = http.Header{"Content-Type": {"application/json"}, "X-Debug-Token": {"a", "b"}}
	oneSecond    = Window{Least: time.Second, Most: time.Second}
)

func streamed() *Response {
	return &Response{
		Status: 500,
		Header: answerHeader,
		Body:   bytes.Repeat([]byte("x"), 10),
		Delay:  answerDelay,
		Stream: &Stream{ChunkBytes: 4, ChunkDelay: chunkPause},
	}
}

func TestDelay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := context.Background()
		start := time.Now()

		// Nothing is waited for a pause that is none.
		require.NoError(t, Delay(ctx, 0))
		require.NoError(t, Delay(ctx, -time.Second))
		require.Equal(t, start, time.Now())

		// A pause is waited out whole.
		require.NoError(t, Delay(ctx, 1500*time.Millisecond))
		require.Equal(t, start.Add(1500*time.Millisecond), time.Now())

		// A context that ends cuts the pause where it stands.
		ended, cancel := context.WithCancel(ctx)
		defer cancel()
		time.AfterFunc(100*time.Millisecond, cancel)
		require.ErrorIs(t, Delay(ended, time.Hour), context.Canceled)
		require.Equal(t, start.Add(1600*time.Millisecond), time.Now())

		// A context already ended waits nothing.
		require.ErrorIs(t, Delay(ended, time.Hour), context.Canceled)
		require.Equal(t, start.Add(1600*time.Millisecond), time.Now())
	})
}

func TestStream(t *testing.T) {
	t.Run("in parts", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := newTaker()
			start := time.Now()

			result := Serve(context.Background(), w, streamed(), 1, generator.NewRNG(7))

			// Ten bytes in parts of four, a flush after every part but the last.
			require.Equal(t, []int{4, 4, 2}, w.writes)
			require.Equal(t, len(w.writes)-1, w.flushes)
			require.Equal(t, 500, w.status)
			require.Equal(t, http.Header{
				"Content-Length": {"10"},
				"Content-Type":   {"application/json"},
				"X-Debug-Token":  {"a", "b"},
			}, w.header)

			// The pause and the two pauses between the parts, each in its window.
			held := time.Since(start)
			require.GreaterOrEqual(t, held, answerDelay.Least+2*chunkPause.Least)
			require.LessOrEqual(t, held, answerDelay.Most+2*chunkPause.Most)
			assert.Equal(t, Result{BytesWritten: 10, Held: held}, result)
		})
	})

	t.Run("scaled", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			const scale = 0.001 // the scale of the tests of the server
			w := newTaker()
			start := time.Now()

			result := Serve(context.Background(), w, streamed(), scale, generator.NewRNG(7))

			require.Equal(t, []int{4, 4, 2}, w.writes)
			held := time.Since(start)
			require.GreaterOrEqual(t, held, time.Duration(float64(answerDelay.Least+2*chunkPause.Least)*scale))
			require.LessOrEqual(t, held, time.Duration(float64(answerDelay.Most+2*chunkPause.Most)*scale))
			assert.False(t, result.Aborted)
		})
	})

	t.Run("in one part", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := newTaker()
			resp := streamed()
			resp.Stream = nil
			start := time.Now()

			result := Serve(context.Background(), w, resp, 1, generator.NewRNG(7))

			require.Equal(t, []int{10}, w.writes)
			require.Zero(t, w.flushes)
			held := time.Since(start)
			require.GreaterOrEqual(t, held, answerDelay.Least)
			require.LessOrEqual(t, held, answerDelay.Most)
			assert.Equal(t, Result{BytesWritten: 10, Held: held}, result)
		})
	})

	t.Run("no pause and an empty body", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := newTaker()
			start := time.Now()

			result := Serve(context.Background(), w, &Response{Status: 204, Header: answerHeader}, 1, generator.NewRNG(7))

			require.Empty(t, w.writes)
			require.Equal(t, 204, w.status)
			require.Equal(t, "0", w.header.Get("Content-Length"))
			assert.Equal(t, Result{}, result)
			require.Equal(t, start, time.Now())
		})
	})
}

func TestStream_Abort(t *testing.T) {
	t.Run("the client ends its request between two parts", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := newTaker()
			resp := streamed()
			resp.Delay, resp.Stream.ChunkDelay = oneSecond, oneSecond
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			time.AfterFunc(2500*time.Millisecond, cancel)

			result := Serve(ctx, w, resp, 1, generator.NewRNG(7))

			// A part went at the first second and another at the second; the third waited
			// for a pause the client did not let end.
			require.Equal(t, []int{4, 4}, w.writes)
			assert.Equal(t, Result{BytesWritten: 8, Held: 2500 * time.Millisecond, Aborted: true}, result)
		})
	})

	t.Run("a write fails", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := newTaker()
			w.failAt = 3
			resp := streamed()
			resp.Delay, resp.Stream.ChunkDelay = oneSecond, oneSecond

			result := Serve(context.Background(), w, resp, 1, generator.NewRNG(7))

			require.Equal(t, []int{4, 4, 2}, w.writes)
			assert.Equal(t, Result{BytesWritten: 8, Held: 3 * time.Second, Aborted: true}, result)
		})
	})

	t.Run("a flush fails", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := &lostFlusher{taker{header: http.Header{}}}
			resp := streamed()
			resp.Delay, resp.Stream.ChunkDelay = oneSecond, oneSecond

			result := Serve(context.Background(), w, resp, 1, generator.NewRNG(7))

			require.Equal(t, []int{4}, w.writes)
			assert.Equal(t, Result{BytesWritten: 4, Held: time.Second, Aborted: true}, result)
		})
	})

	t.Run("the client ends its request before the headers", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			w := newTaker()
			resp := streamed()
			resp.Delay = oneSecond
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			time.AfterFunc(100*time.Millisecond, cancel)

			result := Serve(ctx, w, resp, 1, generator.NewRNG(7))

			require.Zero(t, w.status, "nothing was stated to the client")
			require.Empty(t, w.header)
			assert.Equal(t, Result{Held: 100 * time.Millisecond, Aborted: true}, result)
		})
	})
}
