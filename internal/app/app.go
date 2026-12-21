// SPDX-License-Identifier: MIT

// Package app assembles a run of the tarpit from what the command line gives, keeps it
// through the signals, and ends it without cutting what may still end.
package app

import (
	"context"
	"io"
	"log/slog"
	"math/rand/v2"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/neurophant/succubus/internal/config"
	"github.com/neurophant/succubus/internal/dashboard"
	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/journal"
	"github.com/neurophant/succubus/internal/scenario"
	"github.com/neurophant/succubus/internal/server"
)

// The times of a run that the operator does not set are the owner's design decisions.
const (
	shutdownFor = 30 * time.Second // how long a stop waits for the answers in flight
	sweepEvery  = time.Minute      // how often the sessions whose lifetime passed are removed
)

// Options are what the command line gives a run. What is not set is left alone and the
// configuration decides.
type Options struct {
	ConfigPath   string   // the file of the configuration; a missing file leaves the defaults
	ScenariosDir string   // the directory of the scenario files
	Listen       *string  // the address of the catch-all
	Management   *string  // the address of the listener that reports about the run
	Seed         *uint64  // the seed of the run
	Version      string   // the version of the build
	Revision     string   // the revision the build was built from
	DelayScale   *float64 // the multiplier of every delay
	LogFormat    *string  // console or json
	Dashboard    *bool    // whether the run draws its statistics on the terminal; nil leaves it to the configuration and to the terminal
	Out          io.Writer
	Err          io.Writer
}

// Standing is what a run answers from at one moment: the configuration and the scenarios
// loaded and validated under it.
type Standing struct {
	Config    *config.Config
	Scenarios []*scenario.Scenario
	Warnings  []*scenario.Issue
}

