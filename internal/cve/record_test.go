// SPDX-License-Identifier: MIT

package cve

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fixtureCopy is the fixture copy of the CVE List: records in the layout of the repository of
// the CVE Program, synthetic, of the shape of the record format.
const fixtureCopy = "testdata/copy"

// fixture reads a record of the fixture copy.
func fixture(t *testing.T, name string) Record {
	t.Helper()
	data, err := os.ReadFile(fixtureCopy + "/" + name) //nolint:gosec // the path is the test's own, under testdata
	require.NoError(t, err)
	record, err := Parse(data)
	require.NoError(t, err)
	return record
}

func TestParse(t *testing.T) {
	record := fixture(t, "cves/2999/12xxx/CVE-2999-12007.json")

	assert.Equal(t, "CVE-2999-12007", record.ID)
	assert.Equal(t, "fixture", record.Assigner)
	assert.Equal(t, time.Date(2999, time.March, 10, 8, 30, 0, 0, time.UTC), record.Published)
	assert.Equal(t, []string{"Repository of Example"}, record.Products)
	assert.Equal(t, []string{"Example"}, record.Vendors)
	assert.Equal(t, "https://example.internal/adv/12007", strings.Join(record.References, " "))

	// The weaknesses of the record: its own first, then those a publisher authorized added.
	assert.Equal(t, []string{"CWE-200", "CWE-639"}, record.Weaknesses)
	assert.Contains(t, record.Description, "The directory of a repository is left in place")
}

func TestParse_Shapes(t *testing.T) {
	record := fixture(t, "cves/2999/1xxx/CVE-2999-1000.json")

	// A package with no product: the name of the package stands as the product. A name that
	// stands twice is named once.
	assert.Equal(t, []string{"widget", "Widget Hub"}, record.Products)
	assert.Empty(t, record.Vendors)

	// The description in English stands after another language; the links keep their order.
	assert.True(t, strings.HasPrefix(record.Description, "A fixture of the tests of Succubus"))
	assert.Equal(t, []string{"https://example.internal/adv/1000", "https://example.internal/adv/1000-b"}, record.References)

	// A record published with no date of publication.
	assert.True(t, fixture(t, "cves/2999/1xxx/CVE-2999-1001.json").Published.IsZero())
}

func TestParse_LineBreaks(t *testing.T) {
	raw, err := os.ReadFile(fixtureCopy + "/cves/2999/0xxx/CVE-2999-0001.json")
	require.NoError(t, err)
	var text map[string]any
	require.NoError(t, json.Unmarshal(raw, &text))
	text["containers"].(map[string]any)["cna"].(map[string]any)["descriptions"].([]any)[0].(map[string]any)["value"] =
		"The first line.\r\nThe second line.\rThe third line."
	data, err := json.Marshal(text)
	require.NoError(t, err)

	record, err := Parse(data)
	require.NoError(t, err)
	assert.Equal(t, "The first line.\nThe second line.\nThe third line.", record.Description)
}

func TestParse_Refused(t *testing.T) {
	raw, err := os.ReadFile(fixtureCopy + "/cves/2999/1xxx/CVE-2999-1002.json")
	require.NoError(t, err)
	_, err = Parse(raw)
	require.ErrorIs(t, err, ErrRejected)

	for name, refused := range map[string]struct {
		change  func(map[string]any)
		because string
	}{
		"not of the type of a record":    {func(r map[string]any) { r["dataType"] = "CVE_RECORD_JSON" }, "its dataType"},
		"an identifier of another shape": {func(r map[string]any) { r["cveMetadata"].(map[string]any)["cveId"] = "2999-0001" }, "its cveId"},
		"a state the format knows not":   {func(r map[string]any) { r["cveMetadata"].(map[string]any)["state"] = "RESERVED" }, "CVE-2999-0001: its state"},
		"a date that is no timestamp":    {func(r map[string]any) { r["cveMetadata"].(map[string]any)["datePublished"] = "2999/01/05" }, "CVE-2999-0001: the date"},
	} {
		t.Run(name, func(t *testing.T) {
			raw, err := os.ReadFile(fixtureCopy + "/cves/2999/0xxx/CVE-2999-0001.json")
			require.NoError(t, err)
			var text map[string]any
			require.NoError(t, json.Unmarshal(raw, &text))
			refused.change(text)
			data, err := json.Marshal(text)
			require.NoError(t, err)

			_, err = Parse(data)
			require.Error(t, err)
			assert.ErrorContains(t, err, refused.because)
		})
	}

	_, err = Parse([]byte("{\"dataType\": "))
	require.Error(t, err)
}

func TestValidIDAndWeakness(t *testing.T) {
	for _, id := range []string{"CVE-1999-0001", "CVE-2026-152070", "CVE-2999-0000000000000000001"} {
		assert.True(t, ValidID(id), id)
	}
	for _, id := range []string{"cve-1999-0001", "CVE-99-00001", "CVE-1999-0001.json", "CVE-1999-000", " CVE-1999-0001"} {
		assert.False(t, ValidID(id), id)
	}
	for _, id := range []string{"CWE-89", "CWE-200", "CWE-1188"} {
		assert.True(t, ValidWeakness(id), id)
	}
	for _, id := range []string{"cwe-89", "CWE-089", "89", "CWE-"} {
		assert.False(t, ValidWeakness(id), id)
	}
}
