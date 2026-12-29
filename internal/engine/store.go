// SPDX-License-Identifier: MIT

// Package engine keeps the sessions of the clients and walks each of them through the
// scenarios: it tells which scenario a request belongs to and which state answers it.
package engine

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"
)

// agentMaxBytes is the most of a user agent's text that tells sessions apart: the
// owner's design decision.
const agentMaxBytes = 128

// StoreOptions names what a store of sessions is set up with; the configuration gives
// the values.
type StoreOptions struct {
	Seed        uint64        // the seed of the run, from which the seed of every session derives
	SessionTTL  time.Duration // how long a session lives after its last request
	MaxSessions int           // how many sessions live at once; zero is no limit
	SweepEvery  time.Duration // how often the sessions whose lifetime passed are removed
}

// Session is one client as the tarpit keeps it: what tells it apart, the seed everything
// of it derives from, the moments it was first and last seen, what it was answered, and a
// track for each scenario it walks through.
type Session struct {
	Key   string
	IP    string
	Agent string // the user agent of the request that made the session, as the key knows it
	Seed  uint64

	mu        sync.Mutex
	firstSeen time.Time
	lastSeen  time.Time
	tracks    map[string]*Track

	answered atomic.Uint64 // the answers of the scenarios the client got
	bytes    atomic.Uint64 // the bytes of their bodies written to the client
	tokens   atomic.Uint64 // the estimate of the tokens in those bytes
	held     atomic.Int64  // the time they held the client, in nanoseconds
}

// Track is a session's walk through one scenario: the state it stands on, how often it
// visited each state, how many steps it took, the deepest depth it reached and the moment
// it was last used. Every step is taken under its lock, so requests reaching one track at
// once take their steps one after another.
type Track struct {
	Scenario string
	Seed     uint64

	lastUsed atomic.Int64 // the moment of the last step, in nanoseconds
	mu       sync.Mutex
	state    string
	visits   map[string]int
	steps    int
	deepest  int // the deepest depth the track reached; a track that took no step has none, below zero
}

// Key returns what tells sessions apart: the client's address, followed by the user agent
// when the operator chose so. The agent loses its control characters and is cut, so that
// one agent spelled with such a difference stays one session.
func Key(ip, agent string, byAgent bool) string {
	if !byAgent {
		return ip
	}
	return ip + "\x00" + normalizeAgent(agent)
}

// normalizeAgent strips the control characters of a user agent and keeps its beginning.
func normalizeAgent(agent string) string {
	plain := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, agent)
	if len(plain) <= agentMaxBytes {
		return plain
	}
	end := agentMaxBytes
	for !utf8.RuneStart(plain[end]) {
		end--
	}
	return plain[:end]
}

// Store keeps the sessions in memory for as long as they are seen.
type Store struct {
	opts     StoreOptions
	mu       sync.RWMutex
	sessions map[string]*Session
	created  atomic.Uint64
	expired  atomic.Uint64
	evicted  atomic.Uint64
}

// NewStore returns an empty store of sessions.
func NewStore(opts StoreOptions) *Store {
	return &Store{opts: opts, sessions: map[string]*Session{}}
}

// Seed returns the seed of the run: the one every session of the store derives from.
func (s *Store) Seed() uint64 {
	return s.opts.Seed
}

// GetOrCreate returns the session of a key, made at its first request with the address and
// the user agent of it, and marks it seen now: its lifetime starts again at every request.
// However many callers reach one key at once, they all get the one session.
func (s *Store) GetOrCreate(key, ip, agent string) *Session {
	now := time.Now()
	s.mu.RLock()
	sess, known := s.sessions[key]
	s.mu.RUnlock()
	if known {
		sess.seen(now)
		return sess
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess, known = s.sessions[key]; known {
		sess.seen(now)
		return sess
	}
	sess = &Session{
		Key:       key,
		IP:        ip,
		Agent:     normalizeAgent(agent),
		Seed:      Seed(s.opts.Seed, key),
		firstSeen: now,
		lastSeen:  now,
		tracks:    map[string]*Track{},
	}
	if s.opts.MaxSessions > 0 && len(s.sessions) >= s.opts.MaxSessions {
		s.evictOldest()
	}
	s.sessions[key] = sess
	s.created.Add(1)
	return sess
}

// Answered counts into the session what one answer of a scenario came to: the bytes of its
// body written to the client, the estimate of the tokens in them, and the time the answer
// held the client.
func (s *Session) Answered(bodyBytes, tokens uint64, held time.Duration) {
	s.answered.Add(1)
	s.bytes.Add(bodyBytes)
	s.tokens.Add(tokens)
	s.held.Add(int64(held))
}

// Len returns how many sessions the store keeps now.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.sessions)
}

// Counts is what a store counted since it was made, and what it keeps now.
type Counts struct {
	Active  int            // the sessions the store keeps
	Created uint64         // the sessions made
	Expired uint64         // the sessions removed after their lifetime passed
	Evicted uint64         // the sessions removed to make room for others
	Tracks  map[string]int // the tracks the live sessions walk, by scenario
}