// Load reads the configuration under the options and loads the scenarios under it; a
// configuration a run cannot start from, or a set of scenarios that does not load, is an
// error.
func Load(opts Options) (*Standing, error) {
	cfg, err := config.Load(opts.ConfigPath)
	if err != nil {
		return nil, err
	}
	if opts.Listen != nil {
		cfg.Listen = *opts.Listen
	}
	if opts.Management != nil {
		cfg.Management.Listen = *opts.Management
	}
	if opts.Seed != nil {
		cfg.Seed = *opts.Seed
	}
	if opts.DelayScale != nil {
		cfg.DelayScale = *opts.DelayScale
	}
	if opts.LogFormat != nil {
		cfg.Log.Format = *opts.LogFormat
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	res, err := scenario.Load(opts.ScenariosDir, Limits(cfg))
	if err != nil {
		return nil, err
	}
	return &Standing{Config: cfg, Scenarios: res.Scenarios, Warnings: res.Warnings}, nil
}

// Limits returns what a scenario may ask for under a configuration: the largest document, the
// longest hold, and the bound of a bait, which the format states.
func Limits(cfg *config.Config) scenario.Limits {
	return scenario.Limits{
		MaxBloatKB:   cfg.Limits.MaxBloatKB,
		MaxHoldMS:    int(cfg.Limits.MaxHold.Duration / time.Millisecond),
		MaxBaitBytes: scenario.BaitMaxBytes,
	}
}

// LimitsOf reads the configuration of a path — a missing file leaves the defaults — and
// returns what a scenario may ask for under it: the bounds the commands of an author check
// a scenario with, the same ones validate and a run hold it to.
func LimitsOf(path string) (scenario.Limits, error) {
	cfg, err := config.Load(path)
	if err != nil {
		return scenario.Limits{}, err
	}
	if err := cfg.Validate(); err != nil {
		return scenario.Limits{}, err
	}
	return Limits(cfg), nil
}

// Serve runs the tarpit until the context ends or a listener fails, keeping the entry of
// every request in the journal given; no journal keeps nothing and builds no line. The
// journal is the one the run started with: a changed path in the configuration needs a
// restart. A SIGHUP loads the configuration and the scenarios again: what loads goes in
// place of the standing set, and what does not leaves it, with the error in the log. A
// SIGINT or a SIGTERM stops the run, letting the answers in flight end for the time a stop
// waits.
func Serve(ctx context.Context, opts Options, standing *Standing, jrnl journal.Journal) error {
	cfg := standing.Config
	log := NewLogger(cfg.Log, opts.Err)

	// The signals are taken before anything of the run stands: a stop or a reload that comes
	// at the first line of the log, or before it, waits for the watcher and ends the run as
	// it should, and no signal kills the process by the default of the system.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)

	// A seed of zero is drawn at the start, and the log carries it: the run can be made
	// again from it.
	seed := cfg.Seed
	if seed == 0 {
		seed = rand.Uint64()
	}
	store := engine.NewStore(engine.StoreOptions{
		Seed:        seed,
		SessionTTL:  cfg.Session.TTL.Duration,
		MaxSessions: cfg.Session.Max,
		SweepEvery:  sweepEvery,
	})
	srv, err := server.New(cfg, standing.Scenarios, store, log, server.Build{Version: opts.Version, Revision: opts.Revision, Seed: seed}, jrnl)
	if err != nil {
		return err
	}
	if err := srv.Listen(); err != nil {
		return err
	}
	catch, management := srv.Addresses()
	log.Info("the tarpit listens", "catch_all", catch, "management", management, "seed", seed, "scenarios", len(standing.Scenarios))
	for _, warning := range standing.Warnings {
		log.Warn(warning.String())
	}

	ctx, stop := context.WithCancel(ctx)
	defer stop()
	var watchers sync.WaitGroup
	watchers.Add(1)
	go func() {
		defer watchers.Done()
		store.Run(ctx)
	}()
	watchers.Add(1)
	go func() {
		defer watchers.Done()
		watchSignals(ctx, stop, opts, srv, log, signals)
	}()
	if dashboardOn(opts, cfg) {
		// The statistics are drawn on the standard output; the log keeps to its own writer,
		// so that nothing breaks the picture.
		watchers.Add(1)
		go func() {
			defer watchers.Done()
			dashboard.New(stdout(opts), opts.Version, cfg.Dashboard.Interval.Duration).Run(ctx, func() dashboard.View {
				return dashboard.View{Report: srv.Report(), StreamsActive: srv.StreamsActive()}
			})
		}()
	}

	err = srv.Serve(ctx, shutdownFor)
	stop()
	watchers.Wait()
	return err
}

// dashboardOn says whether the run draws its statistics on the terminal: the command line
// states it when it says anything; otherwise the configuration allows it, and only on a
// terminal — in a container without one the log stays a log.
func dashboardOn(opts Options, cfg *config.Config) bool {
	if opts.Dashboard != nil {
		return *opts.Dashboard
	}
	return cfg.Dashboard.Enabled && terminal(stdout(opts))
}

// stdout is where the run writes for the operator: the writer given, or the standard output.
func stdout(opts Options) io.Writer {
	if opts.Out != nil {
		return opts.Out
	}
	return os.Stdout
}

// terminal says whether a writer is a terminal: a device of characters, as the operating
// system tells of the file behind it.
func terminal(out io.Writer) bool {
	file, ok := out.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// watchSignals reloads the standing set on a SIGHUP and stops the run on a SIGINT or a
// SIGTERM, until the context ends. The channel is the one the run took its signals in before
// anything stood: a signal of the first moment waits in it for the watcher.
func watchSignals(ctx context.Context, stop func(), opts Options, srv *server.Server, log *slog.Logger, signals <-chan os.Signal) {
	for {
		select {
		case <-ctx.Done():
			return
		case received := <-signals:
			if received != syscall.SIGHUP {
				log.Info("stopping", "signal", received.String())
				stop()
				return
			}
			next, err := Load(opts)
			if err == nil {
				err = srv.Reload(next.Config, next.Scenarios)
			}
			if err != nil {
				log.Error("reload: the standing set stays", "err", err)
				continue
			}
			log.Info("reloaded", "scenarios", len(next.Scenarios))
			for _, warning := range next.Warnings {
				log.Warn(warning.String())
			}
		}
	}
}

// NewLogger returns the logger of a run on its writer: a line a record, or a record in JSON.
func NewLogger(cfg config.Log, out io.Writer) *slog.Logger {
	if out == nil {
		out = os.Stderr
	}
	var level slog.Level
	switch cfg.Level {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}
	options := &slog.HandlerOptions{Level: level}
	if cfg.Format == "json" {
		return slog.New(slog.NewJSONHandler(out, options))
	}
	return slog.New(slog.NewTextHandler(out, options))
}
