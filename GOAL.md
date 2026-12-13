# GoFlux — project goals and technical direction

> A Go-native, DiscordGo-inspired SDK for building reliable Fluxer bots, on the hosted service or self-hosted instances.

Status: proposed architecture / pre-alpha. Research baseline: 2026-12-12. Project owner: Briar.

## 1. Mission

Build an independent, open-source Go SDK that gives developers the practical breadth and approachable API of **DiscordGo (`github.com/bwmarrin/discordgo`)**, with the modularity and dependency injection of DisGo. GoFlux must speak Fluxer's actual protocol, not pretend Fluxer is Discord with a different hostname. A simple bot should require one import, a token, an event handler and a connection; advanced users should be able to use individual services or replace their transports without forking the SDK.

Project name: **GoFlux** (`goflux` package and repository). The name combines Go and Fluxer. The project name is selected by the owner; check GitHub, pkg.go.dev and Fluxer's trademark policy before publishing, particularly for confusion with similarly named SDKs such as FluxerGo and Gofluxer. Do not imply official endorsement. Canonical module path is `github.com/<owner>/goflux` until the actual owner/remote is confirmed. Do not publish a placeholder path.

### Priorities (in order)

1. Correctness against documented Fluxer bot behavior, including self-hosted differences.
2. Safe, predictable lifecycle, HTTP rate limiting and concurrent Gateway operation.
3. Familiar DiscordGo-style developer experience, idiomatic Go, explicit errors and context cancellation.
4. Modular, independently testable packages, minimal mandatory dependencies, configurable defaults.
5. Broad coverage of supported bot-facing API operations, events and capabilities; transparent coverage reports, not inflated parity claims.
6. Long-term maintainability: documentation, examples, reproducibility, security, provenance, tests and stable public contracts.

Non-goals: user-account automation/self-bots; evasion of rate limits or permissions; a full Fluxer desktop client; admin/billing/private-account APIs in the bot SDK; pretending every Discord feature exists on Fluxer; maintaining two unrelated public APIs. A separate, opt-in OAuth2 client is acceptable when the documented scopes require it. No mandatory framework, database, telemetry, code generation at consumer build time, or external service for the core SDK.

## 2. Research baseline and decisions

These findings are from public documentation and repository pages reviewed on the baseline date. They are not an exhaustive code audit or a live protocol test. At bootstrap, pin upstream revisions, inspect the actual implementations, record evidence and validate all wire contracts against a versioned Fluxer instance before adapting code. Revalidate before each feature; older SDKs and historical documentation may describe a different server generation.

