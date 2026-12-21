// SPDX-License-Identifier: MIT

package main

import (
	"io"
	"text/tabwriter"
)

// newTable returns the tab writer as the documentation of text/tabwriter shows it, with a tab
// as the padding character: a terminal aligns the columns itself. A padding of one keeps a tab
// between a cell and the next column where the widest identifier of the table stands: without
// it the two columns print as one word.
func newTable(w io.Writer) *tabwriter.Writer {
	const columns, width, padding = 0, 8, 1
	return tabwriter.NewWriter(w, columns, width, padding, '\t', 0)
}
