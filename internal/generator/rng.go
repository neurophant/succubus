// SPDX-License-Identifier: MIT

// Package generator draws what a response is made of: the fake values and the rendered
// templates, every one a function of the response seed.
package generator

import (
	"math/rand/v2"

	"github.com/jaswdr/faker/v2"
)

// goldenWord is the golden ratio's fractional part as a 64-bit word, the floor of
// 2^64·(√5−1)/2: the fixed increment by which the splitmix64 generator of Sebastiano
// Vigna spaces its states. It turns one seed into a second key that is not the seed.
const goldenWord = 0x9E3779B97F4A7C15

// NewRNG returns the generator of one response: a PCG stream keyed by the response seed
// and by that seed changed with the golden ratio's word, so that both keys come from one
// number without being the same. It is made per response and shares nothing between
// goroutines.
func NewRNG(seed uint64) *rand.Rand {
	return rand.New(rand.NewPCG(seed, seed^goldenWord))
}

// NewFaker returns the library of fake values on a PCG stream keyed twice by the response
// seed. It is made per response too, so the fake values of a response are a function of
// its seed alone.
func NewFaker(seed uint64) faker.Faker {
	return faker.NewWithSeed(rand.NewPCG(seed, seed))
}
