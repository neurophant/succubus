// SPDX-License-Identifier: MIT

// Command succubus is a deterministic HTTP tarpit for autonomous LLM agents.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	err := newRootCommand().Execute()
	// A command that ends with a code of its own is read before the rest: the library would
	// end the binary with 1 and the cause on the error output.
	var status exitStatus
	if errors.As(err, &status) {
		if status.cause != nil {
			fmt.Fprintln(os.Stderr, "Error:", status.cause)
		}
		os.Exit(status.code)
	}
	cobra.CheckErr(err)
}
