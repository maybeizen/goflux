package clock_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/maybeizen/goflux/internal/clock"
)

func TestRealClock(t *testing.T) {
	c := clock.Real{}
	if c.Now().IsZero() {
		t.Fatal("Real.Now() returned zero time")
	}

	// Non-positive duration returns immediately.
	if err := c.Sleep(context.Background(), 0); err != nil {
		t.Fatalf("Sleep(0) = %v, want nil", err)
	}

	// Already-canceled context returns context.Canceled immediately.
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.Sleep(canceled, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("Sleep(canceled) = %v, want context.Canceled", err)
	}

	// Timer firing path (1ns completes immediately without arbitrary sleep).
	if err := c.Sleep(context.Background(), time.Nanosecond); err != nil {
		t.Fatalf("Sleep(1ns) = %v, want nil", err)
	}

	// Cancellation while waiting on an active timer.
	ctx, cancelLater := context.WithCancel(context.Background())
	go cancelLater()
	if err := c.Sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("Sleep(active cancel) = %v, want context.Canceled", err)
	}
}
