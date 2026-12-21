// SPDX-License-Identifier: MIT

package cve

import (
	"slices"
	"strings"
	"time"
)

// Filter is what an operator asks of the records. What is left empty, false or zero asks
// every record; no number of records is a default.
type Filter struct {
	Since   time.Time // the moment of publication at the least
	KEVOnly bool      // the records of the catalog of known exploited vulnerabilities alone
	Product string    // held by the product or the vendor of the record, without regard to case
	CWE     string    // one weakness of the record, as the dictionary names it
	Limit   int       // how many records at the most, the first of the order; zero: no limit
}

// Row is a record of a selection with what stands beside it in the table.
type Row struct {
	Record
	KEV       bool     // the catalog of known exploited vulnerabilities names the record
	Skeletons []string // distinct, in the order of the weaknesses of the record
}

// Select keeps the records that pass the filter, the first published last — of one moment,
// the greater identifier first — and names for each the skeletons of its weaknesses and
// whether the catalog knows it. A record without a moment of publication stands last of all.
func Select(records []Record, filter Filter, catalog Catalog, classes Classes) []Row {
	needle := strings.ToLower(filter.Product)
	var rows []Row
	for _, record := range records {
		if !filter.Since.IsZero() && (record.Published.IsZero() || record.Published.Before(filter.Since)) {
			continue
		}
		if filter.KEVOnly && !catalog.Has(record.ID) {
			continue
		}
		if needle != "" && !names(record, needle) {
			continue
		}
		if filter.CWE != "" && !slices.Contains(record.Weaknesses, filter.CWE) {
			continue
		}
		rows = append(rows, Row{Record: record, KEV: catalog.Has(record.ID), Skeletons: classes.OfEach(record.Weaknesses)})
	}
	slices.SortFunc(rows, func(a, b Row) int {
		if order := b.Published.Compare(a.Published); order != 0 {
			return order
		}
		return strings.Compare(b.ID, a.ID)
	})
	if filter.Limit > 0 && len(rows) > filter.Limit {
		rows = rows[:filter.Limit]
	}
	return rows
}

// names reports whether a product or a vendor of the record holds the text, both in the
// lower case.
func names(record Record, needle string) bool {
	for _, list := range [][]string{record.Products, record.Vendors} {
		for _, name := range list {
			if strings.Contains(strings.ToLower(name), needle) {
				return true
			}
		}
	}
	return false
}
