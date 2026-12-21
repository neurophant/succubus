// SPDX-License-Identifier: MIT

// Package dashboard draws the statistics of a run on the terminal of the operator: the
// time the tarpit held its clients and the tokens it delivered to them, by scenario and
// by session. Every number is a count, or an estimate marked as one; none is a monetary
// value.
package dashboard

import (
	"context"
	"io"
	"time"

	"github.com/neurophant/succubus/internal/metrics"
)

// View is what one frame shows: the statistics of the run, and the places among the
// streams taken at the moment.
type View struct {
	Report        metrics.Report
	StreamsActive int64
}

// Dashboard draws frames of the statistics on a writer: one at once, and another at every
// interval.
type Dashboard struct {
	out      io.Writer
	version  string
	interval time.Duration
}

// New returns the dashboard of a build of the tarpit, drawing on the writer.
func New(out io.Writer, version string, interval time.Duration) *Dashboard {
	return &Dashboard{out: out, version: version, interval: interval}
}

// Run draws a frame at once and another at every interval until the context ends; it
// returns then, and the last frame stays on the terminal.
func (d *Dashboard) Run(ctx context.Context, view func() View) {
	d.draw(view())
	ticker := time.NewTicker(d.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			d.draw(view())
		}
	}
}

// draw clears the terminal and writes one frame, whole and at once.
func (d *Dashboard) draw(view View) {
	_, _ = io.WriteString(d.out, clearScreen+Frame(view, d.version))
}
