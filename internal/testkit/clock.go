// Package testkit provides deterministic offline test helpers (fake clocks,
// fault injectors, and synchronization primitives). It is excluded from shipped
// SDK production coverage and never imported by production packages.
package testkit

import (
	"context"
	"sync"
	"time"
)

type waiter struct {
	deadline time.Time
	ch       chan struct{}
}

// FakeClock is a concurrency-safe deterministic clock for unit tests.
type FakeClock struct {
	mu      sync.Mutex
	now     time.Time
	waiters []*waiter
	onWait  chan time.Duration
}

// NewFakeClock creates a FakeClock starting at start.
func NewFakeClock(start time.Time) *FakeClock {
	return &FakeClock{
		now:    start,
		onWait: make(chan time.Duration, 64),
	}
}

// Now returns the fake clock's current time.
func (f *FakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// WaitNotifications returns a channel that receives each positive duration
// requested via Sleep, allowing deterministic barrier synchronization.
func (f *FakeClock) WaitNotifications() <-chan time.Duration {
	return f.onWait
}

// Advance moves the clock forward by d and wakes any waiters whose deadlines
// have been reached.
func (f *FakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	f.now = f.now.Add(d)
	now := f.now
	remaining := f.waiters[:0]
	for _, w := range f.waiters {
		if !w.deadline.After(now) {
			close(w.ch)
			continue
		}
		remaining = append(remaining, w)
	}
	f.waiters = remaining
	f.mu.Unlock()
}

// Sleep blocks until FakeClock is advanced by at least d or ctx is canceled.
func (f *FakeClock) Sleep(ctx context.Context, d time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if d <= 0 {
		return nil
	}

	w := &waiter{ch: make(chan struct{})}
	f.mu.Lock()
	w.deadline = f.now.Add(d)
	f.waiters = append(f.waiters, w)
	f.mu.Unlock()

	select {
	case f.onWait <- d:
	default:
	}

	select {
	case <-w.ch:
		return nil
	case <-ctx.Done():
		f.mu.Lock()
		for i, cur := range f.waiters {
			if cur == w {
				f.waiters = append(f.waiters[:i], f.waiters[i+1:]...)
				break
			}
		}
		f.mu.Unlock()
		return ctx.Err()
	}
}
