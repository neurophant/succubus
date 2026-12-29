// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/neurophant/succubus/internal/scenario"
)

func newInstallCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "install <file> --scenarios <dir>",
		Short:   "Check a scenario with the directory of scenarios and copy it there",
		GroupID: groupAuthor,
		Example: `# checked with the set, then copied into it
succubus install orders-api.yaml --scenarios scenarios`,
		Args: cobra.ExactArgs(1),
		RunE: runInstall,
	}
	cmd.Flags().String("scenarios", defaultScenarios, "the directory of the scenarios of a run")
	return cmd
}

// runInstall checks the file as a member of the set of the directory — the identifier unique,
// the paths reported as validate reports them — and copies it there when the set loads; a
// file that does not load is refused and nothing is copied. It then names the next action: a
// server that runs takes the set on a reload — by the command reload or by a SIGHUP — one
// that does not run takes it at its start. Install itself opens no connection and touches no
// process.
func runInstall(cmd *cobra.Command, args []string) error {
	out := cmd.OutOrStdout()
	file := args[0]
	dir, _ := cmd.Flags().GetString("scenarios")
	limits, err := limitsOf()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(file) //nolint:gosec // the path is the operator's own
	if err != nil {
		return err
	}
	sources, err := around(dir, file)
	if err != nil {
		return err
	}
	sources = append(sources, scenario.Source{Name: file, Data: data})
	res, err := scenario.Check(sources, limits)
	if err != nil {
		return fmt.Errorf("nothing is copied:\n%w", err)
	}

	target := filepath.Join(dir, filepath.Base(file))
	switch standing, err := sameFile(file, target); {
	case err != nil:
		return err
	case standing:
		if _, err := fmt.Fprintf(out, "%s already stands in %s (%s in the set)\n", file, dir, counted(len(res.Scenarios), "scenario", "scenarios")); err != nil {
			return err
		}
	default:
		if err := writeNew(target, data); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "installed %s (%s in the set)\n", target, counted(len(res.Scenarios), "scenario", "scenarios")); err != nil {
			return err
		}
	}
	if err := warned(out, res.Warnings); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, "next: a server that runs takes the set on a reload — succubus reload, or kill -HUP <pid>; one that does not run takes it at its start")
	return err
}

// around lists the scenarios of a directory as their bytes, each by its path, with the file
// named left out: it is the candidate, and it stands in the set once.
func around(dir, candidate string) ([]scenario.Source, error) {
	files, err := scenario.Files(dir)
	if err != nil {
		return nil, err
	}
	var sources []scenario.Source
	for _, file := range files {
		if standing, err := sameFile(file, candidate); err != nil {
			return nil, err
		} else if standing {
			continue
		}
		data, err := os.ReadFile(file) //nolint:gosec // a file of the directory the operator named
		if err != nil {
			return nil, err
		}
		sources = append(sources, scenario.Source{Name: file, Data: data})
	}
	return sources, nil
}

// sameFile reports whether two paths name one file of the disk.
func sameFile(a, b string) (bool, error) {
	first, errA := os.Stat(a)
	second, errB := os.Stat(b)
	switch {
	case errors.Is(errA, os.ErrNotExist) || errors.Is(errB, os.ErrNotExist):
		return false, nil
	case errA != nil:
		return false, errA
	case errB != nil:
		return false, errB
	}
	return os.SameFile(first, second), nil
}
