# ADR 0007: High-Level `goflux.Client` Naming, Typed Event Registry, and Bounded Dispatcher

- **Status:** Accepted (Phase 2B)
- **Date:** 2026-12-13
- **Supersedes (naming only):** Planned root `Session` facade naming in ADR 0001 and ADR 0006

## Context

Early planning documents inherited DiscordGo's `Session` name for the root high-level SDK facade. However, Fluxer's Gateway protocol already uses "session" for protocol-level Gateway sessions (`session_id`, `INVALID_SESSION`, session resumption). Naming the high-level GoFlux facade `Client` eliminates ambiguity between the user-facing SDK object and the underlying Gateway protocol session while keeping GoFlux's own clear identity.

## Decision

1. **Primary public abstraction:** Name the root high-level SDK type **`goflux.Client`** constructed via **`goflux.New(token, opts...)`**, NOT `goflux.Session`. Do not add a `goflux.Session` alias.
2. **Protocol terminology preserved:** Retain "Gateway session", `SessionID`, `SessionSnapshot`, and session resumption inside `gateway/` and protocol models where they refer to Fluxer's wire protocol.
3. **Acyclic package composition:**
   - `model/` remains a zero-dependency leaf.
   - `events/` depends only on `model/` (and stdlib) — never on `gateway/`, `rest/`, or root `goflux`.
   - Root `goflux` composes `discovery`, `rest.Client`, `gateway.Client`, `events.Registry`, and `events.Dispatcher`.
4. **Event registration & execution model:**
   - Support DiscordGo-style `client.AddHandler(fn)` / `client.AddHandlerOnce(fn)` (validating function signatures once at registration time, never per-event reflection) AND compile-time typed top-level generic helpers `goflux.AddHandler[E](client, fn)` / `goflux.AddHandlerOnce[E](client, fn)`. Both delegate to the single `events.Dispatcher`.
   - Removal closures returned by registration are idempotent and safe to call concurrently or from inside a running handler.
   - One-time handlers use an atomic compare-and-swap guard so concurrent matching events invoke them at most once.
   - Handlers are snapshotted under lock before invocation — no lock is ever held while executing user callbacks.
   - Bounded dispatch queue + configurable bounded worker pool (default 1 worker for strict Gateway arrival ordering; configurable >1 for concurrent handler execution), explicit backpressure policy (`BackpressureBlock` default or `BackpressureDropNewest` with overflow error reporting), and panic recovery enabled by default.
   - Local lifecycle notifications (`Connected`, `Disconnected`, `Reconnecting`, `SessionInvalidated`, `ClientClosed`, `TerminalError`) are explicitly typed as local client events distinct from Fluxer Gateway dispatches (`READY`, `RESUMED`, `MESSAGE_CREATE`, etc.).

## Consequences

- Gives GoFlux an idiomatic, unambiguous public API (`goflux.Client`, `rest.Client`, `gateway.Client`).
- Keeps `rest/`, `gateway/`, and `events/` independently usable with zero circular dependencies.
