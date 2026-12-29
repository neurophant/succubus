// SPDX-License-Identifier: MIT

package main

import (
	"github.com/spf13/cobra"

	"github.com/neurophant/succubus/internal/app"
)

func newServeCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "serve",
		Short:   "Run the tarpit server",
		GroupID: groupRun,
		Example: `# the eight samples of the binary, for a demo
succubus serve --demo
# the set and the configuration of the working directory
succubus serve --scenarios scenarios --config config.yaml`,
		Args: cobra.NoArgs,
		RunE: runServe,
	}
	addServeFlags(cmd)
	return cmd
}

// addServeFlags states what the command line may set over the configuration; what is not
// stated on it, the configuration decides.
func addServeFlags(cmd *cobra.Command) {
	flags := cmd.Flags()
	flags.String("config", defaultConfig, "path to the YAML configuration; a missing file leaves the defaults")
	flags.String("scenarios", defaultScenarios, "directory with the scenario files")
	flags.String("language-dir", "", "directory of the lists of words taken by succubus language install; by default the directory of the binary")
	flags.String("listen", "", "address of the catch-all; overrides listen of the configuration")
	flags.String("management", "", "address of the listener that reports about the run; overrides management.listen")
	flags.Uint64("seed", 0, "seed of the run, 0 drawing one at the start; overrides seed of the configuration")
	flags.Float64("delay-scale", 1, "multiplier of every delay; overrides delay_scale of the configuration")
	flags.String("log-format", "", "console or json; overrides log.format of the configuration")
	flags.Bool("dashboard", false, "draw the statistics of the run on the terminal; by default the configuration decides, and only on a terminal")
	addDemoFlag(cmd)
}

// runServe loads what the run answers from, opens the journal of the requests the
// configuration names — before anything listens — and serves until a signal stops it; the
// journal closes when the run ended and the answers in flight are over.
func runServe(cmd *cobra.Command, _ []string) error {
	flags := cmd.Flags()
	opts := app.Options{Err: cmd.ErrOrStderr()}
	opts.ConfigPath, _ = flags.GetString("config")
	opts.ScenariosDir, _ = flags.GetString("scenarios")
	opts.LanguageDir, _ = flags.GetString("language-dir")
	opts.Listen = statedString(cmd, "listen")
	opts.Management = statedString(cmd, "management")
	opts.LogFormat = statedString(cmd, "log-format")
	opts.Dashboard = statedBool(cmd, "dashboard")
	opts.Version, opts.Revision = build()
	if cmd.Flags().Changed("seed") {
		seed, _ := flags.GetUint64("seed")
		opts.Seed = &seed
	}
	if cmd.Flags().Changed("delay-scale") {
		scale, _ := flags.GetFloat64("delay-scale")
		opts.DelayScale = &scale
	}
	demo, err := demoOf(cmd)
	if err != nil {
		return err
	}
	opts.Demo = demo

	standing, err := app.Load(opts)
	if err != nil {
		return err
	}
	jrnl, closeJournal, err := openJournal(standing.Config.Log.RequestsFile, app.NewLogger(standing.Config.Log, opts.Err))
	if err != nil {
		return err
	}
	defer closeJournal()
	return app.Serve(cmd.Context(), opts, standing, jrnl)
}

// statedString returns what a flag states when it was stated on the command line, and
// nothing when it was not.
func statedString(cmd *cobra.Command, name string) *string {
	if !cmd.Flags().Changed(name) {
		return nil
	}
	value, _ := cmd.Flags().GetString(name)
	return &value
}

// statedBool is statedString for a flag that states whether something is on.
func statedBool(cmd *cobra.Command, name string) *bool {
	if !cmd.Flags().Changed(name) {
		return nil
	}
	value, _ := cmd.Flags().GetBool(name)
	return &value
}
