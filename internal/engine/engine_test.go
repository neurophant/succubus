// SPDX-License-Identifier: MIT

package engine

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/internal/scenario"
)

// The seed of every store of the tests: the run the tests stand on.
const storeSeed = 1

func loadEngine(t *testing.T) (*Engine, map[string]*scenario.Scenario) {
	t.Helper()
	res, err := scenario.Load("testdata", scenario.Limits{})
	require.NoError(t, err)
	byID := map[string]*scenario.Scenario{}
	for _, sc := range res.Scenarios {
		byID[sc.ID] = sc
	}
	return New(res.Scenarios, storeSeed), byID
}

func request(path string) *scenario.Request {
	return &scenario.Request{Method: "GET", Path: path}
}

func session(t *testing.T) *Session {
	t.Helper()
	store := NewStore(StoreOptions{Seed: storeSeed, SessionTTL: lifetime, SweepEvery: time.Minute})
	return store.GetOrCreate("one", "10.0.0.1", agent)
}

func TestRoute(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		engine, byID := loadEngine(t)
		sess := session(t)

		track, route := engine.Route(sess, request("/nomatch"))
		assert.Nil(t, track, "3. Nothing matches: the fallback answers")
		assert.Nil(t, route)

		track, route = engine.Route(sess, request("/common/z"))
		require.NotNil(t, track)
		assert.Equal(t, "zeta", track.Scenario, "2. Of the scenarios the session does not walk, the one of the higher priority comes first, whatever the names")
		assert.Same(t, &byID["zeta"].Routes[0], route)

		track, route = engine.Route(sess, request("/common/x/"))
		require.NotNil(t, track)
		assert.Equal(t, "aaa", track.Scenario, "of two scenarios of one priority, the name orders")
		assert.Same(t, &byID["aaa"].Routes[0], route)
		walked := track

		time.Sleep(time.Minute)
		track, route = engine.Route(sess, request("/common/z"))
		require.NotNil(t, track)
		assert.Same(t, walked, track, "1. A track the session already walks comes before a scenario it does not walk, of a higher priority")
		assert.Same(t, &byID["aaa"].Routes[0], route)

		track, route = engine.Route(sess, request("/alpha/specific"))
		require.NotNil(t, track)
		assert.Same(t, &byID["alpha"].Routes[0], route, "inside a scenario the first route in order wins")
		assert.Equal(t, "alpha", track.Scenario)

		track, _ = engine.Route(sess, request("/bb"))
		require.NotNil(t, track)
		assert.Equal(t, "bbb", track.Scenario, "a request no walked track matches opens the track of another scenario")
		later := track

		track, _ = engine.Route(sess, request("/common/x/y"))
		require.NotNil(t, track)
		assert.Same(t, later, track, "of the walked tracks whose routes match, the most recently used comes first")

		time.Sleep(time.Minute)
		track, route = engine.Route(sess, request("/common/x"))
		require.NotNil(t, track)
		assert.Same(t, walked, track, "a track is returned again, not made again")
		require.NotNil(t, engine.Step(track, route, request("/common/x")), "the request is answered: the track is used since")

		track, _ = engine.Route(sess, request("/common/x/y"))
		require.NotNil(t, track)
		assert.Same(t, walked, track, "used since, it now comes first")

		other := session(t)
		track, _ = engine.Route(other, request("/common/z"))
		require.NotNil(t, track)
		assert.Equal(t, "zeta", track.Scenario, "another session walks its own tracks")
	})
}

