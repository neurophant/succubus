// SPDX-License-Identifier: MIT

package tokens

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// counted keeps a result the compiler cannot drop between the runs of the allocation test.
var counted uint64

func TestEstimate(t *testing.T) {
	for kind := Kind(0); kind < Kind(len(names)); kind++ {
		t.Run(kind.String(), func(t *testing.T) {
			assert.EqualValues(t, 10, Estimate(kind, k10[kind]), "ten tokens take the bytes a token takes, ten times over")
			assert.Zero(t, Estimate(kind, 0), "no bytes carry no tokens")
			oneToken := (k10[kind] + 9) / 10 // the bytes a token takes, a whole number of them
			assert.Zero(t, Estimate(kind, oneToken-1), "fewer bytes than a token takes carry no tokens")
			assert.EqualValues(t, 1, Estimate(kind, oneToken), "the bytes a token takes carry one token")
		})
	}
}

func TestEstimate_Monotone(t *testing.T) {
	const upTo = 1 << 16 // every count of bytes up to here
	for kind := Kind(0); kind < Kind(len(names)); kind++ {
		var previous uint64
		for body := uint64(0); body <= upTo; body++ {
			tokens := Estimate(kind, body)
			assert.GreaterOrEqual(t, tokens, previous, "more bytes never carry fewer tokens: %d", body)
			previous = tokens
		}
	}
}

func TestEstimate_Density(t *testing.T) {
	const body = 1 << 20
	for dense, tight := range k10 {
		for loose, wide := range k10 {
			if tight > wide {
				assert.LessOrEqual(t, Estimate(Kind(dense), body), Estimate(Kind(loose), body),
					"the sort whose token takes more bytes carries fewer tokens: %s, %s", Kind(dense), Kind(loose))
			}
		}
	}
}

func TestEstimate_AllocatesNothing(t *testing.T) {
	kind, body := UsersJSON, uint64(1<<20)
	allocations := testing.AllocsPerRun(100, func() { counted = Estimate(kind, body) })
	assert.Zero(t, allocations)
}

func TestParse(t *testing.T) {
	for kind := range names {
		parsed, ok := Parse(Kind(kind).String())
		assert.True(t, ok, "%s is a sort of content", Kind(kind))
		assert.Equal(t, Kind(kind), parsed)
	}
	for _, name := range []string{"", "text/html", "users-json", "USER_JSON"} {
		_, ok := Parse(name)
		assert.False(t, ok, "%q is no sort of content", name)
	}
}
