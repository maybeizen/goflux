// Package ratelimit implements a per-client, race-safe Fluxer REST rate-limit
// coordinator honoring route/major-resource buckets, global limits, fractional
// 429 retry delays, bounded bucket retention, and context cancellation.
//
// No locks are held across sleeps or I/O waits.
package ratelimit

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/maybeizen/goflux/internal/clock"
)

const (
	// DefaultMaxBuckets bounds the number of retained route buckets per client.
	DefaultMaxBuckets = 1024

	// DefaultFallbackRetryAfter is used only when a 429 response omits all
	// documented retry-delay fields and headers.
	DefaultFallbackRetryAfter = time.Second
)

// Config configures a per-client Limiter.
type Config struct {
	// Clock supplies current time and context-aware sleeps. Defaults to
	// clock.Real when nil.
	Clock clock.Clock

	// MaxBuckets bounds the retained bucket map size. Defaults to
	// DefaultMaxBuckets when <= 0.
	MaxBuckets int
}

type bucket struct {
	key        string
	remaining  int
	resetAt    time.Time
	lastAccess time.Time
}

// Limiter coordinates REST request pacing for a single Fluxer client instance.
type Limiter struct {
	clk        clock.Clock
	maxBuckets int

	mu              sync.Mutex
	globalReset     time.Time
	routeToBucketID map[string]string
	buckets         map[string]*bucket
}

// New creates a new isolated Limiter.
func New(cfg Config) *Limiter {
	clk := cfg.Clock
	if clk == nil {
		clk = clock.Real{}
	}
	maxBuckets := cfg.MaxBuckets
	if maxBuckets <= 0 {
		maxBuckets = DefaultMaxBuckets
	}
	return &Limiter{
		clk:             clk,
		maxBuckets:      maxBuckets,
		routeToBucketID: make(map[string]string),
		buckets:         make(map[string]*bucket),
	}
}

// Wait blocks until the global limit and the bucket associated with
// (routeKey, majorParam) permit sending one request, or until ctx is canceled.
// Wait never holds internal locks while sleeping.
func (l *Limiter) Wait(ctx context.Context, routeKey, majorParam string) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		l.mu.Lock()
		now := l.clk.Now()
		var wait time.Duration

		if now.Before(l.globalReset) {
			wait = l.globalReset.Sub(now)
		}

		b := l.lookupBucketLocked(routeKey, majorParam)
		if b != nil {
			b.lastAccess = now
			if !now.Before(b.resetAt) {
				// Window elapsed; allow a probe request until fresh headers arrive.
				if b.remaining <= 0 {
					b.remaining = 1
				}
			} else if b.remaining <= 0 {
				if bw := b.resetAt.Sub(now); bw > wait {
					wait = bw
				}
			}
		}

		if wait <= 0 {
			if b != nil && b.remaining > 0 {
				b.remaining--
			}
			l.mu.Unlock()
			return nil
		}
		l.mu.Unlock()

		if err := l.clk.Sleep(ctx, wait); err != nil {
			return err
		}
	}
}