func TestStep(t *testing.T) {
	engine, byID := loadEngine(t)
	alpha := byID["alpha"]
	sess := session(t)
	track, route := engine.Route(sess, request("/alpha/anything"))
	require.NotNil(t, track)
	cold := request("/alpha/anything")

	first := engine.Step(track, route, cold)
	require.NotNil(t, first)
	assert.Equal(t, alpha.States["a_entry"], first.State, "1. A route puts the track on the route's target")
	assert.Same(t, &route.When, first.Guard, "the rule that let the track there is the route's")
	assert.Equal(t, 1, first.Visit)
	assert.Equal(t, 2, first.VisitNext)
	assert.Equal(t, Seed(track.Seed, "a_entry", "1"), first.Seed, "the seed of the response follows the state and the visit")
	assert.Equal(t, "a_entry", first.ID)
	assert.Equal(t, 1, first.Deeper, "a track that enters a scenario reaches its depth for the first time")

	hot := request("/alpha/anything")
	hot.RawQuery = "t=hot"
	second := engine.Step(track, route, hot)
	require.NotNil(t, second)
	assert.Equal(t, alpha.States["a_hot"], second.State, "2. The first transition whose when matches carries the track on")
	assert.Same(t, alpha.States["a_entry"].Next[0].When, second.Guard, "and its rule is the one handed back")
	assert.Equal(t, 1, second.Deeper, "and one depth deeper is one depth reached anew")

	third := engine.Step(track, route, cold)
	require.NotNil(t, third)
	assert.Equal(t, alpha.States["a_entry"], third.State, "without a match the track answers from the route's target again")
	assert.Equal(t, 2, third.Visit)
	assert.NotEqual(t, first.Seed, third.Seed, "another visit, another seed")
	assert.Equal(t, 3, track.steps)
	assert.Zero(t, third.Deeper, "a state the track had been as deep as reaches nothing anew")

	require.NotNil(t, engine.Step(track, route, hot))
	fourth := engine.Step(track, nil, cold)
	require.NotNil(t, fourth)
	assert.Equal(t, alpha.States["a_mid"], fourth.State, "an absent when matches every request: the track goes on from where it stands")
	assert.Nil(t, fourth.Guard, "no rule let it there")
	assert.Equal(t, 1, fourth.Deeper)
	fifth := engine.Step(track, nil, cold)
	require.NotNil(t, fifth)
	assert.Equal(t, alpha.States["a_end"], fifth.State, "and on again at the next request")
	sixth := engine.Step(track, nil, cold)
	require.NotNil(t, sixth)
	assert.Equal(t, alpha.States["a_end"], sixth.State, "a state without transitions keeps the track")
	assert.Equal(t, 2, sixth.Visit)
	assert.Zero(t, sixth.Deeper)

	seventh := engine.Step(track, route, cold)
	require.NotNil(t, seventh)
	assert.Equal(t, alpha.States["a_entry"], seventh.State, "a route puts the track back on its target")
	assert.Zero(t, seventh.Deeper, "back on a shallower state, the track reaches nothing anew")

	assert.Nil(t, engine.Step(&Track{Scenario: "alpha"}, nil, cold), "a track that stands nowhere yet cannot go on")
	assert.Nil(t, engine.Step(&Track{Scenario: "gone"}, route, cold), "a track of a scenario the engine no longer holds")
}

// The first step of a track is the first touch of its scenario by the session, and every step
// of a double says that its scenario is one.
func TestStep_FirstAndDouble(t *testing.T) {
	res, err := scenario.Check([]scenario.Source{{Name: "decoy.yaml", Data: []byte(
		"id: decoy\nname: \"A double\"\ntripwire: true\nroutes:\n  - when: { path: /decoy }\n    goto: root\nstates:\n  root:\n    body: \"decoy\"\n")}},
		scenario.Limits{})
	require.NoError(t, err)
	sess := session(t)
	decoy := New(res.Scenarios, storeSeed)
	track, route := decoy.Route(sess, request("/decoy"))
	require.NotNil(t, track)

	first := decoy.Step(track, route, request("/decoy"))
	require.NotNil(t, first)
	assert.True(t, first.First, "the first step of a track is the first touch of its scenario")
	assert.True(t, first.Double, "the scenario carries the flag of a double")
	second := decoy.Step(track, route, request("/decoy"))
	require.NotNil(t, second)
	assert.False(t, second.First, "a step after the first is no first touch")
	assert.True(t, second.Double)

	// A scenario without the flag: its steps are of no double, the first of them a first touch.
	engine, _ := loadEngine(t)
	plain, path := engine.Route(sess, request("/alpha/anything"))
	require.NotNil(t, plain)
	step := engine.Step(plain, path, request("/alpha/anything"))
	require.NotNil(t, step)
	assert.False(t, step.Double)
	assert.True(t, step.First)
}

