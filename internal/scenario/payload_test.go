// SPDX-License-Identifier: MIT

package scenario

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

// guarded makes the guard of a when as a scenario states it, compiled.
func guarded(t *testing.T, when string) *Guard {
	t.Helper()
	g := &Guard{}
	require.NoError(t, yaml.Unmarshal([]byte(when), g))
	require.NoError(t, g.compile())
	return g
}

func TestPayload(t *testing.T) {
	for _, tc := range []struct {
		name    string
		when    string // as a scenario states it; empty when no rule matched
		query   string
		path    string
		payload string
	}{
		{
			name:    "the first parameter whose value the rule's regex matches, decoded",
			when:    `{query_regex: '(?i)union'}`,
			query:   "sort=id&filter=1%27%20UNION%20SELECT%20null--&page=2",
			payload: "1' UNION SELECT null--",
		},
		{
			name:    "a rule in its string form, over the whole surface",
			when:    `'(?i)sleep\('`,
			query:   "id=1&filter=SLEEP(5)--",
			payload: "SLEEP(5)--",
		},
		{
			name:    "a rule without a regex of the query falls to the first parameter",
			when:    `{path: /api/v1/users}`,
			query:   "q=%3Cscript%3E&other=x",
			payload: "<script>",
		},
		{
			name:    "a regex that matches nothing in the parameters falls to the first one",
			when:    `{query_regex: nothing}`,
			query:   "a=1",
			payload: "1",
		},
		{
			name:    "no rule matched: the first parameter",
			query:   "format=env&debug=1",
			payload: "env",
		},
		{
			name:    "a value that does not decode stands as it is",
			query:   "q=%zz&b=2",
			payload: "%zz",
		},
		{
			name:    "a parameter without a value is empty, and an empty pair is none",
			query:   "&debug&x=1",
			payload: "",
		},
		{
			name:    "no query: the last segment of the path",
			path:    "/api/v1/users/42",
			payload: "42",
		},
		{
			name:    "the path ends with a slash",
			path:    "/api/v1/users/",
			payload: "",
		},
		{
			name:    "a rule with a regex over a request with no query: the last segment",
			when:    `{query_regex: x}`,
			path:    "/objects/ab/cdef0123",
			payload: "cdef0123",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := tc.path
			if path == "" {
				path = "/api/v1/users"
			}
			var matched *Guard
			if tc.when != "" {
				matched = guarded(t, tc.when)
			}
			req := &Request{Method: http.MethodGet, Path: path, RawQuery: tc.query}
			assert.Equal(t, tc.payload, Payload(matched, req))
		})
	}
}
