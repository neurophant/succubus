// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/neurophant/succubus/internal/double"
	"github.com/neurophant/succubus/internal/prompt"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/prompts"
)

func newDoubleCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "double --from <capture.har> --id <id> --out <file> --prompt <file> [--host <name>]",
		Short:   "Write the draft of a double of a service from a capture, and the instruction that has a network fill it",
		GroupID: groupAuthor,
		Example: `# the draft of a double and the instruction that has a network fill it
succubus double --from capture.har --id shop-double --out shop-double.yaml --prompt instruction.md`,
		Args: cobra.NoArgs,
		RunE: runDouble,
	}
	flags := cmd.Flags()
	flags.String("from", "", "the file of the capture, in the format HTTP Archive")
	flags.String("id", "", "the identifier of the scenario")
	flags.String("out", "", "the file the draft is written to")
	flags.String("prompt", "", "the file the instruction is written to, for a network of the user")
	flags.String("host", "", "the service to double, by its host; by default the host the capture asks the most")
	return cmd
}

// runDouble reads the capture the command line names, takes the surface of one service out of
// it — the host named, else the host the capture asks the most — and writes two files the
// operator names: the draft of the double, a scenario with the flag of a tripwire, every
// value of the capture taken out and a slot in its place, and the instruction that has a
// network of the user fill the slots and add the weakness the double advertises. The host is
// named to the operator alone: neither file carries it. A file that stands is never written
// over, and neither file is written when one of them stands.
func runDouble(cmd *cobra.Command, _ []string) error {
	out := cmd.OutOrStdout()
	flags := cmd.Flags()
	captureFile, _ := flags.GetString("from")
	id, _ := flags.GetString("id")
	draftFile, _ := flags.GetString("out")
	promptFile, _ := flags.GetString("prompt")
	host, _ := flags.GetString("host")
	if captureFile == "" {
		return errors.New("name the capture with --from: a file in the format HTTP Archive")
	}
	if !scenario.ValidID(id) {
		return fmt.Errorf("name the identifier of the scenario with --id: %q is none", id)
	}
	if draftFile == "" || promptFile == "" {
		return errors.New("name the files to write with --out, the draft, and --prompt, the instruction")
	}
	for _, path := range []string{draftFile, promptFile} {
		if err := ensureAbsent(path); err != nil {
			return err
		}
	}
	data, err := os.ReadFile(captureFile) //nolint:gosec // the path is the operator's own
	if err != nil {
		return err
	}
	capture, err := double.Read(data)
	if err != nil {
		return err
	}
	surface, err := double.Of(capture, host)
	if err != nil {
		return err
	}
	text, err := surface.Scenario(id)
	if err != nil {
		return err
	}
	instruction, err := prompt.Instruction(prompts.FS(), "double",
		map[string]string{"draft": draftFile, "surface": surface.Describe()})
	if err != nil {
		return err
	}
	if err := writeNew(draftFile, text); err != nil {
		return err
	}
	if err := writeNew(promptFile, []byte(instruction)); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "the service doubled is the host %s\n", surface.Host); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "wrote %s (%s, %s)\n", draftFile,
		counted(len(surface.Routes), "route", "routes"), counted(len(scenario.UnfilledSlots(string(text))), "slot", "slots")); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "wrote %s\n", promptFile); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "next: give the instruction and the draft to a model of yours, and it fills the slots; then: succubus install %s --scenarios <dir>\n", draftFile)
	return err
}
