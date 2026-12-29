// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"io"
	"runtime/debug"

	"github.com/spf13/cobra"
)

// version is the release version: the linker sets it at a release, a plain build keeps dev.
var version = "dev"

func newVersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "version",
		Short:   "Print the version, the commit and the commit time",
		Example: `succubus version`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return writeVersion(cmd.OutOrStdout())
		},
	}
}

// writeVersion reports the version with the commit the binary was built from; unknown stands
// where the build carries no such record.
func writeVersion(w io.Writer) error {
	commit, commitTime, modified := buildProvenance()
	if modified {
		commit += " (modified)"
	}
	_, err := fmt.Fprintf(w, "succubus %s\ncommit %s\ncommit time %s\n", version, commit, commitTime)
	return err
}

// build names the build of the tarpit for what reports about it: its version and the
// revision it was built from.
func build() (release, revision string) {
	revision, _, _ = buildProvenance()
	return version, revision
}

// buildProvenance reads the commit, its time and whether the tree carried local
// modifications from the build information of the running binary; what the build carries
// no record of is unknown.
func buildProvenance() (commit, commitTime string, modified bool) {
	const unknown = "unknown"
	commit, commitTime = unknown, unknown
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			commit = setting.Value
		case "vcs.time":
			commitTime = setting.Value
		case "vcs.modified":
			modified = setting.Value == "true"
		}
	}
	return
}
