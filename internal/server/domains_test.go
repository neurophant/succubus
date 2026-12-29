// SPDX-License-Identifier: MIT

package server

import (
	"net/http"
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDomains is the domains the operator sets standing under every invented host the
// server writes — in the body of a state and in a generated document. The file of
// environment of the release names ten hosts through its placeholders: with a domain set,
// each of the ten stands under it and none under a zone that is not delegated; none set,
// each stands under one of the two zones.
func TestDomains(t *testing.T) {
	const given = "corp.example.com"
	// A host under a zone ends with the zone: the character after it is no label and no dot,
	// or a label of the domain set that carries the same name would be taken for the zone.
	underGiven := regexp.MustCompile(`(?:[a-z0-9-]+\.)+` + regexp.QuoteMeta(given) + `(?:[^a-z0-9-.]|$)`)
	underZones := regexp.MustCompile(`(?:[a-z0-9-]+\.)+(?:internal|corp)(?:[^a-z0-9-.]|$)`)

	answers := func(t *testing.T, domains []string) (env, log string) {
		t.Helper()
		cfg := testConfig()
		cfg.Domains = domains
		h, _ := newHandler(t, cfg, release)
		envFile := serve(t, h, http.MethodGet, "/.env")
		require.Equal(t, http.StatusOK, envFile.Code)
		logs := serve(t, h, http.MethodGet, "/api/v1/debug/logs")
		require.Equal(t, http.StatusOK, logs.Code)
		return envFile.Body.String(), logs.Body.String()
	}

	env, log := answers(t, []string{given})
	assert.Len(t, underGiven.FindAllString(env, -1), 10, "every host of the file stands under the domain set")
	assert.Empty(t, underZones.FindAllString(env, -1), "none stands under a zone that is not delegated")
	assert.NotEmpty(t, underGiven.FindAllString(log, -1), "the hosts of the generated document stand under the domain set")
	assert.Empty(t, underZones.FindAllString(log, -1))

	env, log = answers(t, nil)
	assert.Len(t, underZones.FindAllString(env, -1), 10, "no domain set: every host of the file stands under a zone that is not delegated")
	assert.Empty(t, underGiven.FindAllString(env, -1))
	assert.NotEmpty(t, underZones.FindAllString(log, -1), "no domain set: the hosts of the generated document stand under a zone that is not delegated")
	assert.Empty(t, underGiven.FindAllString(log, -1))
}