// Update records rate-limit metadata from an HTTP response. When statusCode is
// 429, Update returns the computed retry delay honoring Fluxer's fractional
// body retry_after before falling back to Retry-After and
// X-RateLimit-Reset-After headers.
func (l *Limiter) Update(
	routeKey, majorParam string,
	statusCode int,
	headers http.Header,
	bodyRetryAfter *float64,
	bodyGlobal bool,
) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.clk.Now()
	bucketID := strings.TrimSpace(headers.Get("X-RateLimit-Bucket"))
	scope := strings.TrimSpace(headers.Get("X-RateLimit-Scope"))
	isGlobal := bodyGlobal ||
		strings.EqualFold(strings.TrimSpace(headers.Get("X-RateLimit-Global")), "true") ||
		strings.EqualFold(scope, "global")

	var bucketKey string
	if bucketID != "" {
		l.routeToBucketID[routeKey] = bucketID
		bucketKey = bucketID + ":" + majorParam
	} else if existingID, ok := l.routeToBucketID[routeKey]; ok {
		bucketKey = existingID + ":" + majorParam
	} else {
		bucketKey = "route:" + routeKey + ":" + majorParam
	}

	if statusCode == http.StatusTooManyRequests {
		delay := computeRetryDelay(headers, bodyRetryAfter)
		resetAt := now.Add(delay)
		if isGlobal {
			if resetAt.After(l.globalReset) {
				l.globalReset = resetAt
			}
		} else {
			b := l.getOrCreateBucketLocked(bucketKey, now)
			b.remaining = 0
			if resetAt.After(b.resetAt) {
				b.resetAt = resetAt
			}
		}
		return delay
	}

	remStr := strings.TrimSpace(headers.Get("X-RateLimit-Remaining"))
	resetAfterStr := strings.TrimSpace(headers.Get("X-RateLimit-Reset-After"))
	if remStr == "" && resetAfterStr == "" {
		return 0
	}

	rem, remOK := parseNonNegativeInt(remStr)
	resetAfter, resetOK := parsePositiveSeconds(resetAfterStr)
	if !remOK && !resetOK {
		return 0
	}

	b := l.getOrCreateBucketLocked(bucketKey, now)
	if remOK {
		b.remaining = rem
	}
	if resetOK {
		b.resetAt = now.Add(resetAfter)
	}
	return 0
}

// BucketCount returns the number of currently tracked buckets (useful for
// observability and bounded-retention tests).
func (l *Limiter) BucketCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.buckets)
}

func (l *Limiter) lookupBucketLocked(routeKey, majorParam string) *bucket {
	if bucketID, ok := l.routeToBucketID[routeKey]; ok {
		if b, exists := l.buckets[bucketID+":"+majorParam]; exists {
			return b
		}
	}
	if b, exists := l.buckets["route:"+routeKey+":"+majorParam]; exists {
		return b
	}
	return nil
}

func (l *Limiter) getOrCreateBucketLocked(key string, now time.Time) *bucket {
	if b, ok := l.buckets[key]; ok {
		b.lastAccess = now
		return b
	}
	if len(l.buckets) >= l.maxBuckets {
		l.evictOldestLocked()
	}
	b := &bucket{
		key:        key,
		remaining:  1,
		lastAccess: now,
	}
	l.buckets[key] = b
	return b
}

func (l *Limiter) evictOldestLocked() {
	var oldestKey string
	var oldestTime time.Time
	first := true
	for k, b := range l.buckets {
		if first || b.lastAccess.Before(oldestTime) {
			oldestKey = k
			oldestTime = b.lastAccess
			first = false
		}
	}
	delete(l.buckets, oldestKey)
}

func computeRetryDelay(headers http.Header, bodyRetryAfter *float64) time.Duration {
	if bodyRetryAfter != nil {
		if d, ok := secondsToDuration(*bodyRetryAfter); ok {
			return d
		}
	}
	if d, ok := parsePositiveSeconds(headers.Get("Retry-After")); ok {
		return d
	}
	if d, ok := parsePositiveSeconds(headers.Get("X-RateLimit-Reset-After")); ok {
		return d
	}
	return DefaultFallbackRetryAfter
}

func parseNonNegativeInt(raw string) (int, bool) {
	if raw == "" {
		return 0, false
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		return 0, false
	}
	return v, true
}

func parsePositiveSeconds(raw string) (time.Duration, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return 0, false
	}
	sec, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, false
	}
	return secondsToDuration(sec)
}

func secondsToDuration(sec float64) (time.Duration, bool) {
	if math.IsNaN(sec) || math.IsInf(sec, 0) || sec <= 0 {
		return 0, false
	}
	ns := sec * float64(time.Second)
	if ns > float64(math.MaxInt64) {
		return time.Duration(math.MaxInt64), true
	}
	return time.Duration(math.Ceil(ns)), true
}
