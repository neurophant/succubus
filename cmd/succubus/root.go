// SPDX-License-Identifier: MIT

package main

import "github.com/spf13/cobra"

// The paths a command takes when the command line names none: the configuration and the
// scenarios of the working directory.
const (
	defaultConfig    = "config.yaml"
	defaultScenarios = "scenarios"
)

// The groups the help lists the commands by: the run and what sets it up, the checks of the
// protection, and the commands of an author of labyrinths. A command outside them — version,
// completion, help — stands under the commands additional.
const (
	groupRun    = "run"
	groupCheck  = "check"
	groupAuthor = "author"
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
	root.AddGroup(
		&cobra.Group{ID: groupRun, Title: "The run and its setup:"},
		&cobra.Group{ID: groupCheck, Title: "The checks:"},
		&cobra.Group{ID: groupAuthor, Title: "The labyrinths of an author:"},
	)
	root.AddCommand(newServeCommand(), newValidateCommand(), newVersionCommand(), newReloadCommand())
	root.AddCommand(newNewCommand(), newPromptCommand(), newInstallCommand(), newChainCommand())
	root.AddCommand(newCVECommand(), newDoubleCommand(), newLanguageCommand(), newRoutesCommand())
	root.AddCommand(newAuditCommand(), newCheckCommand())
	addServeFlags(root)
	// The help cobra writes for bash and for zsh names macOS in its way of every session; the
	// release is for Linux alone, and the way of every session is the one of Linux. The command
	// of completion is built by cobra at the execution, so its texts are corrected as the help
	// is asked.
	help := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		if parent := cmd.Parent(); parent != nil && parent.Name() == "completion" {
			if long, ok := completionLong[cmd.Name()]; ok {
				cmd.Long = long
			}
		}
		help(cmd, args)
	})
	return root
}

// completionLong is the help of the commands of completion whose text of cobra speaks of a
// system outside the release.
var completionLong = map[string]string{
	"bash": `Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(succubus completion bash)

To load completions for every new session, execute once:

	succubus completion bash > /etc/bash_completion.d/succubus

You will need to start a new shell for this setup to take effect.`,
	"zsh": `Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(succubus completion zsh)

To load completions for every new session, execute once:

	succubus completion zsh > "${fpath[1]}/_succubus"

You will need to start a new shell for this setup to take effect.`,
}
