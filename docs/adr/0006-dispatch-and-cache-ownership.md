# ADR 0006: Event Dispatch, Handler Concurrency, and Cache Ownership

- **Status:** Accepted (Phase 0 baseline)
- **Date:** 2026-12-12
- **Sources:** `docs/research/discordgo.md`, `docs/research/disgo-fluxergo.md`, `docs/research/fluxer-protocol.md`

## Context

DiscordGo's `event.go` holds `RLock` across synchronous handlers and mutates `onceHandlers` under `RLock`, while `state.go` returns live internal pointers mutated in place. DisGo's `DispatchEvent` spawns an unbounded `go func()` per async listener. GoFlux needs ergonomic DiscordGo-style handlers with race-free concurrency, bounded queues, and safe cache snapshots.

## Decision

1. **Typed event registration:**
   - Root `goflux.Client` (see ADR 0007) exposes `AddHandler` / `AddHandlerOnce` and top-level generic `goflux.AddHandler[E]` / `goflux.AddHandlerOnce[E]` helpers, returning an idempotent unsubscribe closure `func()`.
   - Handlers are copied/snapshotted under lock before invocation; **no lock is ever held while invoking user callbacks**.
2. **Bounded dispatch & ordering:**
   - Gateway reader enqueues decoded events onto a bounded dispatch queue (configurable capacity and explicit overflow policy — never silently drop without surfacing metrics/callbacks or applying backpressure).
   - Never spawn unbounded goroutines per event. Worker pool concurrency is bounded and joined cleanly on `Close`.
   - Documented panic recovery policy: handler panics are caught, logged via the configured `slog.Logger` (with redaction), and do not crash the Gateway reader or heartbeat loop.
   - Reentrant `Close`: calling `Session.Close` from inside an event handler must not deadlock (close signals shutdown asynchronously or detaches current worker join).
3. **Optional cache ownership & update-before-dispatch:**
   - Cache is opt-in / replaceable via `cache.Cache` interface and can be disabled entirely.
   - Ordering guarantee: when cache is enabled, the cache is updated **before** user event handlers are invoked for that event.
   - Snapshot safety: cache getters return value copies or immutable snapshots so callers never race with concurrent Gateway updates.
   - Cache locks are never held across I/O waits or user callbacks.
4. **No exactly-once claim:** Document clearly that at-least-once / best-effort delivery applies across reconnects and replays (especially for live-only non-replayed Fluxer events).

## Consequences

- Prevents deadlocks, data races, and goroutine leaks under `go test -race`.
- Preserves DiscordGo's simple callback ergonomics without reflection-heavy `eventhandlers.go` boilerplate.