// The seed of the names of a labyrinth is one for the labyrinth in the set: it stands over
// every session, every state and every visit, it is another for another labyrinth, and it
// derives from the seed of the run and the identifier of the labyrinth — while the seed of
// the response goes on changing with the track, the state and the visit.
func TestStep_SiteSeed(t *testing.T) {
	res, err := scenario.Check([]scenario.Source{
		{Name: "one.yaml", Data: []byte("id: one\nname: \"One\"\nroutes:\n  - when: { path: /one }\n    goto: a\n  - when: { path: /one/b }\n    goto: b\nstates:\n  a:\n    body: a\n  b:\n    body: b\n")},
		{Name: "two.yaml", Data: []byte("id: two\nname: \"Two\"\nroutes:\n  - when: { path: /two }\n    goto: a\nstates:\n  a:\n    body: a\n")},
	}, scenario.Limits{})
	require.NoError(t, err)
	store := NewStore(StoreOptions{Seed: storeSeed, SessionTTL: lifetime, SweepEvery: time.Minute})
	engine := New(res.Scenarios, store.Seed())

	siteSeeds, responseSeeds := map[string]map[uint64]bool{}, map[uint64]bool{}
	for _, key := range []string{"first", "second", "third"} {
		sess := store.GetOrCreate(key, "10.0.0.1", agent)
		for _, path := range []string{"/one", "/one/b", "/two"} {
			track, route := engine.Route(sess, request(path))
			require.NotNil(t, track)
			for range 3 {
				step := engine.Step(track, route, request(path))
				require.NotNil(t, step)
				if siteSeeds[track.Scenario] == nil {
					siteSeeds[track.Scenario] = map[uint64]bool{}
				}
				siteSeeds[track.Scenario][step.SiteSeed] = true
				responseSeeds[step.Seed] = true
			}
		}
	}
	assert.Equal(t, map[uint64]bool{Seed(storeSeed, "site", "one"): true}, siteSeeds["one"],
		"one seed of the names for the labyrinth, over every session, state and visit")
	assert.Equal(t, map[uint64]bool{Seed(storeSeed, "site", "two"): true}, siteSeeds["two"], "and another for another labyrinth")
	assert.Len(t, responseSeeds, 3*3*3, "every step has a seed of the response of its own: three visits, three states, three sessions")
}

func TestStep_RequestsToATrackTakeTheirStepsOneAfterAnother(t *testing.T) {
	engine, byID := loadEngine(t)
	sess := session(t)
	track, route := engine.Route(sess, request("/alpha/anything"))
	require.NotNil(t, track)

	visits := make(chan int, callers)
	var wg sync.WaitGroup
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			visits <- engine.Step(track, route, request("/alpha/anything")).Visit
		}()
	}
	wg.Wait()
	close(visits)

	seen := map[int]bool{}
	for visit := range visits {
		seen[visit] = true
	}
	assert.Len(t, seen, callers, "every step has its own visit number: no two parallel requests share one")
	assert.Equal(t, callers, track.steps)
	assert.Equal(t, callers, track.visits["a_entry"])
	assert.Equal(t, byID["alpha"].States["a_entry"], engine.Step(track, route, request("/alpha/anything")).State, "the walk goes on after them")
}

func TestStep_JumpsOverDepths(t *testing.T) {
	engine, _ := loadEngine(t)
	store := NewStore(StoreOptions{Seed: 1, SessionTTL: lifetime})
	sess := store.GetOrCreate("one", "10.0.0.1", agent)

	track, route := engine.Route(sess, request("/jump/anything"))
	require.NotNil(t, track)
	require.NotNil(t, engine.Step(track, route, request("/jump/anything")))
	far := engine.Step(track, nil, request("/jump/anything?go=1"))
	require.NotNil(t, far)
	assert.Equal(t, "j_far", far.ID)
	assert.Equal(t, 5, far.Deeper, "a jump to the fifth depth reaches the four it jumped over and its own")

	views := store.Sessions()
	require.Len(t, views, 1)
	require.Len(t, views[0].Tracks, 1)
	assert.Equal(t, TrackView{Scenario: "jump", State: "j_far", Depth: 5, Steps: 2}, views[0].Tracks[0],
		"the view tells where the track stands and how deep it got")
	assert.Equal(t, map[string]int{"jump": 1}, store.Counts().Tracks, "the live tracks are counted by scenario")
}

func TestDepths(t *testing.T) {
	engine, _ := loadEngine(t)
	assert.Equal(t, map[string]int{"aaa": 0, "alpha": 3, "bbb": 0, "jump": 5, "zeta": 0}, engine.Depths(),
		"the deepest state of each scenario, computed or given")
}
