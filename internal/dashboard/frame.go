// SPDX-License-Identifier: MIT

package dashboard

import (
	"cmp"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
	"unicode/utf8"

	"github.com/neurophant/succubus/internal/metrics"
)

// clearScreen sends the cursor home and clears the terminal, as the escape sequences of a
// VT100 do.
const clearScreen = "\033[2J\033[H"

// The shape of a frame: the owner's design decisions, as the frame of the plan shows it.
const (
	topSessions = 10    // how many sessions a frame names, those delivered the most
	agentWidth  = 20    // how many characters of a user agent a frame shows
	columnGap   = 3     // the spaces between the columns of a table, and before the first
	thousands   = 10000 // the count from which its digits stand in groups of three
	significant = 3     // how many digits of a size a frame states
)

// The divisions of the hour and of the minute, and the step from one unit of bytes to the
// next — the binary units of IEC 80000-13.
const (
	secondsPerMinute = 60
	secondsPerHour   = 60 * secondsPerMinute
	byteStep         = 1024
)

// byteUnits names the units of bytes, each a step after the one before it.
var byteUnits = [...]string{"B", "KiB", "MiB", "GiB", "TiB"}

// Frame is one frame of the statistics: the build and the totals of the run, the scenarios
// by the tokens delivered to their clients, and the sessions delivered the most.
func Frame(view View, version string) string {
	report := view.Report

	var part strings.Builder
	table(&part, "SUCCUBUS "+release(version)+
		"\tup "+clock(time.Duration(report.UptimeSeconds)*time.Second)+
		"\tsessions "+count(report.Totals.Sessions)+
		"\tstreams "+strconv.FormatInt(view.StreamsActive, 10)+
		"\tseed "+report.Seed)
	build := part.String()

	part.Reset()
	table(&part, "TIME HELD\t"+clock(seconds(report.Totals.HoldSeconds))+
		"\t≈ TOKENS DELIVERED\t"+count(report.Totals.TokensEstimated)+
		"\tBYTES SENT\t"+size(report.Totals.BytesSent))
	totals := part.String()

	part.Reset()
	rows := []string{"SCENARIO\tSTATE\tREQ\t≈ TOKENS\tHELD\tDEPTH"}
	for _, s := range byTokens(report.Scenarios) {
		rows = append(rows, s.ID+
			"\t"+busiest(s.States)+
			"\t"+count(s.Requests)+
			"\t"+count(s.TokensEstimated)+
			"\t"+clock(seconds(s.HoldSeconds))+
			"\t"+strconv.Itoa(s.MaxDepthReached)+"/"+strconv.Itoa(s.MaxDepth))
	}
	table(&part, rows...)
	scenarios := part.String()

	part.Reset()
	rows = []string{"SESSION\tUSER AGENT\tREQ\t≈ TOKENS\tHELD\tENGAGED"}
	for _, s := range report.Sessions[:min(len(report.Sessions), topSessions)] {
		rows = append(rows, s.IP+
			"\t"+agent(s.UserAgent)+
			"\t"+count(s.Requests)+
			"\t"+count(s.TokensEstimated)+
			"\t"+clock(seconds(s.HoldSeconds))+
			"\t"+clock(s.LastSeen.Sub(s.FirstSeen)))
	}
	table(&part, rows...)
	sessions := part.String()

	rule := " " + strings.Repeat("─", widest(build, totals, scenarios, sessions)-1)
	return build + rule + "\n" + totals + rule + "\n" + scenarios + rule + "\n" + sessions
}

// table writes rows of cells set apart by tabs as a table whose columns line up.
func table(out io.Writer, rows ...string) {
	w := tabwriter.NewWriter(out, 0, 0, columnGap, ' ', 0)
	for _, row := range rows {
		// The empty cell before each row keeps the table in from the edge of the terminal.
		_, _ = fmt.Fprintf(w, "\t%s\n", row)
	}
	_ = w.Flush()
}

// byTokens returns the scenarios by the tokens delivered to their clients, the most first;
// of two delivered as much, the one whose identifier comes first.
func byTokens(scenarios []metrics.ScenarioStats) []metrics.ScenarioStats {
	return slices.SortedFunc(slices.Values(scenarios), func(a, b metrics.ScenarioStats) int {
		return cmp.Or(
			cmp.Compare(b.TokensEstimated, a.TokensEstimated),
			strings.Compare(a.ID, b.ID),
		)
	})
}

// busiest returns the state of a scenario that answered the most; of two that answered as
// much, the one whose identifier comes first.
func busiest(states map[string]uint64) string {
	var name string
	for state, answered := range states {
		if name == "" || answered > states[name] || answered == states[name] && state < name {
			name = state
		}
	}
	return name
}

// widest is the most characters a line of the parts has.
func widest(parts ...string) int {
	var width int
	for _, part := range parts {
		for line := range strings.Lines(part) {
			width = max(width, utf8.RuneCountInString(strings.TrimSuffix(line, "\n")))
		}
	}
	return width
}

// release names the build: a release version with the letter v before it, and a
// development build as it names itself.
func release(version string) string {
	if version == "dev" {
		return version
	}
	return "v" + version
}

// agent states a user agent as a frame shows it: its first characters, whole ones.
func agent(agent string) string {
	characters := []rune(agent)
	return string(characters[:min(len(characters), agentWidth)])
}

// seconds is a count of seconds as a span of time, rounded to the nearest one.
func seconds(seconds float64) time.Duration {
	return time.Duration(math.Round(seconds * float64(time.Second)))
}

// clock states a span of time in hours, minutes and seconds, the last two with two digits.
func clock(d time.Duration) string {
	whole := max(d, 0) / time.Second
	return fmt.Sprintf("%02d:%02d:%02d", whole/secondsPerHour, whole%secondsPerHour/secondsPerMinute, whole%secondsPerMinute)
}

// count states a count as a frame writes it: in digits, which from ten thousand on stand
// in groups of three set apart by a space.
func count(n uint64) string {
	digits := strconv.FormatUint(n, 10)
	if n < thousands {
		return digits
	}
	var groups []string
	for end := len(digits); end > 0; end -= 3 {
		groups = append(groups, digits[max(end-3, 0):end])
	}
	slices.Reverse(groups)
	return strings.Join(groups, " ")
}

// size states a count of bytes in the unit that keeps it under a step of the unit, with
// its significant digits.
func size(bytes uint64) string {
	value := float64(bytes)
	unit := 0
	for value >= byteStep && unit < len(byteUnits)-1 {
		value /= byteStep
		unit++
	}
	if unit == 0 {
		return strconv.FormatUint(bytes, 10) + " " + byteUnits[0]
	}
	// A value that rounds up to the whole step of its unit is stated in the unit after it.
	if value >= byteStep-0.5 && unit < len(byteUnits)-1 {
		value /= byteStep
		unit++
	}
	digits := max(significant-1-int(math.Log10(value)), 0)
	return strconv.FormatFloat(value, 'f', digits, 64) + " " + byteUnits[unit]
}
