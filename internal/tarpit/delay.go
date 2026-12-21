// SPDX-License-Identifier: MIT

// Package tarpit holds a client on its answers: a pause before the headers and a body
// given in parts, each pause drawn from the seed of the response and scaled.
package tarpit

import (
	"context"
	"time"
)

// Delay waits for as long as asked, and reports the end of the context in place of
// waiting out the rest.
func Delay(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
