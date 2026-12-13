package ratelimit_test

import (
	"context"
	"errors"
	"math"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/maybeizen/goflux/internal/ratelimit"
	"github.com/maybeizen/goflux/internal/testkit"
)

func TestLimiterDefaultsAndRouteBucketAssociation(t *testing.T) {
	// Default constructor uses real clock and default max buckets without panicking.
	def := ratelimit.New(ratelimit.Config{})
	if err := def.Wait(context.Background(), "GET /users/@me", ""); err != nil {
		t.Fatalf("default Wait error: %v", err)
	}

	clk := testkit.NewFakeClock(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
	lim := ratelimit.New(ratelimit.Config{Clock: clk})

	// Route A receives bucket "b1" with remaining=0 and reset-after=2.5s.
	h := http.Header{}
	h.Set("X-RateLimit-Bucket", "b1")
	h.Set("X-RateLimit-Remaining", "0")
	h.Set("X-RateLimit-Reset-After", "2.5")
	if d := lim.Update("POST /channels/{channel_id}/messages", "100", http.StatusOK, h, nil, false); d != 0 {
		t.Fatalf("non-429 delay = %v, want 0", d)
	}

	// Same route template on a DIFFERENT major resource ("200") must NOT be
	// blocked by channel 100's exhausted bucket, and updating channel 200 must
	// NOT clear or bypass channel 100's active rate limit.
	if err := lim.Wait(context.Background(), "POST /channels/{channel_id}/messages", "200"); err != nil {
		t.Fatalf("unrelated major resource blocked: %v", err)
	}
	h200 := http.Header{}
	h200.Set("X-RateLimit-Bucket", "b1")
	h200.Set("X-RateLimit-Remaining", "5")
	h200.Set("X-RateLimit-Reset-After", "2.5")
	lim.Update("POST /channels/{channel_id}/messages", "200", http.StatusOK, h200, nil, false)

	// Route B on channel 100 learns the same bucket "b1".
	h2 := http.Header{}
	h2.Set("X-RateLimit-Bucket", "b1")
	h2.Set("X-RateLimit-Remaining", "0")
	h2.Set("X-RateLimit-Reset-After", "2.5")
	lim.Update("GET /channels/{channel_id}", "100", http.StatusOK, h2, nil, false)

	// Channel 100 MUST still wait 2.5s even after channel 200 updated "b1".
	done := make(chan error, 1)
	go func() {
		done <- lim.Wait(context.Background(), "POST /channels/{channel_id}/messages", "100")
	}()

	gotWait := <-clk.WaitNotifications()
	if gotWait != 2500*time.Millisecond {
		t.Fatalf("wait = %v, want 2.5s", gotWait)
	}
	clk.Advance(2500 * time.Millisecond)
	if err := <-done; err != nil {
		t.Fatalf("Wait after advance error: %v", err)
	}
}

func TestLimiterConcurrentReservationAndCancellation(t *testing.T) {
	clk := testkit.NewFakeClock(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
	lim := ratelimit.New(ratelimit.Config{Clock: clk})

	h := http.Header{}
	h.Set("X-RateLimit-Bucket", "send")
	h.Set("X-RateLimit-Remaining", "1")
	h.Set("X-RateLimit-Reset-After", "1.0")
	lim.Update("POST /channels/1/messages", "1", http.StatusOK, h, nil, false)

	// First caller consumes remaining=1 immediately.
	if err := lim.Wait(context.Background(), "POST /channels/1/messages", "1"); err != nil {
		t.Fatalf("first Wait error: %v", err)
	}

	// Second caller blocks and is canceled before window elapses.
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- lim.Wait(ctx, "POST /channels/1/messages", "1")
	}()

	<-clk.WaitNotifications()
	cancel()
	if err := <-errCh; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Wait = %v, want context.Canceled", err)
	}

	// Pre-canceled context returns immediately.
	if err := lim.Wait(ctx, "POST /channels/1/messages", "1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("pre-canceled Wait = %v, want context.Canceled", err)
	}
}

