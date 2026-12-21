// SPDX-License-Identifier: MIT

package main

import "github.com/spf13/cobra"

// The paths a command takes when the command line names none: the configuration and the
// scenarios of the working directory.
const (
	defaultConfig    = "config.yaml"
	defaultScenarios = "scenarios"
)

// newRootCommand builds the command tree; without a command, the root serves.
func newRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "succubus",
		Short: "A deterministic HTTP tarpit for autonomous LLM agents",
		Long: "Succubus is a deterministic HTTP tarpit: it answers every request by plain " +
			"computation, from a seed, with no neural network on the defender's side.",
		Args: cobra.NoArgs,
		RunE: runServe,
		// A failure is reported once, by the library's CheckErr in main, without the usage.
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newServeCommand(), newValidateCommand(), newVersionCommand())
	root.AddCommand(newNewCommand(), newPromptCommand(), newInstallCommand(), newChainCommand())
	root.AddCommand(newCVECommand(), newDoubleCommand())
	addServeFlags(root)
	return root
}
