// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/neurophant/succubus/internal/cve"
	"github.com/neurophant/succubus/internal/prompt"
	"github.com/neurophant/succubus/internal/skeleton"
	"github.com/neurophant/succubus/prompts"
	"github.com/neurophant/succubus/templates"
)

func newPromptCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "prompt <instruction> (--template <id> | --cve <CVE> --data <dir>)",
		Short: "Print an instruction for a neural network of the user",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runPrompt,
	}
	cmd.Flags().String("template", "", "the skeleton the instruction carries, by its identifier")
	cmd.Flags().String("cve", "", "the record of the CVE List the instruction stands on, by its identifier")
	cmd.Flags().String("data", "", "the directory of a local copy of the CVE List")
	return cmd
}

// runPrompt prints an instruction of the binary with what the command line fills into it. The
// instruction new-labyrinth carries a skeleton, with its slots unfilled; the instruction cve
// carries a record of a local copy of the CVE List and the skeleton of its class, when the
// binary carries one — else it stands without a skeleton. The network of the user writes the
// labyrinth. The command opens no connection and writes nothing.
func runPrompt(cmd *cobra.Command, args []string) error {
	out := cmd.OutOrStdout()
	names, err := prompt.Names(prompts.FS())
	if err != nil {
		return err
	}
	name := ""
	if len(args) == 1 {
		name = args[0]
	} else if cmd.Flags().Changed("template") {
		name = "new-labyrinth"
	} else if cmd.Flags().Changed("cve") {
		name = "cve"
	}
	if !slices.Contains(names, name) {
		return fmt.Errorf("name an instruction of the binary: %s — new-labyrinth carries a skeleton and takes --template; cve stands on a record and takes --cve; double stands on a capture, and the command double writes it", strings.Join(names, ", "))
	}

	skeletons, err := skeleton.Load(templates.FS())
	if err != nil {
		return err
	}
	named, _ := cmd.Flags().GetString("template")
	parts := map[string]string{}
	switch name {
	case "new-labyrinth":
		template := skeleton.Find(skeletons, named)
		if template == nil {
			return fmt.Errorf("the instruction new-labyrinth carries a skeleton: name one with --template; the skeletons are %s", namedOf(skeletons))
		}
		parts["skeleton"] = template.Text()
	case "cve":
		id, _ := cmd.Flags().GetString("cve")
		data, _ := cmd.Flags().GetString("data")
		if data == "" {
			return errors.New("the instruction cve stands on a record of a local copy of the CVE List: name its directory with --data")
		}
		tree, err := localCopy(data)
		if err != nil {
			return err
		}
		record, err := cve.Find(tree, id)
		if err != nil {
			return err
		}
		classes, err := cve.ParseClasses(templates.Classes())
		if err != nil {
			return err
		}
		if parts, err = ofRecord(record, classes, skeletons, named); err != nil {
			return err
		}
	case "double":
		return errors.New("the instruction double stands on a capture, and the command double writes it beside the draft")
	}
	text, err := prompt.Instruction(prompts.FS(), name, parts)
	if err != nil {
		return err
	}
	_, err = fmt.Fprint(out, text)
	return err
}
