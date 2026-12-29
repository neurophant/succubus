// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/neurophant/succubus/internal/app"
)

func newValidateCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "validate",
		Short:   "Check the configuration and the scenarios",
		GroupID: groupCheck,
		Example: `# the set and the configuration of the working directory
succubus validate --scenarios scenarios --config config.yaml
# the samples of the binary
succubus validate --demo`,
		Args: cobra.NoArgs,
		RunE: runValidate,
	}
	cmd.Flags().String("config", defaultConfig, "path to the YAML configuration")
	cmd.Flags().String("scenarios", defaultScenarios, "directory with the scenario files")
	addDemoFlag(cmd)
	return cmd
}

// runValidate loads the configuration and the set of the command's paths — the scenarios under
// the limits of the configuration, or the samples embedded in the binary — and fails on any
// error of either.
func runValidate(cmd *cobra.Command, _ []string) error {
	opts := app.Options{Err: cmd.ErrOrStderr()}
	opts.ConfigPath, _ = cmd.Flags().GetString("config")
	opts.ScenariosDir, _ = cmd.Flags().GetString("scenarios")
	demo, err := demoOf(cmd)
	if err != nil {
		return err
	}
	opts.Demo = demo
	standing, err := app.Load(opts)
	if err != nil {
		return err
	}
	return writeValidation(cmd.OutOrStdout(), standing)
}

// writeValidation writes a line per scenario and the warnings of the set below them.
func writeValidation(w io.Writer, standing *app.Standing) error {
	table := newTable(w)
	if _, err := fmt.Fprintln(table, "ID\tSTATES\tROUTES\tMAX DEPTH\tWARNINGS"); err != nil {
		return err
	}
	for _, sc := range standing.Scenarios {
		var warnings []string
		for _, issue := range standing.Warnings {
			if strings.HasPrefix(issue.Message, sc.ID+": ") {
				warnings = append(warnings, issue.Rule)
			}
		}
		summary := "-"
		if len(warnings) > 0 {
			summary = strings.Join(warnings, ", ")
		}
		row := fmt.Sprintf("%s\t%d\t%d\t%d\t%s", sc.ID, len(sc.States), len(sc.Routes), sc.MaxDepth(), summary)
		if _, err := fmt.Fprintln(table, row); err != nil {
			return err
		}
	}
	if err := table.Flush(); err != nil {
		return err
	}
	for _, issue := range standing.Warnings {
		if _, err := fmt.Fprintln(w, issue); err != nil {
			return err
		}
	}
	return nil
}
