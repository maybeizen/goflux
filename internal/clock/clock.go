// Package clock provides an injectable time source and context-aware sleep
// primitive so rate limiters and retries can be tested deterministically.
package clock

import (
	"context"
	"time"
)

// Clock abstracts wall-clock reads and context-cancellable waits.
type Clock interface {
	Now() time.Time
	Sleep(ctx context.Context, d time.Duration) error
}

// Real implements Clock using the standard time package.
type Real struct{}

// Now returns the current local time.
func (Real) Now() time.Time {
	return time.Now()
}

// Sleep waits for duration d or until ctx is canceled. If d <= 0, it checks
// ctx.Err() and returns immediately without allocating a timer.
func (Real) Sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if d <= 0 {
		return nil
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
