# ADR 0001: Module Layout, Package Boundaries, and Public API Facade

- **Status:** Accepted (Phase 0 baseline)
- **Date:** 2026-12-12
- **Sources:** `GOAL.md`, `docs/research/discordgo.md`, `docs/research/disgo-fluxergo.md`

## Context

GoFlux aims to combine the low-ceremony developer ergonomics of DiscordGo (`New` -> register handler -> `Open` -> `Close`) with the modular, acyclic, dependency-injected architecture of DisGo, while speaking Fluxer's native multi-instance protocol.

No canonical remote repository URL or GitHub owner has been configured yet for this local bootstrap.

## Decision

1. **Single Go module (initially):** Use a single root `go.mod`. Optional heavy adapters (such as a future LiveKit voice adapter in Phase 5) will be evaluated for a separate submodule when implemented so core consumers never pull ~100+ transitive dependencies.
2. **Temporary local module path:** Use `example.com/goflux` for local bootstrap only. **Blocker:** Must be replaced consistently with the owner-confirmed canonical path (e.g. `github.com/<owner>/goflux`) before any remote push or publication.
3. **Acyclic package hierarchy (create packages only when implemented):**
   - `model/` — leaf package (Snowflakes, optional/nullable patch types, wire models, string error codes, enums). Zero dependencies on other GoFlux packages.
   - `discovery/` — instance `/.well-known/fluxer` resolution, URL validation, capability/limit metadata.
   - `rest/` — resource-split HTTP client, rate limiting, multipart uploads, typed API errors.
   - `gateway/` — Gateway v1 WebSocket state machine, heartbeat, Identify/Resume, opcodes.
   - `events/` — typed dispatch envelopes and event registry.
   - `cache/` — optional cache interface and race-safe memory cache.
   - `sharding/`, `webhook/`, `oauth2/`, `voice/`, `commands/` — added only in their respective roadmap phases.
   - Root `goflux` package — ergonomic `Client` facade (see ADR 0007) composing `discovery`, `rest`, `gateway`, `events`, and optional `cache` via functional options.
   - `internal/` (`clock`, `ratelimit`, `retry`, `transport`, `testkit`) — private implementation and deterministic offline test harnesses.
   - `tools/` (`covercheck`) — repository quality gates (excluded from shipped SDK coverage scope, separately unit-tested).
4. **No global mutable state:** All configuration, tokens, endpoints, HTTP clients, rate limiters, caches, and loggers are per-instance. `New` performs validation only and never dials or starts goroutines. `Open(ctx)` connects; `Close(ctx)` is idempotent.
5. **Context-first API:** Every I/O method accepts `context.Context` as its first parameter and returns explicit errors.

## Consequences

- Prevents circular imports and eliminates DiscordGo's package-level global variables (`APIVersion`, `EndpointAPI`, `Logger`, `Marshal`/`Unmarshal`).
- Keeps the root package approachable while allowing REST-only bots to import `rest/` and `discovery/` without pulling in WebSocket or cache layers.
- Temporary `example.com/goflux` path prevents accidental publication until the owner confirms the canonical module path.
