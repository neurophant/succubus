// SPDX-License-Identifier: MIT

package engine

import (
	"context"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// lifetime is how long a session lives in the tests: the configuration's default.
const lifetime = 30 * time.Minute

// callers is how many callers reach one key at once in the tests: the plan's acceptance
// criterion for the sessions.
const callers = 1000

// agent is the user agent of the sessions of the tests.
const agent = "curl/8.5.0"

func TestKey(t *testing.T) {
	assert.Equal(t, "10.0.0.1", Key("10.0.0.1", "curl/8.5.0", false), "by address alone")
	assert.Equal(t, "10.0.0.1\x00curl/8.5.0", Key("10.0.0.1", "curl/8.5.0", true), "by address and agent")
	assert.Equal(t, Key("10.0.0.1", "curl/8.5.0", true), Key("10.0.0.1", "curl\r\n/8.5.0\x00", true), "a control character does not tell sessions apart")

	const word = "Agent " // six bytes, so the limit falls inside a word
	long := strings.Repeat(word, agentMaxBytes)
	_, agent, _ := strings.Cut(Key("10.0.0.1", long, true), "\x00")
	assert.True(t, strings.HasPrefix(long, agent), "the agent is cut, keeping its beginning")
	assert.Len(t, agent, agentMaxBytes)

	const wide = "Ж" // two bytes in UTF-8
	_, agent, _ = strings.Cut(Key("10.0.0.1", strings.Repeat(wide, agentMaxBytes), true), "\x00")
	assert.Equal(t, strings.Repeat(wide, agentMaxBytes/len(wide)), agent)
	assert.True(t, utf8.ValidString(agent), "the cut falls on the boundary of a character")
}

func TestStore_TTL(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const renewAt = lifetime - time.Minute // the last moment a request finds the session
		const sweep = time.Minute              // the janitor's period
		store := NewStore(StoreOptions{Seed: 1, SessionTTL: lifetime, SweepEvery: sweep})
		ctx, cancel := context.WithCancel(context.Background())
		defer func() {
			cancel()
			synctest.Wait()
		}()
		go store.Run(ctx)

		first := store.GetOrCreate("one", "10.0.0.1", agent)
		time.Sleep(renewAt)
		assert.Same(t, first, store.GetOrCreate("one", "10.0.0.1", agent), "a request before the lifetime passed finds the session")

		time.Sleep(lifetime - sweep)
		synctest.Wait()
		assert.Equal(t, 1, store.Len(), "the lifetime started again at the second request")

		time.Sleep(2 * sweep)
		synctest.Wait()
		assert.Zero(t, store.Len(), "a lifetime after its last request the session is removed")

		again := store.GetOrCreate("one", "10.0.0.1", agent)
		assert.NotSame(t, first, again, "a removed session is made anew")
		assert.Equal(t, first.Seed, again.Seed, "and its seed follows its key")
	})
}

func TestStore_Evict(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const later = time.Minute // what tells the moments of the sessions apart
		store := NewStore(StoreOptions{Seed: 1, SessionTTL: lifetime, MaxSessions: 2})
		older := store.GetOrCreate("older", "10.0.0.1", agent)
		time.Sleep(later)
		newer := store.GetOrCreate("newer", "10.0.0.2", agent)
		time.Sleep(later)

		third := store.GetOrCreate("third", "10.0.0.3", agent)
		assert.Equal(t, 2, store.Len(), "the store never keeps more than its limit")
		assert.EqualValues(t, 1, store.Counts().Evicted, "the session seen earliest made room")

		time.Sleep(later)
		assert.Same(t, newer, store.GetOrCreate("newer", "10.0.0.2", agent), "a session that stays is the same")
		time.Sleep(later)
		assert.NotSame(t, older, store.GetOrCreate("older", "10.0.0.1", agent), "the session that made room is made anew")
		assert.Equal(t, 2, store.Len())
		assert.EqualValues(t, 2, store.Counts().Evicted, "and the one seen before the others made room for it")
		assert.NotSame(t, third, store.GetOrCreate("third", "10.0.0.3", agent), "it was the one seen before the others")
	})
}

func TestStore_Counts(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := NewStore(StoreOptions{Seed: 1, SessionTTL: lifetime, MaxSessions: 2, SweepEvery: time.Minute})
		ctx, cancel := context.WithCancel(context.Background())
		defer func() {
			cancel()
			synctest.Wait()
		}()
		go store.Run(ctx)
		assert.Equal(t, Counts{Tracks: map[string]int{}}, store.Counts(), "a new store counted nothing")

		const later = time.Minute // what tells the moments of the sessions apart
		store.GetOrCreate("one", "10.0.0.1", agent)
		time.Sleep(later)
		store.GetOrCreate("two", "10.0.0.2", agent)
		time.Sleep(later)
		store.GetOrCreate("three", "10.0.0.3", agent)
		assert.Equal(t, Counts{Active: 2, Created: 3, Evicted: 1, Tracks: map[string]int{}}, store.Counts(),
			"the third session made room by removing the one seen earliest")

		time.Sleep(lifetime + 2*later)
		synctest.Wait()
		assert.Equal(t, Counts{Created: 3, Expired: 2, Evicted: 1, Tracks: map[string]int{}}, store.Counts(),
			"the sessions whose lifetime passed were removed, and counted")
	})
}

func TestStore_Sessions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		store := NewStore(StoreOptions{Seed: 1, SessionTTL: lifetime})
		start := time.Now()
		made := store.GetOrCreate("one", "10.0.0.1", "curl/8.5.0\r\n")
		assert.Equal(t, "curl/8.5.0", made.Agent, "the agent of the session is the one the key knows: no control character")

		time.Sleep(time.Minute)
		store.GetOrCreate("one", "10.0.0.1", "another/1.0")
		made.Answered(400, 100, 2*time.Second)
		made.Answered(50, 12, time.Second)

		views := store.Sessions()
		require.Len(t, views, 1)
		view := views[0]
		assert.Equal(t, SessionView{
			IP:        "10.0.0.1",
			Agent:     "curl/8.5.0",
			FirstSeen: start,
			LastSeen:  start.Add(time.Minute),
			Requests:  2,
			Bytes:     450,
			Tokens:    112,
			Held:      3 * time.Second,
			Tracks:    []TrackView{},
		}, view, "the view tells what the session was answered and when it was seen; its agent is the one that made it")
	})
}

func TestStore_NoLimit(t *testing.T) {
	store := NewStore(StoreOptions{Seed: 1, SessionTTL: lifetime})
	for i := range callers {
		store.GetOrCreate(strings.Repeat("x", i+1), "10.0.0.1", agent)
	}
	assert.Equal(t, callers, store.Len(), "no limit set: nothing is evicted")
	assert.Zero(t, store.Counts().Evicted)
}

func TestStore_Concurrent(t *testing.T) {
	store := NewStore(StoreOptions{Seed: 1, SessionTTL: lifetime})
	sessions := make(chan *Session, callers)
	var wg sync.WaitGroup
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sessions <- store.GetOrCreate("one-key", "10.0.0.1", agent)
		}()
	}
	wg.Wait()
	close(sessions)

	first := <-sessions
	for sess := range sessions {
		assert.Same(t, first, sess)
	}
	assert.Equal(t, 1, store.Len(), "a thousand callers at once leave exactly one session")
}
