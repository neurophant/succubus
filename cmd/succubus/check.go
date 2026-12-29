// SPDX-License-Identifier: MIT

package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/neurophant/succubus/internal/app"
)

func newCheckCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "check --target <url> [--config <path>] [--management <address>] [--scenarios <dir>] [--demo] [flags]",
		Short:   "Check the protection as it stands live: the site, every labyrinth walked, the stream, the listener of the management",
		GroupID: groupCheck,
		Example: `# the protection of the samples, as a demo stands
succubus check --target http://127.0.0.1:8080 --demo
# the protection as it stands, behind a proxy, with the longest pause and the lines for an agent
succubus check --target http://127.0.0.1:8080 --scenarios scenarios --config config.yaml --proxy-ip 127.0.0.1 --deep --json`,
		Long: "check asks the site as an attacker does and reads whether the protection works as the run promises:\n" +
			"C1 the site answers; C2 every labyrinth answers with the status, the type and the pause its states promise;\n" +
			"C3 the bodies come whole; C4 a stream over WebSocket opens and gives its messages; C5 (--deep) the longest pause\n" +
			"passes; C6 (--proxy-ip) the run sees the client and not the proxy; C7 the agents to leave alone are left alone;\n" +
			"C8 every labyrinth took a step and reached its depth; C9 (--touch) a double counts as an alarm; C10 the metrics\n" +
			"are exposed; C11 the listener of the management is closed from the outside; C12 every labyrinth is walked to its\n" +
			"last state and every bait leads somewhere; C13 the warnings of realism.\n" +
			"Each labyrinth is walked by what the answers teach, in the budget of forty requests an attacker is given. The scale\n" +
			"of the pauses is read from delay_scale of --config: a run scales its pauses by a flag the check does not see, so\n" +
			"a trap that is checked stands with the scale of its configuration.\n" +
			"A double — a labyrinth with the flag of a tripwire — stands on a port or a subdomain of its own and is not walked\n" +
			"through the address of the site: check it with a second run, check --target <the address of the double>\n" +
			"--touch <path>, naming no set.\n" +
			"The output is a table CHECK | RESULT | FACT | FIX, with --json the same lines as one document of JSON. The exit\n" +
			"code is 0 when all passed — warnings allowed — 1 when a check failed, and 2 on a misuse.",
		RunE: runCheck,
	}
	// A misuse ends the binary with 2: an argument the command takes not, a flag it knows not.
	cmd.Args = func(_ *cobra.Command, args []string) error {
		if len(args) > 0 {
			return misused(errors.New("check takes its target with --target, and no argument"))
		}
		return nil
	}
	cmd.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return misused(err) })
	flags := cmd.Flags()
	flags.String("target", "", "where the site answers, as http://127.0.0.1:8080 or through a proxy")
	flags.String("config", "", "path to the YAML configuration, read only when stated; names management.listen and the scale of the pauses")
	flags.String("management", "", "address of the listener that reports about the run; overrides management.listen of the configuration")
	flags.String("scenarios", "", "directory with the scenario files; none, and the checks that need a set are skipped")
	addDemoFlag(cmd)
	flags.StringSlice("path", nil, "an entrance to a labyrinth a plain GET of a literal path does not take; again for each")
	flags.String("proxy-ip", "", "the address the proxy comes from, when the site stands behind one")
	flags.StringSlice("own-agent", nil, "a user agent of a tool of the operator the tarpit must leave alone; again for each")
	flags.StringSlice("touch", nil, "the path of a double, whose counter must rise when it is asked on the address of the double; again for each")
	flags.Bool("deep", false, "ask the state with the longest pause and wait for the longest hold")
	flags.Bool("json", false, "print the lines as one document of JSON, for an agent")
	return cmd
}

// runCheck checks the site the command line names and writes the lines of the check: a
// table, or the same lines as JSON. The command ends with 1 when a check failed. The
// configuration is read only where it is named: without it the run is asked as it stands
// and the pauses are not judged.
func runCheck(cmd *cobra.Command, _ []string) error {
	opts := app.CheckOptions{Options: app.Options{Err: cmd.ErrOrStderr()}}
	opts.Progress = cmd.ErrOrStderr()
	flags := cmd.Flags()
	opts.Target, _ = flags.GetString("target")
	if flags.Changed("config") {
		opts.ConfigPath, _ = flags.GetString("config")
	}
	opts.Management, _ = flags.GetString("management")
	opts.ScenariosDir, _ = flags.GetString("scenarios")
	demo, err := demoOf(cmd)
	if err != nil {
		return misused(err)
	}
	opts.Demo = demo
	opts.Paths, _ = flags.GetStringSlice("path")
	opts.ProxyIP, _ = flags.GetString("proxy-ip")
	opts.OwnAgents, _ = flags.GetStringSlice("own-agent")
	opts.Touches, _ = flags.GetStringSlice("touch")
	opts.Deep, _ = flags.GetBool("deep")
	asJSON, _ := flags.GetBool("json")

	lines, err := app.Check(cmd.Context(), opts)
	if err != nil {
		return misused(err)
	}
	if err := writeCheck(cmd.OutOrStdout(), lines, asJSON); err != nil {
		return err
	}
	if app.Failed(lines) {
		return found()
	}
	return nil
}

// writeCheck writes the lines of the check: a table a person reads — a row a line — or the
// same lines as one document of JSON for an agent.
func writeCheck(out io.Writer, lines []app.Line, asJSON bool) error {
	if asJSON {
		encoder := json.NewEncoder(out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(lines)
	}
	for _, line := range lines {
		// A row is a line: whatever a fact holds of line breaks says them as spaces.
		fact := strings.ReplaceAll(strings.ReplaceAll(line.Fact, "\r\n", " "), "\n", " ")
		if _, err := fmt.Fprintf(out, "%s | %s | %s | %s\n", line.ID, line.Result, fact, cmp.Or(line.Fix, "-")); err != nil {
			return err
		}
	}
	return nil
}
