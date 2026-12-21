// SPDX-License-Identifier: MIT

package tarpit

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/goleak"

	"github.com/neurophant/succubus/internal/generator"
)

// pair is a connection over WebSocket over a real socket: the end the tarpit holds and the
// client on its other end.
type pair struct {
	server *websocket.Conn
	client *websocket.Conn
}

// connect opens a connection over WebSocket over a real socket and returns both of its ends.
func connect(t *testing.T) pair {
	t.Helper()
	accepted := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err == nil {
			accepted <- conn
		}
	}))
	t.Cleanup(srv.Close)
	client, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = client.CloseNow() })
	select {
	case conn := <-accepted:
		return pair{server: conn, client: client}
	case <-time.After(time.Second):
		t.Fatal("the end of the tarpit never took the connection")
		return pair{}
	}
}

// take reads the next message of the client's end as text.
func take(t *testing.T, client *websocket.Conn) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	kind, data, err := client.Read(ctx)
	require.NoError(t, err)
	assert.Equal(t, websocket.MessageText, kind)
	return string(data)
}

// outcome is what giving a stream came to, as the goroutine that gave it reports.
type outcome struct {
	served Served
	err    error
}

// give starts giving a stream over the end of the tarpit and reports what it came to.
func give(ctx context.Context, conn *websocket.Conn, stream *WebSocket, scale float64) <-chan outcome {
	done := make(chan outcome, 1)
	go func() {
		served, err := ServeWebSocket(ctx, conn, stream, scale, generator.NewRNG(1))
		done <- outcome{served: served, err: err}
	}()
	return done
}

func settled(t *testing.T, done <-chan outcome) outcome {
	t.Helper()
	select {
	case result := <-done:
		return result
	case <-time.After(10 * time.Second):
		t.Fatal("the stream never ended")
		return outcome{}
	}
}

// counter is a stream whose every message says its number, until the number it cannot make;
// a message at the number of its gate says it was asked for and is made only once the gate
// opens.
type counter struct {
	until    int           // the message that cannot be made; none when below zero
	gate     int           // the message that waits for the gate; none when below zero
	asked    chan int      // the number of the message that reached the gate
	open     chan struct{} // the gate
	made     []int         // the numbers asked for, once the stream ended
	released int
}

func (c *counter) next(index int) (Message, error) {
	c.made = append(c.made, index)
	if index == c.gate {
		c.asked <- index
		<-c.open
	}
	if index == c.until {
		return Message{}, errors.New("the message cannot be made")
	}
	return Message{Body: []byte(fmt.Sprintf("message %d", index)), Release: func() { c.released++ }}, nil
}

// atTheGate is a counter with a gate at the message given; counting is one that fails to
// make the message given.
func atTheGate(gate int) *counter {
	return &counter{until: -1, gate: gate, asked: make(chan int, 1), open: make(chan struct{})}
}

func counting(until int) *counter {
	return &counter{until: until, gate: -1}
}

// closedByServer reads the next message of the client's end and holds that it is the closing
// of the protocol: what the tarpit sends when the stream ends and the client stands there.
func closedByServer(t *testing.T, client *websocket.Conn) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, _, err := client.Read(ctx)
	require.Error(t, err)
	assert.Equal(t, websocket.StatusNormalClosure, websocket.CloseStatus(err), "the closing of the protocol, as the library states it: %v", err)
}

