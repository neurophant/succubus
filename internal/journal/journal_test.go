// SPDX-License-Identifier: MIT

package journal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiscard(t *testing.T) {
	// A run that keeps no journal: the entry goes nowhere, and nothing fails.
	var none Journal = Discard{}
	assert.NotPanics(t, func() { none.Record(Entry{}) })
	assert.NotPanics(t, func() { none.Record(Entry{Method: "GET", Path: "/", Outcome: Answer}) })
}
