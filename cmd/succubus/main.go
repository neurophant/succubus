// SPDX-License-Identifier: MIT

// Command succubus is a deterministic HTTP tarpit for autonomous LLM agents.
package main

import "github.com/spf13/cobra"

func main() {
	cobra.CheckErr(newRootCommand().Execute())
}
