// SPDX-License-Identifier: MIT

package main

import (
	"errors"

	"github.com/spf13/cobra"
)

// addDemoFlag states the switch of the samples: the ones embedded in the binary stand in place
// of a directory — for a demo and for tests alone.
func addDemoFlag(cmd *cobra.Command) {
	cmd.Flags().Bool("demo", false, "answer from the samples embedded in the binary — for a demo and for tests alone, never for the field; refused together with --scenarios")
}

// demoOf says whether the command line takes the samples embedded in the binary in place of a
// directory of scenarios; the two ways to a set are named one at a time.
func demoOf(cmd *cobra.Command) (bool, error) {
	demo, _ := cmd.Flags().GetBool("demo")
	if demo && cmd.Flags().Changed("scenarios") {
		return false, errors.New("--demo takes the samples embedded in the binary alone: --scenarios is stated too")
	}
	return demo, nil
}
