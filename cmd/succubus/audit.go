// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/neurophant/succubus/internal/double"
)

func newAuditCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "audit --from <capture.har> <labyrinth.yaml>...",
		Short:   "Name the values of a capture that stand in a labyrinth",
		GroupID: groupCheck,
		Example: `# the double against the capture it was made from
succubus audit --from capture.har scenarios/shop-double.yaml`,
		Long: "audit names the values of a capture that stand in a labyrinth: what a network that filled " +
			"the draft of a double may have carried over from the capture, from a log or from the sources " +
			"of the service. A value is looked for in what the labyrinth answers a client with — the " +
			"bodies, the baits, the headers of the answers, the bodies of the messages of a stream — and " +
			"is a finding where it stands and stands not in the draft the double makes of the same " +
			"capture, where the surface alone stands.\n" +
			"The limit of the method: a word of letters alone, an integer of three digits or fewer and a " +
			"number with a fraction are not looked for — they are common to any text, and would be named " +
			"in every labyrinth. A text of the protocol itself — a line of robots.txt, a directive of a " +
			"cache — is named where the capture holds it: read such a finding and decide.\n" +
			"The exit code is 0 when nothing stands, 1 when a value does and 2 on a misuse.",
		RunE: runAudit,
	}
	// A misuse ends the binary with 2: an argument the command takes not, a flag it knows not.
	cmd.Args = func(_ *cobra.Command, args []string) error {
		if len(args) == 0 {
			return misused(errors.New("name the labyrinths to audit: one file or more"))
		}
		return nil
	}
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return misused(err) })
	cmd.Flags().String("from", "", "the file of the capture the double was made from, in the format HTTP Archive")
	return cmd
}

// runAudit reads the capture the command line names and audits every labyrinth named against
// it: a line for a labyrinth that carries none of its values, a line for every value one
// carries — the file and the lines, the value, and the place the capture holds it in. The
// command ends with 1 when a value stands in a labyrinth.
func runAudit(cmd *cobra.Command, args []string) error {
	out := cmd.OutOrStdout()
	captureFile, _ := cmd.Flags().GetString("from")
	if captureFile == "" {
		return misused(errors.New("name the capture with --from: a file in the format HTTP Archive the double was made from"))
	}
	data, err := os.ReadFile(captureFile) //nolint:gosec // the path is the operator's own
	if err != nil {
		return misused(err)
	}
	// A capture that reads not is said as the capture's, before any labyrinth is read.
	if _, err := double.Read(data); err != nil {
		return misused(err)
	}
	stood := false
	for _, file := range args {
		labyrinth, err := os.ReadFile(file) //nolint:gosec // the path is the operator's own
		if err != nil {
			return misused(err)
		}
		findings, err := double.Audit(labyrinth, data)
		if err != nil {
			return misused(fmt.Errorf("%s: %w", file, err))
		}
		if len(findings) == 0 {
			if _, err := fmt.Fprintf(out, "AUDIT | clean | %s\n", file); err != nil {
				return err
			}
			continue
		}
		stood = true
		for _, f := range findings {
			// A line of the output is a line: a value that holds a break says it as a space.
			value := strings.ReplaceAll(strings.ReplaceAll(f.Value, "\r\n", " "), "\n", " ")
			if _, err := fmt.Fprintf(out, "AUDIT | finding | %s, %s: the value %q, held by the capture at %s\n",
				file, strings.Join(f.Where, "; "), value, f.Place); err != nil {
				return err
			}
		}
	}
	if stood {
		return found()
	}
	return nil
}
