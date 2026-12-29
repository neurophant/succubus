// SPDX-License-Identifier: MIT

package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/spf13/cobra"

	"github.com/neurophant/succubus/internal/app"
)

func newReloadCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "reload",
		Short:   "Ask a running server to load the configuration and the scenarios again",
		GroupID: groupRun,
		Example: `# the run of the working directory, by management.listen of its configuration
succubus reload
# a run elsewhere
succubus reload --management 127.0.0.1:9091`,
		Args: cobra.NoArgs,
		RunE: runReload,
	}
	cmd.Flags().String("config", defaultConfig, "path to the YAML configuration; names the address of the listener of the management when --management is not stated")
	cmd.Flags().String("management", "", "address of the listener that reports about the run; overrides management.listen of the configuration")
	return cmd
}

// runReload asks the run on the address of its listener of the management to load the
// configuration and the scenarios again — what a SIGHUP of the process does — and writes the
// answer of the run. The command reads no scenario: the run loads them.
func runReload(cmd *cobra.Command, _ []string) error {
	opts := app.Options{}
	opts.ConfigPath, _ = cmd.Flags().GetString("config")
	opts.Management = statedString(cmd, "management")
	address, err := app.ManagementListen(opts)
	if err != nil {
		return err
	}
	return writeReload(cmd.OutOrStdout(), http.DefaultClient, address)
}

// writeReload asks the run on the address of its listener of the management to reload, and
// writes what it answered: the answer of a reload that went through as it came, and the
// error of one that did not as the error of the command. The command asks once and leaves
// no connection open behind it.
func writeReload(out io.Writer, client *http.Client, address string) error {
	defer client.CloseIdleConnections()
	res, err := client.Post("http://"+address+"/reload", "application/json", nil) //nolint:gosec // the address is the operator's own, from the command line or the configuration
	if err != nil {
		return err
	}
	answer, read := io.ReadAll(res.Body)
	if err := errors.Join(read, res.Body.Close()); err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", res.Status, strings.TrimSpace(string(answer)))
	}
	_, err = out.Write(answer)
	return err
}
