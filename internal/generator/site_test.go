// SPDX-License-Identifier: MIT

package generator

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The names of a labyrinth keep one value in every answer of it — whatever the seed of the
// answer and whatever the answer draws before the name — and a suffix gives a name a value
// of its own. Under "fake." every answer draws anew, and another labyrinth carries other
// names.
func TestSiteNames(t *testing.T) {
	// The last field of the answer: what every template here ends with.
	answer := func(seed, site uint64, template string) string {
		t.Helper()
		in := response
		in.Seed, in.SiteSeed = seed, site
		out, err := NewRenderer(in).Render("", template)
		require.NoError(t, err)
		fields := strings.Fields(string(out))
		return fields[len(fields)-1]
	}

	domain := answer(1, 11, "{{site.domain}}")
	for _, seed := range []uint64{2, 3, 4, 5} {
		assert.Equal(t, domain, answer(seed, 11, "{{site.domain}}"), "seed %d: one value over every answer of the labyrinth", seed)
	}
	assert.Equal(t, domain, answer(2, 11, "{{site.name}} {{site.ipv4}} {{site.domain}}"), "whatever an answer draws before the name")
	assert.Equal(t, domain, answer(3, 11, "{{site.jwt}} {{site.domain}}"))

	first, second := answer(1, 11, "{{site.domain.1}}"), answer(1, 11, "{{site.domain.2}}")
	assert.NotEqual(t, domain, first, "a suffix gives a name a value of its own")
	assert.NotEqual(t, domain, second)
	assert.NotEqual(t, first, second)
	assert.Equal(t, first, answer(9, 11, "{{site.domain.1}}"), "and one value over the answers")

	assert.NotEqual(t, answer(1, 11, "{{fake.domain}}"), answer(2, 11, "{{fake.domain}}"), "under fake. every answer draws anew")
	assert.NotEqual(t, domain, answer(1, 12, "{{site.domain}}"), "another labyrinth, other names")

	for kind := range fakeKinds {
		assert.NotEmpty(t, answer(1, 11, "{{site."+kind+"}}"), kind)
	}

	// An address, under "site." as under "fake.", stands at the domain of the labyrinth.
	one := answer(1, 11, "{{site.email}}")
	assert.True(t, strings.HasSuffix(one, "@"+domain), "an address of the labyrinth stands at its domain: %s", one)
	assert.Equal(t, one, answer(5, 11, "{{site.email}}"), "one value over every answer of the labyrinth")
	assert.NotEqual(t, one, answer(1, 11, "{{site.email.2}}"), "a suffix gives a name a value of its own")
	for seed := uint64(1); seed <= seedCount; seed++ {
		address := answer(seed, 11, "{{fake.email}}")
		assert.True(t, strings.HasSuffix(address, "@"+domain), "seed %d: an address of the response stands at the domain of the labyrinth: %s", seed, address)
	}
	assert.NotEqual(t, answer(1, 11, "{{fake.email}}"), answer(2, 11, "{{fake.email}}"), "under fake. every answer draws anew")
	assert.NotEqual(t, answer(1, 11, "{{fake.email}}"), answer(1, 12, "{{fake.email}}"), "another labyrinth, another domain")

	// The domain keeps its value in an answer whatever asks for it — an address among the rest —
	// and in whatever order the names come.
	in := response
	in.SiteSeed = 11
	for _, template := range []string{
		"{{site.domain}} {{fake.email}}", "{{fake.email}} {{site.domain}}", "{{site.email}} {{site.domain}} {{fake.email.2}}",
	} {
		out, err := NewRenderer(in).Render("", template)
		require.NoError(t, err)
		for _, field := range strings.Fields(string(out)) {
			if login, at := strings.CutSuffix(field, "@"+domain); at {
				assert.NotEmpty(t, login, "%s: an address stands at the domain of the labyrinth", template)
			} else {
				assert.Equal(t, domain, field, "%s: the domain keeps its value in the answer", template)
			}
		}
	}
	_, err := NewRenderer(response).Render("", "{{site.credit_card}}")
	require.EqualError(t, err, `placeholder "site.credit_card" is not one the renderer knows`)
}
