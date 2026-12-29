// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/neurophant/succubus/internal/tokens"
)

// inline names the size of a body a scenario states itself: the scenario states it, not
// the command line.
const inline = "inline"

// report states what was counted at every place and whether the criterion holds there,
// then the coefficient each sort of content would take from the count. It is an error when
// the criterion fails somewhere, or a sort of content was read at no place: the tables are
// written all the same.
func report(out io.Writer, groups []group, sorts []tokens.Kind) error {
	var failed []string
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	row(table, "KIND\tENCODING\tSIZE\tBODIES\tBYTES/TOKEN\tEST/REAL MEDIAN\tP10\tP90\tHOLDS")
	for _, g := range groups {
		slices.Sort(g.ratios)
		slices.Sort(g.density)
		median := quantile(g.ratios, 0.5)
		tenth, ninetieth := quantile(g.ratios, 0.1), quantile(g.ratios, 0.9)
		holds := median >= medianLeast && median <= medianMost && tenth >= tenthLeast && ninetieth <= tenthMost
		if !holds {
			failed = append(failed, fmt.Sprintf("%s at %s by %s", g.kind, sizeName(g.kilobytes), g.encoding))
		}
		row(table, "%s\t%s\t%s\t%d\t%.2f\t%.2f\t%.2f\t%.2f\t%v",
			g.kind, g.encoding, sizeName(g.kilobytes), len(g.ratios), quantile(g.density, 0.5), median, tenth, ninetieth, holds)
	}
	_, _ = fmt.Fprintln(table)

	// The coefficient of a sort of content follows everything read of it, sizes and
	// tokenizers alike.
	row(table, "KIND\tK10\tBYTES/TOKEN\tBODIES")
	for _, kind := range sorts {
		var density []float64
		for _, g := range groups {
			if g.kind == kind {
				density = append(density, g.density...)
			}
		}
		if len(density) == 0 {
			failed = append(failed, fmt.Sprintf("%s: no body of it was read", kind))
			row(table, "%s\t-\tnot read\t0", kind)
			continue
		}
		slices.Sort(density)
		perToken := quantile(density, 0.5)
		row(table, "%s\t%d\t%.2f\t%d", kind, int(math.Round(10*perToken)), perToken, len(density))
	}
	if err := table.Flush(); err != nil {
		return err
	}

	if len(failed) > 0 {
		return fmt.Errorf("the criterion does not hold: %s", strings.Join(failed, "; "))
	}
	_, err := fmt.Fprintln(out, "\nThe criterion holds at every place, for every sort of content.")
	return err
}

// row writes a line of a table; what goes wrong with it the table reports when flushed.
func row(table *tabwriter.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(table, format+"\n", args...)
}

// sizeName is how the report names the size of a body.
func sizeName(kilobytes int) string {
	if kilobytes == 0 {
		return inline
	}
	return fmt.Sprintf("%d KB", kilobytes)
}

// quantile is the nearest-rank quantile of sorted samples: the least sample below which
// the share of them falls.
func quantile(sorted []float64, share float64) float64 {
	return sorted[max(int(math.Ceil(share*float64(len(sorted)))), 1)-1]
}
