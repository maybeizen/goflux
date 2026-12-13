# ADR 0005: REST Execution, Rate Limiting, and Gateway v1 Lifecycle

- **Status:** Accepted (Phase 0 baseline)
- **Date:** 2026-12-12
- **Sources:** `docs/research/fluxer-protocol.md`, `docs/research/discordgo.md`, `docs/research/ecosystem.md`

## Context

Fluxer's REST rate limits use continuous-refill buckets with distinct `retry_after` vs `X-RateLimit-Reset-After` semantics, and Fluxer's Gateway v1 has critical behavioral differences from Discord v10 (no intents, replay-buffer pruning on heartbeat `seq`, `op: 9` always `false`, `1000`/`1001` immediate session destruction, 16 KiB client frame limit).

## Decision

1. **REST execution & rate limiting:**
   - Bound response body reads (configurable safe default cap) and request deadlines.
   - Bucket keys are scoped per `(origin, X-RateLimit-Bucket, major_param)` with bounded LRU eviction to prevent unbounded memory growth, plus a per-session global bucket (50 req/s default, dynamically updated on `X-RateLimit-Scope: global`).
   - Never hold mutexes while waiting for rate-limit windows; waits select on `ctx.Done()` and an injectable `clock.Clock` timer so cancellation is immediate and unit tests are deterministic.
   - On HTTP `429`, honor fractional body `retry_after` (time until 1 request is permitted) or fall back to integer `Retry-After` header; cap retries and never replay non-idempotent writes after uncertain transport errors unless explicitly opted in. Multipart retries require repeatable `io.ReadSeeker`/factory input.
2. **Gateway v1 state machine:**
   - Explicit states: `Idle`, `Connecting`, `Identifying`, `Resuming`, `Ready`, `Reconnecting`, `Closing`, `Closed`.
   - Preserve any existing query parameters on the discovered Gateway URL, setting `v=1` and `encoding=json`. Defer `compress=zstd-stream&stream=1` to Phase 4.
   - Enforce the 16,384-byte client frame cap before sending.
   - Single reader goroutine + serialized writer goroutine; heartbeat loop runs independently of user event handlers.
   - **Identify:** Send raw `token`, `properties`, and optional `ignored_events` / `flags` / `shard` / `presence`. Never send a Discord `intents` bitmask. Continue heartbeating while Identify is pending.
   - **Heartbeat `seq` pruning safety:** Only advance the acknowledged sequence sent in `op: 1` Heartbeat **after** the corresponding Dispatch has been handed off / processed per ADR 0006, because Fluxer prunes its server replay buffer up to the heartbeat `seq`.
   - **Resume & close codes:** Close with `4000` (not `1000`/`1001`) when intending to resume; close with `1000` only on intentional shutdown. Treat `4004`, `4010`, `4011`, `4012` as fatal; treat `op: 9` (always `d: false`) as fresh Identify on the open socket; treat `op: 7` / `4000` / `4009` as reconnect + Resume within the 60s window with jittered exponential backoff; handle `op: 12` Gateway Error without tearing down the session.

## Consequences

- Eliminates DiscordGo's lock-held sleeps, uncancellable 429 waits, and broken Discord v10 Gateway assumptions.
- Fully testable offline with fake clocks and fake HTTP/WebSocket transports.
