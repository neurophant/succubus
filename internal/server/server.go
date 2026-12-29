// SPDX-License-Identifier: MIT

package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/neurophant/succubus/internal/config"
	"github.com/neurophant/succubus/internal/engine"
	"github.com/neurophant/succubus/internal/journal"
	"github.com/neurophant/succubus/internal/metrics"
	"github.com/neurophant/succubus/internal/scenario"
)

// The timeouts of the listeners are the owner's design decisions. No time to write is set
// on a server: it would cut a stream that is slow on purpose — every answer carries the
// deadline of its own hold instead.
const (
	readHeaderTimeout = 10 * time.Second
	idleTimeout       = 120 * time.Second
	maxHeaderBytes    = 16 * 1024
)

// Build names the build of the tarpit for its report: the version, the revision it was
// built from and the seed of the run.
type Build struct {
	Version  string
	Revision string
	Seed     uint64
}

// errNoReload is the answer of a reload asked before the run set one.
var errNoReload = errors.New("the run set no reload")

// Server is the tarpit on its two listeners: the catch-all the attackers reach and the
// listener that reports about the run.
type Server struct {
	catch      *http.Server
	management *http.Server
	handler    *Handler
	listener   map[*http.Server]net.Listener
	reload     func() (int, error) // what a reload of the standing set does, and how many scenarios it leaves
}

// New returns a server answering from the scenarios under a configuration, over a store
// of sessions, counting what it did into the metrics of the build and keeping the entry of
// every request in the journal given; no journal keeps nothing.
func New(cfg *config.Config, scenarios []*scenario.Scenario, store *engine.Store, log *slog.Logger, build Build,
	jrnl journal.Journal) (*Server, error) {
	m := metrics.New(metrics.Build{Version: build.Version, Revision: build.Revision}, build.Seed, store.Counts)
	handler, err := NewHandler(store, cfg, scenarios, log, m, jrnl)
	if err != nil {
		return nil, err
	}
	catch := &http.Server{
		Addr:              cfg.Listen,
		Handler:           handler,
		ReadHeaderTimeout: readHeaderTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
	}
	s := &Server{catch: catch, handler: handler, listener: map[*http.Server]net.Listener{}}
	s.management = &http.Server{Addr: cfg.Management.Listen, Handler: newManagement(m, handler.report, s.reloadNow), ReadHeaderTimeout: readHeaderTimeout}
	return s, nil
}

// SetReload names what a reload of the standing set does: the listener of the management
// calls it when it is asked to reload, and answers with how many scenarios it left. It
// stands before the server listens.
func (s *Server) SetReload(reload func() (int, error)) {
	s.reload = reload
}

// reloadNow is the reload of the run for the listener of the management: the one the run
// set, or an error while none stands.
func (s *Server) reloadNow() (int, error) {
	if s.reload == nil {
		return 0, errNoReload
	}
	return s.reload()
}

// Reload puts the scenarios under a new configuration in place of the standing ones; the
// addresses of the listeners are the ones the server started with.
func (s *Server) Reload(cfg *config.Config, scenarios []*scenario.Scenario) error {
	return s.handler.Reload(cfg, scenarios)
}

// Report returns the statistics of the run as they stand: what was counted, and the
// sessions of the store.
func (s *Server) Report() metrics.Report {
	return s.handler.report()
}

// StreamsActive returns the places among the streams taken by the answers being served now.
func (s *Server) StreamsActive() int64 {
	return s.handler.metrics.Streams()
}

// Listen opens both listeners; a listener that cannot be opened is an error, and the one
// opened before it is closed.
func (s *Server) Listen() error {
	for _, srv := range []*http.Server{s.catch, s.management} {
		ln, err := net.Listen("tcp", srv.Addr)
		if err != nil {
			for opened, listener := range s.listener {
				_ = listener.Close()
				delete(s.listener, opened)
			}
			return err
		}
		s.listener[srv] = ln
	}
	return nil
}

// Addresses returns where the catch-all and the listener of the report listen, as they
// were opened.
func (s *Server) Addresses() (catch, management string) {
	return s.listener[s.catch].Addr().String(), s.listener[s.management].Addr().String()
}

// Serve answers on both listeners until the context ends or a listener fails; a context
// that ends is followed by a shutdown of the time given, after which what is still held
// is cut.
func (s *Server) Serve(ctx context.Context, shutdownFor time.Duration) error {
	group, ctx := errgroup.WithContext(ctx)
	for _, srv := range []*http.Server{s.catch, s.management} {
		group.Go(func() error {
			err := srv.Serve(s.listener[srv])
			if errors.Is(err, http.ErrServerClosed) {
				return nil
			}
			return err
		})
	}
	group.Go(func() error {
		<-ctx.Done()
		return s.shutdown(shutdownFor)
	})
	return group.Wait()
}

// shutdown stops the listeners and lets the answers in flight end, for a time at most.
func (s *Server) shutdown(within time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), within)
	defer cancel()
	var errs []error
	for _, srv := range []*http.Server{s.catch, s.management} {
		if err := srv.Shutdown(ctx); err != nil {
			errs = append(errs, srv.Close())
		}
	}
	return errors.Join(errs...)
}
