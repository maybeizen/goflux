# GoFlux Gateway Architecture & Protocol Guide

The `gateway` package implements a standalone, concurrency-safe Fluxer Gateway v1 WebSocket client without requiring a high-level bot session facade or caching layer.

## Protocol Verification & Fluxer Differences

Verified against `https://docs.fluxer.com/gateway/` and `fluxerapp/fluxer` (`fluxer-gateway@2026.1213.3448`, `2026-12-12`):

- **Protocol version & query parameters:** `v=1` (required; non-`1` closes with `4012`), `encoding=json`, optional `compress=zstd-stream&stream=1`. Existing query parameters on discovered Gateway URLs are preserved.
- **Bot authentication:** `OpcodeIdentify` (`op: 2`) sends the raw bot token (without the `Bot ` prefix) and `properties`. Fluxer has **no Discord-style intents bitmask**; event filtering uses `ignored_events` (max 256) and `flags`.
- **Client frame cap:** `16,384` bytes (enforced before sending on both uncompressed and compressed paths).
- **Heartbeat & sequence pruning:** Heartbeat (`op: 1`) carries the last **processed** dispatch sequence (`s`) or `null`. Because Fluxer prunes its server replay buffer up to the sequence acknowledged in Heartbeat, GoFlux advances the acknowledged sequence **only after** `DispatchHandler` returns.
- **Invalid Session (`op: 9`):** Fluxer always sends `d: false` and keeps the WebSocket open; GoFlux clears session state and sends a fresh `OpcodeIdentify` on the open socket.
- **Close codes:** Closing with `1000`/`1001` destroys the session immediately on Fluxer. GoFlux closes with `4000` when initiating a recoverable reconnect (preserving the 60s Resume window) and `1000` on intentional `Close()`. Fatal codes (`4001`, `4002`, `4004`, `4010`, `4011`, `4012`) stop reconnecting immediately.
- **Continuous `zstd-stream` compression:** Optional (`gateway.WithCompression(true)`). Uses one persistent connection-scoped `ZstdStreamCodec` (`github.com/klauspost/compress/zstd`) reset on every reconnect, transparently reassembling fragmented binary WebSocket frames while enforcing `MaxDecompressedBytes` (default 16 MiB) against decompression bombs.

## Concurrency & Ownership Model

1. **Supervisor goroutine (1 per open client):** Exclusively owns dialing, connection generation increments, reading frames, teardown, and exponential reconnect backoff. No concurrent reconnect workers can exist.
2. **Heartbeat goroutine (1 per active connection):** Sleeps via injectable `Clock`, detects missed ACKs (`ErrHeartbeatTimeout`), and is always joined before the connection and codec are closed.
3. **Dispatch worker (1 per open client):** Reads immutable `DispatchEvent` values from a bounded queue (`DefaultDispatchQueueSize = 256`), invokes `DispatchHandler` in order with panic recovery, and advances the acknowledged sequence afterward. Slow consumers apply backpressure without blocking heartbeat ACKs.
4. **Serialized writes:** Outgoing commands (`Identify`, `Resume`, `Heartbeat`, `SendCommand`) are serialized through a per-client write mutex and `CoderDialer`'s per-connection write mutex.
5. **Graceful shutdown:** `Close()` is idempotent, cancels reconnect backoff, closes the active socket with `1000`, and joins all background goroutines. Do not call `Close()` synchronously inside `DispatchHandler`.

## Dependencies

- `github.com/coder/websocket@v1.8.16` (ISC, 0 transitive deps) — hidden behind `gateway.Dialer` / `gateway.Conn`.
- `github.com/klauspost/compress@v1.20.5` (BSD-3-Clause, 0 transitive deps) — continuous `zstd-stream` codec.
