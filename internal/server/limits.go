// SPDX-License-Identifier: MIT

package server

import (
	"context"
	"time"

	"golang.org/x/sync/semaphore"

	"github.com/neurophant/succubus/internal/config"
)

// limits bound what the tarpit spends on its attackers at once.
type limits struct {
	streams chan struct{}       // a place for every stream answering at once
	bodies  *semaphore.Weighted // the memory set aside under the generated bodies
	wait    time.Duration       // how long a body waits for its memory
}

// newLimits returns the limits of a configuration.
func newLimits(cfg config.Limits) *limits {
	return &limits{
		streams: make(chan struct{}, cfg.MaxConcurrentStreams),
		bodies:  semaphore.NewWeighted(cfg.BudgetBytes()),
		wait:    cfg.BudgetWait.Duration,
	}
}

// enter takes a place among the streams answering at once: false when every place is taken.
func (l *limits) enter() bool {
	select {
	case l.streams <- struct{}{}:
		return true
	default:
		return false
	}
}

// leave gives the place of a stream back.
func (l *limits) leave() { <-l.streams }

// body sets aside the memory for a body of a size in bytes and gives back what releases
// it. It takes what is there at once when the wait is none, and otherwise waits no longer
// than the wait; false says there was no memory.
func (l *limits) body(ctx context.Context, size int64) (release func(), ok bool) {
	var err error
	if l.wait <= 0 {
		if l.bodies.TryAcquire(size) {
			return func() { l.bodies.Release(size) }, true
		}
		return nil, false
	}
	ctx, cancel := context.WithTimeout(ctx, l.wait)
	defer cancel()
	if err = l.bodies.Acquire(ctx, size); err != nil {
		return nil, false
	}
	return func() { l.bodies.Release(size) }, true
}
