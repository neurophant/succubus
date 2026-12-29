// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"net/http"

	"github.com/spf13/cobra"

	"github.com/neurophant/succubus/internal/language"
)

// exampleLanguage is the example of the help of language and of its command install.
const exampleLanguage = `# the lists of words beside the binary; --dir names another directory
succubus language install`

func newLanguageCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "language",
		Short:   "The lists of words the documents of the tarpit draw from",
		GroupID: groupRun,
		Example: exampleLanguage,
		Args:    cobra.NoArgs,
	}
	cmd.AddCommand(newLanguageInstallCommand())
	return cmd
}

func newLanguageInstallCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "install [--dir <dir>]",
		Short:   "Take the lists of English words and of names from their public sources and set them beside the binary",
		Example: exampleLanguage,
		Args:    cobra.NoArgs,
		RunE:    runLanguageInstall,
	}
	cmd.Flags().String("dir", "", "the directory the lists are set in; by default the directory of the binary")
	return cmd
}

// runLanguageInstall takes the lists from their sources — the 12dicts lists of Alan Beale, in
// the public domain, and random-name under the licence of MIT — and sets them in the
// directory, with the licence of the one and a notice of where they come from beside them.
// Nothing enters the repository or the binary. A server that is not running takes the lists at
// its start; one that is running keeps the words it started with until a restart.
func runLanguageInstall(cmd *cobra.Command, _ []string) error {
	out := cmd.OutOrStdout()
	dir, _ := cmd.Flags().GetString("dir")
	if dir == "" {
		var err error
		if dir, err = language.Directory(); err != nil {
			return err
		}
	}
	report, err := language.Install(cmd.Context(), dir, language.Public(), http.DefaultClient)
	if err != nil {
		return fmt.Errorf("the lists are not set in %s:\n%w", dir, err)
	}
	if _, err := fmt.Fprintf(out, "the lists stand in %s: %s of the 12dicts lists of Alan Beale (public domain), %s and %s of random-name (MIT), with its licence and a notice beside them\n",
		dir, counted(report.English, "English word", "English words"), counted(report.Given, "given name", "given names"), counted(report.Family, "surname", "surnames")); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "a server that is not running takes them at its start; one that is running keeps its words until a restart")
	return err
}