func TestWebSocket_Stream(t *testing.T) {
	defer goleak.VerifyNone(t)

	t.Run("the messages go by their numbers until the client drops", func(t *testing.T) {
		ends := connect(t)
		stream := atTheGate(5)
		done := give(context.Background(), ends.server, &WebSocket{Next: stream.next}, 1)

		for index := range 5 {
			assert.Equal(t, fmt.Sprintf("message %d", index), take(t, ends.client))
		}
		// The next message waits at the gate: the client is gone before it is written.
		select {
		case <-stream.asked:
		case <-time.After(time.Second):
			t.Fatal("the stream never asked for the message at the gate")
		}
		_ = ends.client.CloseNow()
		close(stream.open)

		result := settled(t, done)
		require.NoError(t, result.err)
		assert.True(t, result.served.Aborted, "the client left the stream")
		// The message of the gate may still find the socket open and be written to nobody, and
		// one more may be asked for before the leaving is seen: what went before is what the
		// client took.
		require.GreaterOrEqual(t, len(result.served.Sent), 5)
		for index := range 5 {
			assert.Equal(t, Sent{Index: index, Bytes: uint64(len(fmt.Sprintf("message %d", index)))}, result.served.Sent[index])
		}
		require.GreaterOrEqual(t, len(stream.made), 6)
		assert.Equal(t, []int{0, 1, 2, 3, 4, 5}, stream.made[:6], "every message is asked for by its number, from zero")
		assert.Equal(t, len(stream.made), stream.released, "every message made gives its memory back, written or not")
	})

	t.Run("the messages go by their numbers until the client closes", func(t *testing.T) {
		ends := connect(t)
		stream := atTheGate(3)
		done := give(context.Background(), ends.server, &WebSocket{Next: stream.next}, 1)

		for index := range 3 {
			assert.Equal(t, fmt.Sprintf("message %d", index), take(t, ends.client))
		}
		require.NoError(t, ends.client.Close(websocket.StatusNormalClosure, "enough"))
		close(stream.open)

		result := settled(t, done)
		require.NoError(t, result.err)
		assert.True(t, result.served.Aborted)
		assert.Len(t, result.served.Sent, 3)
	})

	t.Run("the hold ends the stream and the connection is closed with the protocol", func(t *testing.T) {
		ends := connect(t)
		stream := atTheGate(-1)
		ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
		defer cancel()
		pause := Window{Least: 50 * time.Millisecond, Most: 50 * time.Millisecond}
		done := give(ctx, ends.server, &WebSocket{Delay: pause, Next: stream.next}, 1)

		var taken int
		for {
			read, stop := context.WithTimeout(context.Background(), 5*time.Second)
			_, _, err := ends.client.Read(read)
			stop()
			if err != nil {
				require.Equal(t, websocket.StatusNormalClosure, websocket.CloseStatus(err), "the closing of the protocol, as the library states it: %v", err)
				break
			}
			taken++
		}

		result := settled(t, done)
		require.NoError(t, result.err)
		assert.False(t, result.served.Aborted, "the client stood there: the hold ended the stream")
		assert.GreaterOrEqual(t, taken, 3)
		assert.Len(t, result.served.Sent, taken)
		assert.GreaterOrEqual(t, result.served.Held, 250*time.Millisecond)
	})

	t.Run("the pauses scale", func(t *testing.T) {
		ends := connect(t)
		stream := atTheGate(-1)
		// A second between messages at the full scale: the hold of two seconds would end the
		// stream before the third message. At the scale of the tests they come at once.
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		done := give(ctx, ends.server, &WebSocket{Delay: oneSecond, Next: stream.next}, 0.001)

		for index := range 3 {
			assert.Equal(t, fmt.Sprintf("message %d", index), take(t, ends.client))
		}
		_ = ends.client.CloseNow()
		result := settled(t, done)
		require.NoError(t, result.err)
		assert.True(t, result.served.Aborted)
		assert.Len(t, result.served.Sent, 3)
	})

	t.Run("a message that cannot be made ends the stream with its error", func(t *testing.T) {
		ends := connect(t)
		stream := counting(2)
		done := give(context.Background(), ends.server, &WebSocket{Next: stream.next}, 1)

		assert.Equal(t, "message 0", take(t, ends.client))
		assert.Equal(t, "message 1", take(t, ends.client))
		closedByServer(t, ends.client)

		result := settled(t, done)
		require.EqualError(t, result.err, "the message cannot be made")
		assert.False(t, result.served.Aborted)
		assert.Len(t, result.served.Sent, 2)
		assert.Equal(t, 2, stream.released)
	})

	t.Run("what the client sends changes nothing", func(t *testing.T) {
		ends := connect(t)
		stream := atTheGate(-1)
		done := give(context.Background(), ends.server, &WebSocket{Next: stream.next}, 1)

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		require.NoError(t, ends.client.Write(ctx, websocket.MessageText, []byte("is anyone here?")))
		assert.Equal(t, "message 0", take(t, ends.client))
		// Past the limit of a message the library keeps by default: the stream goes on.
		require.NoError(t, ends.client.Write(ctx, websocket.MessageBinary, []byte(strings.Repeat("x", 100*1024))))
		assert.Equal(t, "message 1", take(t, ends.client))
		require.NoError(t, ends.client.Write(ctx, websocket.MessageText, []byte("ping")))
		assert.Equal(t, "message 2", take(t, ends.client))

		_ = ends.client.CloseNow()
		result := settled(t, done)
		require.NoError(t, result.err)
		assert.True(t, result.served.Aborted)
		assert.GreaterOrEqual(t, len(result.served.Sent), 3, "the stream went on past everything the client sent")
	})
}