func TestLimiter429GlobalAndRetryAfterPrecedence(t *testing.T) {
	clk := testkit.NewFakeClock(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
	lim := ratelimit.New(ratelimit.Config{Clock: clk})

	// 1. Fractional body retry_after takes precedence over integer Retry-After.
	frac := 0.25
	h1 := http.Header{}
	h1.Set("Retry-After", "5")
	d1 := lim.Update("POST /channels/9/messages", "9", http.StatusTooManyRequests, h1, &frac, false)
	if d1 != 250*time.Millisecond {
		t.Fatalf("d1 = %v, want 250ms", d1)
	}

	// Waiting on that route blocks for 250ms (stored under fallback route key).
	done := make(chan error, 1)
	go func() {
		done <- lim.Wait(context.Background(), "POST /channels/9/messages", "9")
	}()
	if w := <-clk.WaitNotifications(); w != 250*time.Millisecond {
		t.Fatalf("route 429 wait = %v, want 250ms", w)
	}
	clk.Advance(250 * time.Millisecond)
	if err := <-done; err != nil {
		t.Fatalf("Wait after route 429: %v", err)
	}

	// 2. Fallback to Retry-After header when body retry_after is nil/invalid.
	nan := math.NaN()
	h2 := http.Header{}
	h2.Set("Retry-After", "2")
	h2.Set("X-RateLimit-Scope", "global")
	d2 := lim.Update("GET /users/@me", "", http.StatusTooManyRequests, h2, &nan, false)
	if d2 != 2*time.Second {
		t.Fatalf("d2 = %v, want 2s", d2)
	}

	// Global limit blocks unrelated routes too.
	doneGlobal := make(chan error, 1)
	go func() {
		doneGlobal <- lim.Wait(context.Background(), "GET /channels/777", "777")
	}()
	if w := <-clk.WaitNotifications(); w != 2*time.Second {
		t.Fatalf("global wait = %v, want 2s", w)
	}
	clk.Advance(2 * time.Second)
	if err := <-doneGlobal; err != nil {
		t.Fatalf("Wait after global 429: %v", err)
	}

	// 3. Fallback to X-RateLimit-Reset-After header.
	h3 := http.Header{}
	h3.Set("X-RateLimit-Reset-After", "0.5")
	if d3 := lim.Update("GET /users/@me", "", http.StatusTooManyRequests, h3, nil, false); d3 != 500*time.Millisecond {
		t.Fatalf("d3 = %v, want 500ms", d3)
	}

	// 4. Fallback to DefaultFallbackRetryAfter when no headers/body delay present.
	if d4 := lim.Update("GET /users/@me", "", http.StatusTooManyRequests, http.Header{}, nil, true); d4 != ratelimit.DefaultFallbackRetryAfter {
		t.Fatalf("d4 = %v, want %v", d4, ratelimit.DefaultFallbackRetryAfter)
	}

	// 5. Huge retry_after caps safely at MaxInt64 duration.
	huge := 1e30
	if d5 := lim.Update("GET /users/@me", "", http.StatusTooManyRequests, http.Header{}, &huge, false); d5 != time.Duration(math.MaxInt64) {
		t.Fatalf("d5 = %v, want MaxInt64", d5)
	}
}

func TestLimiterInvalidHeadersAndBoundedEviction(t *testing.T) {
	clk := testkit.NewFakeClock(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
	lim := ratelimit.New(ratelimit.Config{Clock: clk, MaxBuckets: 2})

	// Missing or invalid headers are ignored gracefully.
	lim.Update("GET /a", "1", http.StatusOK, http.Header{}, nil, false)
	bad := http.Header{}
	bad.Set("X-RateLimit-Remaining", "-5")
	bad.Set("X-RateLimit-Reset-After", "not-a-number")
	lim.Update("GET /a", "1", http.StatusOK, bad, nil, false)
	if lim.BucketCount() != 0 {
		t.Fatalf("BucketCount = %d, want 0 for invalid headers", lim.BucketCount())
	}

	// Reset-After without Remaining still records reset window cleanly.
	resetOnly := http.Header{}
	resetOnly.Set("X-RateLimit-Reset-After", "1.0")
	lim.Update("GET /reset-only", "0", http.StatusOK, resetOnly, nil, false)
	if lim.BucketCount() != 1 {
		t.Fatalf("BucketCount = %d, want 1 for reset-only header", lim.BucketCount())
	}

	// Insert 3 distinct buckets into MaxBuckets=2 -> oldest is evicted.
	for i := 1; i <= 3; i++ {
		clk.Advance(time.Second)
		h := http.Header{}
		h.Set("X-RateLimit-Bucket", "b"+strconv.Itoa(i))
		h.Set("X-RateLimit-Remaining", "5")
		h.Set("X-RateLimit-Reset-After", "10")
		lim.Update("GET /r"+strconv.Itoa(i), strconv.Itoa(i), http.StatusOK, h, nil, false)
	}
	if lim.BucketCount() != 2 {
		t.Fatalf("BucketCount = %d, want 2 after eviction", lim.BucketCount())
	}

	// Existing routeToKey reuse when subsequent response omits X-RateLimit-Bucket.
	hReuse := http.Header{}
	hReuse.Set("X-RateLimit-Remaining", "4")
	hReuse.Set("X-RateLimit-Reset-After", "10")
	lim.Update("GET /r3", "3", http.StatusOK, hReuse, nil, false)
	if lim.BucketCount() != 2 {
		t.Fatalf("BucketCount = %d, want 2 after reuse", lim.BucketCount())
	}
}
