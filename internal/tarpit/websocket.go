// SPDX-License-Identifier: MIT

package tarpit

import (
	"context"
	"io"
	"math/rand/v2"
	"time"

	"github.com/coder/websocket"
)

// Message is one message of a stream as it was made: its bytes, and what gives back the
// memory they took — nothing when they took none.
type Message struct {
	Body    []byte
	Release func()
}

// WebSocket is a stream of messages over a WebSocket connection: the pause before every
// message, and the message by its number since the connection began — the caller makes it
// from what stands at that number's place in the cycle.
type WebSocket struct {
	Delay Window
	Next  func(index int) (Message, error)
}

// Sent is what the client took of one message: its number and its bytes.
type Sent struct {
	Index int
	Bytes uint64
}

// Served is what a stream over a connection came to.
type Served struct {
	Sent    []Sent        // what the client took of every message, in their order
	Held    time.Duration // how long the client was held, from the start to the end of the stream
	Aborted bool          // whether the client left before the stream ended
}

// ServeWebSocket gives a stream over a connection: before each message its pause, drawn by
// the generator and multiplied by the scale, then the message as a text frame. What the
// client sends back is read and kept nowhere; it ends the stream only by closing the
// connection or dropping it. The context bounds the hold: when it ends, the server closes
// the connection itself, with the closing of the protocol. A message that cannot be made
// ends the stream with its error. Nothing of the connection is left running when the
// function returns.
func ServeWebSocket(ctx context.Context, conn *websocket.Conn, stream *WebSocket, scale float64, rng *rand.Rand) (Served, error) {
	start := time.Now()
	var served Served

	// The reading runs under a context of its own, without the deadline of the hold: the
	// library closes the connection when the deadline of a reading passes, and the closing of
	// the protocol could not be sent. Once the reading ends — the client closed the connection
	// or dropped it — the connection is closed, and a pause in flight ends with it.
	readCtx, stopRead := context.WithCancel(context.Background())
	gone, read := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(read)
		_ = discard(readCtx, conn)
		byTheClient := readCtx.Err() == nil
		stopRead()
		_ = conn.CloseNow()
		if byTheClient {
			close(gone)
		}
	}()
	left := func() bool {
		select {
		case <-gone:
			return true
		default:
			return false
		}
	}
	// However the stream ends — a panic of the library among them — the connection is closed
	// with the protocol, the reading is stopped and ended, and nothing is left running.
	defer func() {
		_ = conn.Close(websocket.StatusNormalClosure, "")
		stopRead()
		<-read
	}()
	end := func(cause error, aborted bool) (Served, error) {
		served.Held = time.Since(start)
		served.Aborted = aborted
		return served, cause
	}

	for index := 0; ; index++ {
		timer := time.NewTimer(scaled(draw(rng, stream.Delay), scale))
		select {
		case <-ctx.Done():
			timer.Stop()
			return end(nil, left())
		case <-gone:
			timer.Stop()
			return end(nil, true)
		case <-timer.C:
		}
		message, err := stream.Next(index)
		if err != nil {
			return end(err, false)
		}
		err = conn.Write(ctx, websocket.MessageText, message.Body)
		if message.Release != nil {
			message.Release()
		}
		if err != nil {
			// While the hold stands, only the client can break a write.
			return end(nil, ctx.Err() == nil)
		}
		served.Sent = append(served.Sent, Sent{Index: index, Bytes: uint64(len(message.Body))})
	}
}

// discard reads what the client sends and keeps nothing of it — a frame of any size, a text
// or a blob — until the client closes the connection, drops it or the context ends.
func discard(ctx context.Context, conn *websocket.Conn) error {
	conn.SetReadLimit(-1)
	for {
		_, reader, err := conn.Reader(ctx)
		if err != nil {
			return err
		}
		if _, err := io.Copy(io.Discard, reader); err != nil {
			return err
		}
	}
}