| Source | Observed design | Adopt / avoid |
| --- | --- | --- |
| [DiscordGo](https://github.com/bwmarrin/discordgo), [Go API](https://pkg.go.dev/github.com/bwmarrin/discordgo) | BSD-3-Clause; root package organizes session construction, endpoints, REST, rate limits, events/handlers, state and WebSocket/voice code. Simple constructor and callback-oriented usage. | **Primary port source.** Trace `discord.go`, `structs.go`, `restapi.go`, `endpoints.go`, `ratelimit.go`, `wsapi.go`, `event.go`, `eventhandlers.go`, `events.go`, `state.go` and associated tests/examples. Preserve ergonomics and adapt small, audited pieces; split giant files along resource boundaries; replace Discord-only wire assumptions. |
| [DisGo](https://github.com/disgoorg/disgo), [wiki](https://disgo.dev/docs/disgo/) | Apache-2.0; separate bot, cache, gateway, events, REST, sharding, voice, webhook, OAuth2 and handler packages; configuration-oriented client. | Secondary architectural reference: functional options, composable services, narrow interfaces, pluggable cache/listeners, shard manager. Do not make it the main port or runtime dependency. |
| [FluxerGo](https://github.com/fluxergo/fluxergo) | Apache-2.0; README describes a work-in-progress DisGo port, with gateway, REST, models, cache and voice directories. Public repository showed a small history and no releases on the inspected page. | Audit its differences from DisGo to discover earlier Fluxer-specific adaptations and gaps. Treat as historical reference, not a correctness oracle. Owner reports it abandoned; permanent abandonment is not independently established. |
| [Fluxer.js](https://github.com/fluxerjs/core), [docs](https://fluxer.js.org/) | Apache-2.0; event-based bot client, REST, cache, self-host discovery, voice and sharding; documents one client per instance and no Discord-style intents. | Strong Fluxer behavior reference: connection/discovery, cache policy, prefix commands, capability handling, instance-local clients and voice. Cross-check each finding with official docs. |
| [Fluxer.py](https://github.com/Fluxer-py/fluxer.py) | MIT; async REST/Gateway, typed models, rate limiting, error handling and separate bot/command framework. | Keep optional convenience framework distinct from low-level client. Inspect tests and reconnect/error handling. |
| [Fluxer.ts](https://github.com/zeroxs/fluxer.ts) | MIT; lightweight wrapper with OpenAPI-generated types. Its README includes Discord-like intent helpers, conflicting with newer Fluxer.js guidance. | Use schema generation and route inventory as inspiration; never treat its constants or intent claims as authoritative. |
| [Gofluxer](https://github.com/go-fluxer/gofluxer), [awesome-fluxer](https://github.com/awesome-fluxer/awesome-fluxer/) | Other Go libraries exist; community index also lists Flo and cross-platform Lightning. | Compare API usability and maintenance status at pinned commits. Do not claim GoFlux is the only Go SDK. |

### Source hierarchy and license policy

The official [HTTP API](https://docs.fluxer.com/http-api/), [Gateway](https://docs.fluxer.com/gateway/overview/) and the target instance's OpenAPI 3.1 document define the contract. Use the official [server source](https://github.com/fluxerapp/fluxer) for behavioral clarification, and controlled tests to reconcile discrepancies. SDK sources are secondary evidence. Track ambiguity as an issue, not an invented API. For hosted and self-hosted versions, record which behavior was observed where.

Proposed project license: Apache-2.0 for original GoFlux work, subject to owner approval before publication. Preserve DiscordGo's BSD-3-Clause text, attribution and conditions for any adapted code; preserve Apache-2.0 licenses, copyright, notices (where applicable) and mark modifications for any DisGo/FluxerGo/Fluxer.js derivatives. Preserve MIT notices if code from MIT projects is reused. Keep `THIRD_PARTY_NOTICES.md`, `licenses/`, and `docs/research/provenance.md` with source URL, revision, files, scope of adaptation and license. Fluxer's server is AGPL-3.0-or-later: use it as a protocol reference and independently implement compatible behavior; do not copy server implementation into a permissive SDK. Check applicable terms for schema snapshots/code generation as well. No bulk imports without provenance, no replacing upstream authorship, and no copying from repositories without compatible permission. Ask the owner before any license change.

## 3. Fluxer protocol: verified starting points

| Area | Design constraint / research task |
| --- | --- |
| Instance discovery | Resolve `/.well-known/fluxer` on the selected instance, use `endpoints.api_public` for bots and discover Gateway/media/CDN/invite endpoints and instance limits. Support documented path prefixes, explicit URL overrides, and isolated per-instance state. Do not derive everything from a hard-coded Discord or Fluxer hostname. Verify hosted default in current official docs. |
| REST | Resources are beneath `/v1` relative to discovered API base; each instance exposes `/v1/openapi.json` relative to that base. Bot REST auth uses `Authorization: Bot <token>`; Gateway uses the unprefixed token. Error codes are strings, with optional validation details and additional fields. Do not import Discord numeric error enums. |
| Rate limits | Parse documented bucket, scope, remaining, reset and global headers; handle 429 body `retry_after` (may be fractional seconds) and `Retry-After` header (rounded integer seconds). Honor route, operation, webhook and global limits and cancellation. Retry only when safe; never bypass limits. |
| Gateway | WebSocket JSON protocol version **1**, Hello then heartbeat and Identify; save session ID and sequence for Resume. Preserve discovery URL query parameters. Implement Fluxer's opcodes, close reasons, session budget and reconnect semantics, not Discord's v10. Optional `zstd-stream` with `stream=1` is a continuous connection-scoped stream; start with uncompressed JSON and separately validate compression. Bound compressed and decoded payloads. |
| Intents / subscriptions | Fluxer.js says there are no Discord-style intents; the official Gateway quickstart requires token and properties, not an intents bitmask. Audit documented guild subscriptions and member requests. Do not add Discord intent toggles as if supported. Local event filters are a separate concern. |
| Data models | Snowflakes use decimal strings on the wire. Preserve numeric precision and the distinction between absent, null and zero in patch payloads. Derive enum/permission values and timestamp semantics from Fluxer docs; retain unknown event payloads/enum values for forward compatibility. |
| Voice | Fluxer uses LiveKit media grants following Gateway voice-state updates; DiscordGo's Discord UDP/voice handshake is not a valid port target. Implement an optional Fluxer-native adapter after REST/Gateway stabilize; distinguish unsupported peer-to-peer modes and instance-level feature flags. |
| Deployment | Hosted plus self-hosted instances are first-class. Fluxer's website currently describes federation as planned, not a universally deployed feature. Do not promise federation support without versioned evidence. Per-instance tokens, limit discovery, cache and connection lifecycle are mandatory. |
| Interactions | Commands, components, modals, webhooks and Discord-style interaction callbacks are separate capabilities. Inventory actual bot-accessible routes/events; implement prefix commands locally if useful, but do not ship slash commands, interaction verification or other Discord features merely because upstream SDKs expose them. |

Primary references (refresh on every milestone):

- [Fluxer site](https://fluxer.app/), [official docs index](https://docs.fluxer.com/), [releases](https://github.com/fluxerapp/fluxer/releases), [trademark policy](https://fluxer.app/trademark)
- [Instance/discovery](https://docs.fluxer.com/http-api/instance/), [authentication](https://docs.fluxer.com/authentication/), [errors](https://docs.fluxer.com/http-api/errors/), [rate limits](https://docs.fluxer.com/topics/rate-limits/)
- [Gateway overview](https://docs.fluxer.com/gateway/overview/), [commands](https://docs.fluxer.com/gateway/commands/), [opcodes/close codes](https://docs.fluxer.com/gateway/opcodes-and-close-codes/), [Gateway limits](https://docs.fluxer.com/gateway/limits-and-rate-limits/), [Gateway discovery endpoint](https://docs.fluxer.com/http-api/gateway/)
- [Messages](https://docs.fluxer.com/http-api/messages/), [channels](https://docs.fluxer.com/http-api/channels/), [permissions](https://docs.fluxer.com/http-api/permissions/), [voice](https://docs.fluxer.com/voice/)

## 4. Public API vision (proposed, not implemented)

Keep the root package small and familiar. Prefer typed callbacks, explicit context and an error-returning constructor. A `Session` composes services; `New` does not dial or start goroutines. `Open` discovers and connects, `Close` is idempotent and cancels background work. Support REST-only usage without a Gateway connection. Provide typed `On...` event helpers or a generic top-level registration function; avoid impossible generic methods in Go. A DiscordGo-style `AddHandler` adapter is optional if type validation, ordering and unsubscription semantics are clear.

Illustrative target only (module path and exact signatures to be finalized in an ADR):

```go
package main

import (
    "context"
    "log"
    "os"
    "os/signal"

    "github.com/OWNER/goflux"
    "github.com/OWNER/goflux/events"
)

func main() {
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
    defer stop()
    s, err := goflux.New(os.Getenv("FLUXER_BOT_TOKEN"))
    if err != nil { log.Fatal(err) }
    defer s.Close()
    s.OnMessageCreate(func(ctx context.Context, e events.MessageCreate) {
        if e.Author.Bot || e.Content != "!ping" { return }
        if _, err := s.ChannelMessageSend(ctx, e.ChannelID, "Pong!"); err != nil {
            log.Print(err)
        }
    })
    if err := s.Open(ctx); err != nil { log.Fatal(err) }
    <-ctx.Done()
}
```

Example intentionally sketches the facade; final code must handle cleanup on all exit paths and compile in CI. Support a configuration-first alternative using options such as `WithInstanceURL`, `WithHTTPClient`, `WithLogger`, `WithCache`, `WithGatewayDialer`, `WithRetryPolicy`, `WithEventDispatcher`, `WithCompression` and `WithShardConfig` only when implemented. No options that silently do nothing. Validate conflicts and document defaults, bounds and ownership of injected resources. Allow advanced access to `REST()`, `Gateway()`, `State()` and a controlled raw HTTP/event escape hatch; never require callers to access internals.

## 5. Package layout and dependency direction

One Go module initially; no mandatory CLI or nested modules. Only create code packages once they have a coherent implementation. Keep examples buildable and internal test helpers inaccessible to consumers.

```text
goflux/
  GOAL.md  PROMPT.md  AGENTS.md
  .agents/rules/          # shared agent rules
  .github/workflows/      # quality and release checks
  go.mod  go.sum
  client.go session.go options.go doc.go
  model/                  # snowflakes, payloads, enums, optional fields
  discovery/              # instance metadata, capability and endpoint resolution
  rest/                   # resource-specific files, HTTP execution, API errors
  gateway/                # connection, heartbeat, resume, codec, opcodes
  events/                 # typed dispatch envelopes, event registry
  cache/                  # optional cache interface and synchronized memory cache
  sharding/               # optional shard orchestration
  webhook/                # documented webhook client; separate credentials
  oauth2/                 # explicit opt-in OAuth2 flows, not user automation
  voice/                  # optional LiveKit adapter, later phase
  commands/               # optional prefix framework, later phase
  internal/
    ratelimit/            # concurrency-safe rate limiting
    retry/                # bounded retry policy
    clock/                # real clock and test seams
    transport/            # shared private transport utilities if needed
    testkit/              # HTTP/WS harness, fake time, fault injection
  tools/                  # pinned generation/check utilities
  spec/                   # approved schema snapshots and manifests
  testdata/               # redacted fixtures (package-local where practical)
  examples/               # ping, REST-only, self-host, uploads, lifecycle, shards
  docs/
    adr/ research/ api/ migration/ development/
  licenses/
  THIRD_PARTY_NOTICES.md
```

Dependency direction: models are leaves; discovery/REST/Gateway/events/cache depend on model or narrow interfaces; root composes services; optional high-level modules depend on the public core or narrow interfaces, never the reverse. Avoid circular imports by defining interfaces at the consuming boundary. No shared mutable singleton, global base URL, global rate limiter or global cache. Use per-instance credentials, per-session state and race-safe structures. Provide cache snapshots/copies, define update-before-dispatch ordering, and allow caching to be disabled. Never hold cache locks while invoking callbacks.

REST: context-aware requests, reusable HTTP clients, bounded response bodies, no credential forwarding to untrusted redirect targets, typed errors (`errors.Is`/`errors.As`), multipart streaming and replayability checks, opt-in retries for uncertain writes, explicit timeouts. Honor caller cancellation during rate-limit waits. Reconcile server bucket identifiers with credential/instance/major-resource scope as specified; no deadlocks or lock-held sleeps. Redact bot tokens, OAuth secrets, webhook URLs, authorization headers and media grants from logs and errors.

Gateway: explicit state machine (idle, connecting, identifying/resuming, ready, reconnecting, closing, closed); one reader and serialized writer, heartbeat timer independent of handler work, bounded dispatch queues, explicit overflow policy, sequence tracking, jittered capped reconnect, classified fatal errors, shutdown joins workers and clears resources. Document callback ordering/concurrency and panic policy; never silently drop messages. A handler calling Close must not deadlock; define supported reentrant behavior. Test fragmented/compressed input, heartbeat ACK loss, reconnect/resume and unknown event types. Do not claim exactly-once delivery.

## 6. Feature roadmap and acceptance

| Phase | Deliverable | Acceptance |
| --- | --- | --- |
| 0 — Foundation | Repository, licenses, source audit, rules, dependency decisions, toolchain, ADRs, endpoint/event matrix, CI, deterministic tests. | Clean bootstrap from clone; documented upstream SHAs; first quality gate passes; dev branch exists. |
| 1 — REST core | Discovery, models, errors, request executor, rate limiter; current bot identity, channels, message read/send/edit/delete. | Mock HTTP tests and compileable REST example; cancellation, 429s, malformed data, self-host URL tests. |
| 2 — Gateway and facade | Connect, Hello, heartbeat, Identify, Ready, Resume, reconnect, typed events, session facade, graceful shutdown. | Deterministic fake WebSocket tests; `!ping` example; no goroutine leaks/races in tested scenarios; authorized sandbox smoke test if available. First alpha candidate. |
| 3 — Breadth | Guilds, roles, permission overwrites, members, bans, channels, reactions, attachments, threads/forums, invites, emojis, stickers, webhooks, presence and other confirmed bot capabilities. | Every claimed operation linked to a tested route/schema; event registry and cache correctness; feature flags and error paths documented. |
| 4 — Scale | Sharding, optional cache extensions, robust compression, dispatch/backpressure, observability and multi-instance usage. | Independent sessions, deterministic recovery/shard coordination and representative benchmarks. |
| 5 — Extended | Explicit OAuth2, optional command helpers, advanced documented resources, Fluxer-native voice adapter; interaction features only when documented. | Independent tests, dependency review, no mandatory voice framework for core users. |
| 6 — Stable | Full documented bot scope, API migration guides, compatibility matrix, examples, performance and security review. | No unresolved critical issues, published support scope, all mandatory gates and owner approval. |

Maintain `docs/api/coverage.md` plus machine-readable inventory: operation ID/method/path, authentication, instance/version, schema, status (planned/implemented/tested/unsupported/blocked), method, test, and source. Separate REST coverage from Gateway events/commands, permissions and voice; count only bot-applicable operations. Document intentional exclusions and feature availability. No claim of 100% API coverage until the matrix verifies it.

## 7. Engineering definition of done

Every change includes meaningful tests and docs. **100% Go statement coverage** for all shipped SDK production packages (aggregate and each package), with no exemptions by default, plus deliberate branch/error-path tests. Go's standard coverage measures statements, not every possible behavior; 100% is necessary, not sufficient. Do not skip or exclude difficult code, use build tags to game coverage, add fake assertions or round 99.99% to 100%. Generated production code is included unless the owner expressly changes this rule. Examples and build-only tooling have separate build/test gates, not a hidden hiding place for SDK logic. Run `go test -race`, static analysis, formatting, vulnerability scans, fuzz smoke tests, API contract checks and representative benchmarks. Live integration is opt-in and not a substitute for offline tests. See PROMPT.md for gate details.

Every feature/fix/docs unit becomes a focused Conventional Commit on `dev` (via the designated integrator when parallelized); main is release-only. No autonomous publishing, tagging, pushing, merging main, destructive operations or changing branch protections without owner authorization. Record decisions in ADRs and handoffs in the task ledger.