// Counts returns the counts of the store at the moment of the call.
func (s *Store) Counts() Counts {
	s.mu.RLock()
	defer s.mu.RUnlock()
	counts := Counts{
		Active:  len(s.sessions),
		Created: s.created.Load(),
		Expired: s.expired.Load(),
		Evicted: s.evicted.Load(),
		Tracks:  map[string]int{},
	}
	for _, sess := range s.sessions {
		sess.mu.Lock()
		for _, track := range sess.tracks {
			counts.Tracks[track.Scenario]++
		}
		sess.mu.Unlock()
	}
	return counts
}

// TrackView is a track as the outside reads it.
type TrackView struct {
	Scenario string
	State    string // where the track stands
	Depth    int    // the deepest depth the track reached, below zero when it took no step
	Steps    int
}

// SessionView is a session as the outside reads it.
type SessionView struct {
	IP        string
	Agent     string
	FirstSeen time.Time
	LastSeen  time.Time
	Requests  uint64        // the answers of the scenarios the client got
	Bytes     uint64        // the bytes of their bodies written to the client
	Tokens    uint64        // the estimate of the tokens in those bytes
	Held      time.Duration // the time they held the client
	Tracks    []TrackView
}

// Sessions returns the sessions the store keeps, each as it stood at the moment of the call.
func (s *Store) Sessions() []SessionView {
	s.mu.RLock()
	defer s.mu.RUnlock()
	views := make([]SessionView, 0, len(s.sessions))
	for _, sess := range s.sessions {
		views = append(views, sess.view())
	}
	return views
}

// view returns the session as the outside reads it, its tracks by the names of their scenarios.
func (s *Session) view() SessionView {
	s.mu.Lock()
	defer s.mu.Unlock()
	view := SessionView{
		IP:        s.IP,
		Agent:     s.Agent,
		FirstSeen: s.firstSeen,
		LastSeen:  s.lastSeen,
		Requests:  s.answered.Load(),
		Bytes:     s.bytes.Load(),
		Tokens:    s.tokens.Load(),
		Held:      time.Duration(s.held.Load()),
		Tracks:    make([]TrackView, 0, len(s.tracks)),
	}
	for _, name := range slices.Sorted(maps.Keys(s.tracks)) {
		view.Tracks = append(view.Tracks, s.tracks[name].view())
	}
	return view
}

// view returns the track as the outside reads it.
func (t *Track) view() TrackView {
	t.mu.Lock()
	defer t.mu.Unlock()
	return TrackView{Scenario: t.Scenario, State: t.state, Depth: t.deepest, Steps: t.steps}
}

// Run removes the sessions whose lifetime passed, at every sweep, until the context is
// done.
func (s *Store) Run(ctx context.Context) {
	ticker := time.NewTicker(s.opts.SweepEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.sweep(time.Now())
		}
	}
}

func (s *Store) sweep(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, sess := range s.sessions {
		if now.Sub(sess.LastSeen()) > s.opts.SessionTTL {
			delete(s.sessions, key)
			s.expired.Add(1)
		}
	}
}

// evictOldest removes the session that was last seen earliest; of two seen at one moment,
// the one whose key comes first. The store's lock is held.
func (s *Store) evictOldest() {
	var oldestKey string
	var oldest time.Time
	for key, sess := range s.sessions {
		seen := sess.LastSeen()
		if oldestKey == "" || seen.Before(oldest) || seen.Equal(oldest) && key < oldestKey {
			oldestKey, oldest = key, seen
		}
	}
	delete(s.sessions, oldestKey)
	s.evicted.Add(1)
}

// seen marks the session seen at a moment.
func (s *Session) seen(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastSeen = now
}

// LastSeen returns the moment of the session's last request.
func (s *Session) LastSeen() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastSeen
}

// track returns the session's track of a scenario, or nil.
func (s *Session) track(scenario string) *Track {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.tracks[scenario]
}

// trackFor returns the session's track of a scenario, made at its first use.
func (s *Session) trackFor(scenario string, seed uint64, now time.Time) *Track {
	s.mu.Lock()
	defer s.mu.Unlock()
	if track, known := s.tracks[scenario]; known {
		return track
	}
	track := &Track{Scenario: scenario, Seed: seed, visits: map[string]int{}, deepest: -1}
	track.lastUsed.Store(now.UnixNano())
	s.tracks[scenario] = track
	return track
}

// tracksByUse returns the session's tracks, the most recently used first; two tracks used
// at the same moment stand in the order of their scenarios' names.
func (s *Session) tracksByUse() []*Track {
	s.mu.Lock()
	defer s.mu.Unlock()
	tracks := make([]*Track, 0, len(s.tracks))
	for _, track := range s.tracks {
		tracks = append(tracks, track)
	}
	slices.SortFunc(tracks, func(a, b *Track) int {
		if order := cmp.Compare(b.lastUsed.Load(), a.lastUsed.Load()); order != 0 {
			return order
		}
		return strings.Compare(a.Scenario, b.Scenario)
	})
	return tracks
}
