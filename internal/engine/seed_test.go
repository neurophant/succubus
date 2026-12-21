// SPDX-License-Identifier: MIT

package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSeeds(t *testing.T) {
	// The values measured when the derivation was written: a change of it shows here first.
	assert.Equal(t, uint64(12161954516460776928), Seed(7), "a run's seed with no name")
	assert.Equal(t, uint64(3257210614948406262), Seed(7, "a"), "one name")
	assert.Equal(t, uint64(9062601139084951893), Seed(7, "a", "b"), "two names")

	assert.Equal(t, Seed(7, "10.0.0.1", "alpha", "a_entry", "1"), Seed(7, "10.0.0.1", "alpha", "a_entry", "1"), "the same names give the same seed")
	assert.NotEqual(t, Seed(7, "ab"), Seed(7, "a", "b"), "two names are not one name")
	assert.NotEqual(t, Seed(7, "a"), Seed(8, "a"), "another run gives another seed")
	assert.NotEqual(t, Seed(7, "a"), Seed(7, "b"), "another name gives another seed")
	assert.NotEqual(t, Seed(7, "a", "1"), Seed(7, "a", "2"), "another visit gives another seed")

	// The chain of a response's seed: the session's key, the scenario, the state, the visit.
	const run = 7
	const key = "10.0.0.1"
	session := Seed(run, key)
	track := Seed(session, "alpha")
	assert.Equal(t, uint64(8626844216828347052), Seed(track, "a_entry", "1"))
}
