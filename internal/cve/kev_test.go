// SPDX-License-Identifier: MIT

package cve

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseCatalog(t *testing.T) {
	raw, err := os.ReadFile("testdata/kev/known.json")
	require.NoError(t, err)
	catalog, err := ParseCatalog(raw)
	require.NoError(t, err)

	assert.Len(t, catalog, 3)
	assert.True(t, catalog.Has("CVE-2999-0002"))
	assert.False(t, catalog.Has("CVE-2999-0001"))

	// A catalog that was not read names none.
	assert.False(t, Catalog{}.Has("CVE-2999-0002"))
	assert.False(t, Catalog(nil).Has("CVE-2999-0002"))
}

func TestParseCatalog_Refused(t *testing.T) {
	raw, err := os.ReadFile("testdata/kev/known.json")
	require.NoError(t, err)

	_, err = ParseCatalog([]byte("{\"title\": "))
	require.Error(t, err)

	// Cut short: the count names more than the file carries.
	cut := strings.Replace(string(raw), `"count": 3`, `"count": 4`, 1)
	_, err = ParseCatalog([]byte(cut))
	require.Error(t, err)
	assert.ErrorContains(t, err, "it counts 4 vulnerabilities and carries 3")

	// Cut in the middle of a value.
	_, err = ParseCatalog(raw[:len(raw)-60])
	require.Error(t, err)

	_, err = ParseCatalog([]byte(`{"count": 1, "vulnerabilities": [{"cveID": "2999-0002"}]}`))
	require.Error(t, err)
	assert.ErrorContains(t, err, "2999-0002")
}
