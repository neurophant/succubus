// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/neurophant/succubus/internal/app"
	"github.com/neurophant/succubus/internal/scenario"
)

// limitsOf returns what a scenario may ask for under the configuration of the working
// directory: the commands of an author check a scenario the way validate does, from the same
// file and under the same bounds.
func limitsOf() (scenario.Limits, error) {
	return app.LimitsOf(defaultConfig)
}

// ensureAbsent refuses a file that stands: the commands of an author never write over what
// stands.
func ensureAbsent(path string) error {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	return fmt.Errorf("%s stands: name another file, or remove it", path)
}

// writeNew writes a file that stands nowhere yet. It is written whole under a name of its own
// and takes its place at the end, so that no reader of the directory sees half of it.
func writeNew(path string, data []byte) error {
	if err := ensureAbsent(path); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".succubus-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(file.Name()) }()
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	// A scenario is read by the server, by the user that runs it — not by its author alone.
	if err := os.Chmod(file.Name(), 0o644); err != nil { //nolint:gosec // see above
		return err
	}
	return os.Rename(file.Name(), path) //nolint:gosec // the path is the operator's own
}

// counted names a number with its noun, in words when it is one.
func counted(n int, one, many string) string {
	if n == 1 {
		return "one " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}

// warned writes the warnings of a set, each on its own line.
func warned(out io.Writer, warnings []*scenario.Issue) error {
	for _, warning := range warnings {
		if _, err := fmt.Fprintln(out, warning); err != nil {
			return err
		}
	}
	return nil
}
