// SPDX-License-Identifier: MIT

package cve

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/neurophant/succubus/templates"
)

// selection holds the fixture copy, the fixture catalog and the table the binary carries.
func selection(t *testing.T) ([]Record, Catalog, Classes) {
	t.Helper()
	records, _, err := Load(os.DirFS(fixtureCopy))
	require.NoError(t, err)
	raw, err := os.ReadFile("testdata/kev/known.json")
	require.NoError(t, err)
	catalog, err := ParseCatalog(raw)
	require.NoError(t, err)
	classes, err := ParseClasses(templates.Classes())
	require.NoError(t, err)
	return records, catalog, classes
}

func ids(rows []Row) []string {
	out := make([]string, len(rows))
	for i, row := range rows {
		out[i] = row.ID
	}
	return out
}

func TestCVE_Select(t *testing.T) {
	records, catalog, classes := selection(t)
	since := func(day string) time.Time {
		at, err := time.ParseInLocation("2006-01-02", day, time.UTC)
		require.NoError(t, err)
		return at
	}

	t.Run("every record, the first published last", func(t *testing.T) {
		rows := Select(records, Filter{}, catalog, classes)
		// Of one moment, the greater identifier comes first; a record with no date stands last.
		assert.Equal(t, []string{"CVE-2999-1000", "CVE-2999-12007", "CVE-2999-0002", "CVE-2999-0003", "CVE-2999-0001", "CVE-2999-1001"}, ids(rows))
		// The skeletons of the weaknesses of each record, and whether the catalog names it.
		assert.Equal(t, []string{"-", "git-leak, env-leak, idor-api", "path-traversal", "xss-search", "rest-sqli, cms-sqli", "rest-sqli, cms-sqli"},
			[]string{join(rows[0].Skeletons), join(rows[1].Skeletons), join(rows[2].Skeletons), join(rows[3].Skeletons), join(rows[4].Skeletons), join(rows[5].Skeletons)})
		assert.Equal(t, []bool{false, false, true, true, false, false},
			[]bool{rows[0].KEV, rows[1].KEV, rows[2].KEV, rows[3].KEV, rows[4].KEV, rows[5].KEV})
	})

	t.Run("since a day", func(t *testing.T) {
		rows := Select(records, Filter{Since: since("2999-03-10")}, catalog, classes)
		assert.Equal(t, []string{"CVE-2999-1000", "CVE-2999-12007", "CVE-2999-0002"}, ids(rows))
		// The day after: the record without a date is not proven to be of the day.
		rows = Select(records, Filter{Since: since("2999-03-11")}, catalog, classes)
		assert.Equal(t, []string{"CVE-2999-1000"}, ids(rows))
	})

	t.Run("the catalog alone", func(t *testing.T) {
		rows := Select(records, Filter{KEVOnly: true}, catalog, classes)
		assert.Equal(t, []string{"CVE-2999-0002", "CVE-2999-0003"}, ids(rows))
		// Without a catalog read, nothing stands in it.
		assert.Empty(t, Select(records, Filter{KEVOnly: true}, nil, classes))
	})

	t.Run("a product or a vendor, without regard to case", func(t *testing.T) {
		rows := Select(records, Filter{Product: "EXAMPLE"}, catalog, classes)
		assert.Equal(t, []string{"CVE-2999-12007", "CVE-2999-0002", "CVE-2999-0001", "CVE-2999-1001"}, ids(rows))
		rows = Select(records, Filter{Product: "files"}, catalog, classes)
		assert.Equal(t, []string{"CVE-2999-0002"}, ids(rows))
		// The name of a package stands as the product.
		rows = Select(records, Filter{Product: "widget"}, catalog, classes)
		assert.Equal(t, []string{"CVE-2999-1000"}, ids(rows))
	})

	t.Run("a weakness", func(t *testing.T) {
		rows := Select(records, Filter{CWE: "CWE-89"}, catalog, classes)
		assert.Equal(t, []string{"CVE-2999-0001", "CVE-2999-1001"}, ids(rows))
		// The weakness a publisher authorized added.
		rows = Select(records, Filter{CWE: "CWE-639"}, catalog, classes)
		assert.Equal(t, []string{"CVE-2999-12007"}, ids(rows))
		assert.Empty(t, Select(records, Filter{CWE: "CWE-787"}, catalog, classes))
	})

	t.Run("a limit takes the first of the order", func(t *testing.T) {
		rows := Select(records, Filter{Limit: 2}, catalog, classes)
		assert.Equal(t, []string{"CVE-2999-1000", "CVE-2999-12007"}, ids(rows))
		assert.Len(t, Select(records, Filter{Limit: 100}, catalog, classes), 6)
	})

	t.Run("the flags together", func(t *testing.T) {
		rows := Select(records, Filter{Since: since("2999-01-01"), Product: "example", Limit: 2}, catalog, classes)
		assert.Equal(t, []string{"CVE-2999-12007", "CVE-2999-0002"}, ids(rows))
	})
}

// join writes a list of names as the table prints it.
func join(names []string) string {
	if len(names) == 0 {
		return "-"
	}
	out := names[0]
	for _, name := range names[1:] {
		out += ", " + name
	}
	return out
}
