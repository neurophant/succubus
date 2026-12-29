// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/skeleton"
)

func newChainCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "chain <files> --out <dir>",
		Short:   "Close a ring over scenarios: the bait of each names the entrance of the next",
		GroupID: groupAuthor,
		Example: `# a ring of three samples, walked without end
succubus chain scenarios/api-sqli-maze.yaml scenarios/idor-api.yaml scenarios/spring-actuator.yaml --out ring`,
		Args: cobra.MinimumNArgs(1),
		RunE: runChain,
	}
	cmd.Flags().String("out", "", "the directory the copies of the ring are written to")
	return cmd
}

// runChain closes a ring over the files named and writes their copies to the directory named:
// the bait of the deepest document of each labyrinth receives the entrance of the next, and
// the last names the first. The files named stay as they are. The ring is checked as one set
// before anything is written, and a file that stands in the directory is never written over.
func runChain(cmd *cobra.Command, args []string) error {
	out := cmd.OutOrStdout()
	dir, _ := cmd.Flags().GetString("out")
	if dir == "" {
		return errors.New("--out names the directory the copies of the ring are written to")
	}
	limits, err := limitsOf()
	if err != nil {
		return err
	}
	var sources []scenario.Source
	for _, file := range args {
		data, err := os.ReadFile(file) //nolint:gosec // the path is the operator's own
		if err != nil {
			return err
		}
		sources = append(sources, scenario.Source{Name: file, Data: data})
	}
	chain, err := skeleton.Ring(sources, limits)
	if err != nil {
		return fmt.Errorf("nothing is written:\n%w", err)
	}
	// Nothing is written before every file of the ring is free to be written.
	paths := make([]string, len(chain.Files))
	for i, file := range chain.Files {
		paths[i] = filepath.Join(dir, filepath.Base(file.Name))
		if err := ensureAbsent(paths[i]); err != nil {
			return fmt.Errorf("nothing is written:\n%w", err)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // the directory is read by the server, by the user that runs it
		return err
	}
	for i, file := range chain.Files {
		if err := writeNew(paths[i], file.Data); err != nil {
			return err
		}
	}
	for _, link := range chain.Links {
		if _, err := fmt.Fprintf(out, "%s: the bait of %s names %s, the entrance of %s\n", link.Scenario, link.State, link.Entry, link.To); err != nil {
			return err
		}
	}
	for _, skip := range chain.Skipped {
		if _, err := fmt.Fprintln(out, skip); err != nil {
			return err
		}
	}
	if err := warned(out, chain.Set.Warnings); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "the ring of %s is written to %s\n", counted(len(chain.Files), "labyrinth", "labyrinths"), dir)
	return err
}
