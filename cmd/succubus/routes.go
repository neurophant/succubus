// SPDX-License-Identifier: MIT

package main

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/neurophant/succubus/internal/app"
	"github.com/neurophant/succubus/internal/proxy"
	"github.com/neurophant/succubus/internal/scenario"
)

func newRoutesCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "routes",
		Short:   "Print the paths of the set as a proxy takes them",
		GroupID: groupRun,
		Example: `# the paths of the set in the syntax of nginx, for the recipe of the proxy
succubus routes --scenarios scenarios --format nginx
# the routes of the doubles too, for a double on a host of its own behind the same proxy
succubus routes --scenarios scenarios --format nginx --doubles`,
		Long: "routes prints every route of the set in the syntax of a proxy: an exact path and a prefix as a directive " +
			"of its configuration, sent to the listener of the catch-all — from an Ingress to the Service of the tarpit; " +
			"a regular expression over the path the same way from every proxy; a regular expression over " +
			"the whole request as a comment always, for a proxy takes none — the agent that prepares the proxy names " +
			"the paths it takes. The set loads as a run loads it, and the warnings of the set go to the error output.\n" +
			"A double — a labyrinth with the flag of a tripwire — stands on a port or a subdomain of its own, where " +
			"everything goes to the tarpit: its routes are left out, for they are paths of the real site, and --doubles " +
			"prints them — for a double on a host of its own behind the same proxy.",
		Args: cobra.NoArgs,
		RunE: runRoutes,
	}
	cmd.Flags().String("format", "", "the proxy: "+strings.Join(proxy.Names(), ", "))
	cmd.Flags().String("config", defaultConfig, "path to the YAML configuration")
	cmd.Flags().String("scenarios", defaultScenarios, "directory with the scenario files")
	cmd.Flags().Bool("doubles", false, "print the routes of the doubles too, for a double on a host of its own behind the same proxy")
	return cmd
}

// runRoutes loads the configuration and the set the way a run does, and writes the paths of
// the set to the proxy named — without the doubles, unless --doubles is set; the warnings of
// the set go to the error output, so that nothing but the paths stands in the output.
func runRoutes(cmd *cobra.Command, _ []string) error {
	name, _ := cmd.Flags().GetString("format")
	format, err := proxy.Parse(name)
	if err != nil {
		return err
	}
	opts := app.Options{Err: cmd.ErrOrStderr()}
	opts.ConfigPath, _ = cmd.Flags().GetString("config")
	opts.ScenariosDir, _ = cmd.Flags().GetString("scenarios")
	standing, err := app.Load(opts)
	if err != nil {
		return err
	}
	upstream, err := proxy.UpstreamOf(standing.Config.Listen)
	if err != nil {
		return err
	}
	for _, warning := range standing.Warnings {
		if _, err := fmt.Fprintln(cmd.ErrOrStderr(), warning); err != nil {
			return err
		}
	}
	doubles, err := cmd.Flags().GetBool("doubles")
	if err != nil {
		return err
	}
	return proxy.Write(cmd.OutOrStdout(), format, scenario.Paths(standing.Scenarios, doubles), upstream)
}
