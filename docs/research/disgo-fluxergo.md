# Research Packet R2: DisGo & FluxerGo Audit

- **Retrieval date**: 2026-12-12
- **Scope**: Architectural reference audit of [DisGo](https://github.com/disgoorg/disgo) and provenance/conversion audit of [FluxerGo](https://github.com/fluxergo/fluxergo) for GoFlux.
- **Provenance rule**: Upstream repositories were inspected as read-only data; no upstream scripts were executed and no upstream code was copied into GoFlux.

---

## 1. Repository Metadata, Revisions, and Licenses (Observed)

| Attribute | DisGo | FluxerGo |
| --- | --- | --- |
| **Repository URL** | `https://github.com/disgoorg/disgo` | `https://github.com/fluxergo/fluxergo` |
| **Go module path** | `github.com/disgoorg/disgo` (`go 1.24.0`) | `github.com/fluxergo/fluxergo` (`go 1.24.0`) |
| **Default branch** | `master` | `main` |
| **Pinned HEAD SHA** | `84243699e5ef22c6a2018ecc8f4001eb8de9f377` | `9338f5000983a9934ed167ffda0aef3be6a39ae6` |
| **HEAD commit date** | `2026-12-10 01:45:41 +0100` (`fix(rest): guard global rate limit and wait for both resets (#688)`) | `2026-03-16 22:55:06 +0100` (`fix fluxer domain`) |
| **Latest release / tag** | `v0.20.0` (`04b75e60976d32c39ec9b0f3dc24bdf734681f42`), published `2026-11-06T00:11:27Z` | None (`0` tags, `0` GitHub releases) |
| **Commit count** | `2,145` commits on `master` (via GitHub API pagination) | `18` commits total (`2026-02-15` to `2026-03-16`) |
| **License (verified)** | **Apache-2.0** (`LICENSE`, 11,357 bytes, standard Apache License v2.0 text; no `NOTICE` file) | **Apache-2.0** (`LICENSE`, 11,357 bytes, byte-identical to DisGo `LICENSE`; no `NOTICE` file) |
| **GitHub status** | `archived: false`, `disabled: false`, 646 stars, 15 open issues | `archived: false`, `disabled: false`, 19 stars, 0 open issues, 5 closed issues/PRs |
| **Unit test files** | 22 `*_test.go` files across 11 packages | 7 `*_test.go` files across 5 packages |

---

## 2. DisGo Architectural Audit (Observed)

### 2.1 Modular Package Layout

At pinned HEAD `84243699e5ef22c6a2018ecc8f4001eb8de9f377`, DisGo organizes its single Go module into small, single-responsibility packages:

| Package | `.go` files | Responsibility |
| --- | ---: | --- |
| root (`disgo.go`) | 1 | Thin constructor `disgo.New(token, opts...) (*bot.Client, error)` wiring default handlers and module metadata. |
| `bot/` | 39 | High-level `Client` struct, `ConfigOpt`, `EventManager`, `EventCollector`, `MemberChunkingManager`, and `bot/handlers` wiring. |
| `discord/` | 84 | Leaf wire models, snowflakes, enums, bitfields, CDN helpers, and `Unknown` forward-compatible types. |
| `rest/` | 35 | Low-level HTTP `Client`, `CompiledEndpoint`, `RequestOpt`, `RateLimiter`, `Error`, and 20 resource-specific interfaces composed into `rest.Rest`. |
| `gateway/` | 17 | Single WebSocket connection lifecycle, heartbeat, identify/resume, compression transports, opcodes, close codes, and identify rate limiter. |
| `sharding/` | 4 | `ShardManager` coordinating multiple `gateway.Gateway` instances, guild-to-shard routing, resume state, and auto-scaling. |
| `events/` | 39 | High-level typed event structs and `ListenerAdapter`. |
| `cache/` | 8 | Generic `Cache[T]`, `GroupedCache[T]`, `Set[T]`, `Flags`, and `Policy[T]` filters composed into `cache.Caches`. |
| `voice/` | 18 | Voice manager, voice gateway, UDP connection, Opus framing, and DAVE E2EE (`github.com/disgoorg/godave`). |
| `handler/` | 15 | Optional command/interaction router (`Mux`). |
| `httpserver/` | 5 | Optional HTTP interaction/webhook server. |
| `oauth2/` | 8 | Standalone OAuth2 client and state TTL map. |
| `webhook/` | 4 | Standalone webhook client. |
| `internal/` | 9 | Internal helpers (`ctxhelper`, `libinfo`, `slicehelper`, `tokenhelper`, `xdebug`). |

### 2.2 Core Interfaces and Patterns

1. **Composable client & functional options (`bot/client.go`, `bot/config.go`)**:
   - `bot.Client` composes interface-typed subsystems (`rest.Rest`, `gateway.Gateway`, `sharding.ShardManager`, `cache.Caches`, `EventManager`, `voice.Manager`, `httpserver.Server`, `MemberChunkingManager`).
   - Two-level functional options: callers can either replace an entire subsystem (`WithRest(r)`, `WithGateway(g)`, `WithCaches(c)`) or configure the default implementation (`WithRestConfigOpts(...)`, `WithGatewayConfigOpts(...)`, `WithCacheConfigOpts(...)`).
   - Explicit lifecycle: `disgo.New(...)` constructs the client without dialing; `OpenGateway(ctx)` / `OpenShardManager(ctx)` starts network connections; `Close(ctx)` tears down configured subsystems in order (voice, gateway, REST, sharding, HTTP server).
2. **REST separation (`rest/rest.go`, `rest/rest_client.go`, `rest/rest_rate_limiter.go`)**:
   - `rest.Client` owns HTTP execution, multipart/form/JSON marshaling, auth header injection, retries, and `RateLimiter` coordination via `Do(endpoint *CompiledEndpoint, rqBody any, rsBody any, opts ...RequestOpt) error`.
   - `rest.Rest` embeds `rest.Client` plus per-resource interfaces (`Channels`, `Guilds`, `Members`, `Users`, etc.), keeping each resource file small and independently mockable.
   - `RateLimiter` is a narrow interface (`MaxRetries`, `Close`, `Wait`, `Unlock`) decoupled from HTTP execution.
3. **Cache design (`cache/cache.go`, `cache/cache_config.go`)**:
   - Generic `Cache[T]` interface (`Get`, `Put`, `Remove`, `RemoveIf`, `Len`, `All() iter.Seq[T]`) with `DefaultCache[T]` backed by `sync.RWMutex`.
   - Selective caching via bitmask `Flags` (e.g., `FlagGuilds`, `FlagChannels`, `FlagMessages`) plus per-entity `Policy[T]` predicates (`func(T) bool`).
4. **Sharding (`sharding/shard_manager.go`)**:
   - `ShardManager` interface (`Open`, `Close`, `OpenShard`, `ResumeShard`, `CloseShard`, `ShardByGuildID`, `Shard`, `Shards() iter.Seq[gateway.Gateway]`).
   - Supports resuming individual shards with explicit `ShardState` (session ID, sequence, resume URL) and automatic shard splitting on `CloseEventCodeShardingRequired` (`4011`).
5. **Events & collectors (`bot/event_manager.go`, `bot/event_collector.go`)**:
   - `EventManager` decouples raw gateway dispatch (`HandleGatewayEvent`) from user listeners (`DispatchEvent`).
   - Generic typed helpers `NewListenerFunc[E Event](func(e E))`, `NewListenerChan[E Event](chan<- E)`, `NewEventCollector[E Event]`, and `WaitForEvent[E Event]` provide compile-time type safety without reflection.
   - `DispatchEvent` clones the listener slice under lock and releases `eventListenerMu` before invoking callbacks, with `recover()` around listener execution.
6. **Optional/nullable & forward-compatible models**:
   - Uses `github.com/disgoorg/omit` (`omit.Omit[T]`) to distinguish omitted, null, and zero values in JSON patch payloads, and `unknown_types_test.go` / `gateway_unknown_types_test.go` to preserve unknown payloads/types.

### 2.3 Patterns for GoFlux to Borrow vs. Avoid

- **Borrow as inspiration**:
  - Acyclic package decomposition (leaf models, separate `rest`, `gateway`, `events`, `cache`, `sharding` packages).
  - Narrow interfaces at every I/O boundary (`rest.Client`, `RateLimiter`, `Gateway`, `Cache[T]`, `ShardManager`) with two-level functional options (replace implementation vs. configure default).
  - Generic typed event listener helpers (`NewListenerFunc[E]`, collectors) and cloning listener slices before releasing locks prior to callback invocation.
  - Selective cache flags + policy predicates + Go 1.23+ `iter.Seq[T]` iterators.
  - Explicit `omit`/nullable modeling and forward-compatible unknown event/enum preservation.
- **Avoid / improve in GoFlux**:
  - **Do not take DisGo as a runtime dependency or primary port source** (DiscordGo remains the primary ergonomics/port reference per `GOAL.md`).
  - **Unbounded goroutines in async event dispatch**: DisGo's `eventManagerImpl.DispatchEvent` spawns an unbounded `go func()` per listener per event when `asyncEventsEnabled` is true; GoFlux should use bounded worker pools or explicit caller-controlled concurrency.
  - **Unstopped background goroutine in `rest.NewRateLimiter`**: DisGo's `rateLimiterImpl.cleanup()` runs `for range ticker.C` with no shutdown channel, leaking a goroutine per constructed rate limiter and coupling cleanup to real `time.Now()`/`time.NewTicker` (making deterministic fake-clock 100% testing harder).
  - **Root package ergonomics**: DisGo's root `disgo.New` returns `*bot.Client` from a subpackage; GoFlux should expose its root `Session` facade directly in the root `goflux` package for DiscordGo-like single-import simplicity.
  - **Discord-only protocol surfaces**: Do not import Discord-specific packages (`httpserver`, `handler`, `godave` voice E2EE), Discord intents, Discord numeric error codes, or Discord-only REST endpoints.

---

## 3. FluxerGo Audit & Diff Against DisGo

### 3.1 Commit History & Maintenance Evidence (Observed)

FluxerGo has **18 commits total** on `main`, spanning **2026-02-15 to 2026-03-16**, authored by `topi314` / `Toπ` (16 commits — the same primary maintainer as DisGo) and contributor `TheKodeToad` (2 merged PRs: `#4` using `omitzero` for allowed mentions arrays on `2026-03-06`, and `#5` removing Go 1.26 `new(expression)` syntax on `2026-03-16`).

Key commit milestones:
- `8e1b69d2437c` (`2026-02-15`): Initial commit.
- `6d202fe862cb` (`2026-02-16`): Initial implementation (bulk DisGo-to-FluxerGo port).
- `a23e2e41f2bf` (`2026-02-16`): Removed `sharding` code; adjusted audio connection handling.
- `5b9a4d6ca8dd` – `88e233d2ecfe` (`2026-02-17` to `2026-02-19`): Experimental LiveKit voice/video connection handling and `yt-dlp`/`ffmpeg` examples.
- `c99ee6f59d54` (`2026-02-21`): Added `_examples/self-hosted/main.go` using manual `gateway.WithURL` and `rest.WithURL`.
- `f178b9699865` – `48c1cc392a04` (`2026-03-10`): Factored LiveKit implementation behind `voice.LiveKitConn` interface (removing heavy LiveKit deps from root `go.mod`) and downgraded Go to `1.24.0`.
- `9338f5000983` (`2026-03-16`): `fix fluxer domain` (bulk replacement of `discord.com` -> `fluxer.app` across 25 files).

**Maintenance evidence**:
- **Observed**: No commits since `2026-03-16` (~9 months prior to `2026-12-12`), `0` tags/releases, `0` open issues, `5` closed issues/PRs, `archived: false`, and `README.md` still states `"Very much WIP port of DisGo to Fluxer"`.
- **Non-inference**: Inactivity since `2026-03-16` does **not** independently establish permanent abandonment; the repository is unarchived and has no deprecation notice.

### 3.2 Closest DisGo Ancestor (Inferred from Observed Fingerprints)

FluxerGo has a fresh git history with no shared commit objects with DisGo, so the exact ancestor cannot be proven via `git merge-base`. However, observed code fingerprints **strongly indicate** FluxerGo was ported from DisGo `master` at commit **`1e7b4dd415f2ce545a4923401a3beade38d73c9d`** (`2026-02-15T10:42:14Z`, immediately following release `v0.19.2` on `2026-02-14`):

1. **Timestamp alignment**: DisGo `1e7b4dd415f2` was committed on `2026-02-15T10:42:14Z`, the sole DisGo commit between `2026-02-15T00:00:00Z` and `2026-02-17T00:00:00Z`. FluxerGo's initial commit (`8e1b69d2437c`) was `2026-02-15T10:10:06Z` and its bulk `initial implementation` (`6d202fe862cb`) was `2026-02-16T01:54:51Z`.
2. **Matching bugfixes**: FluxerGo includes both `CloseEventCodeShardingRequired` in `CloseEventCodes` (`gateway/gateway_opcodes.go:132`, added in DisGo `1e7b4dd415f2`) and `defer func() { _ = rs.Body.Close() }()` (`rest/rest_client.go:135`, added in DisGo `7b8e03a2d99b` on `2026-02-14`).
3. **Pre-`v0.20.0` structure**: FluxerGo uses standard `encoding/json` (not `github.com/disgoorg/json/v2`), has inline `getVersion()` in `fluxergo.go` (not `internal/libinfo`), and lacks later DisGo additions (`bot/event_collector_test.go`, `discord/unknown_types_test.go`, `gateway/gateway_lock_order_test.go`).

### 3.3 Directory Diff & Conversion Completeness (Observed)

**Packages removed from DisGo**: `sharding/`, `handler/`, `httpserver/` (and `discord/` was renamed to `fluxer/`).
**REST resource interfaces removed from `rest.Rest`**: `AutoModeration`, `Threads`, `Interactions`, `GuildTemplates`, `Voice`, `SoundboardSounds`, `StageInstances`, `SKUs`.

#### Completed Fluxer-Specific Adaptations
- `rest/rest_endpoints.go`: Changed `Version = 1` and `API = "https://api.fluxer.app/"`.
- `gateway/gateway.go`: Changed `Version = 1` and `URL = "wss://gateway.fluxer.app"`.
- `gateway/gateway_messages.go` & `gateway/gateway_opcodes.go`: Removed `Intents` field from `MessageDataIdentify` and removed close codes `4013` (`InvalidIntents`) and `4014` (`DisallowedIntents`).
- `voice/`: Replaced DisGo's Discord UDP/DAVE voice implementation with a LiveKit-oriented `voice.LiveKitConn` interface (`State` carries `Endpoint`, `Token`, `SessionID`, `ConnectionID`), keeping LiveKit SDK dependencies out of the root `go.mod`.
- `_examples/self-hosted/main.go`: Demonstrated overriding REST and Gateway URLs via `rest.WithURL` and `gateway.WithURL`.

#### Incomplete Conversions & Leftover Discord Artifacts
| Area | Observed Defect in FluxerGo | Impact / Risk |
| --- | --- | --- |
| **Instance discovery** | Zero references to `/.well-known/fluxer` anywhere in the repo. Self-hosting requires manual REST/Gateway URL overrides. | Violates Fluxer's documented self-hosted discovery contract (`endpoints.api_public`, gateway, media, CDN, limits). |
| **REST error model** | `rest/rest_error.go` defines `Code JSONErrorCode` where `JSONErrorCode` is `int` with Discord numeric codes (`10001`–`520006`). `newError` ignores `json.Unmarshal` errors (`_ = json.Unmarshal(...)`). | Fluxer returns **string** error codes; unmarshaling into `int` silently fails and leaves `Code == 0`. |
| **CDN endpoints** | `fluxer/cdn_endpoints.go:8-9` still hardcodes `CDN = "https://cdn.discordapp.com"` and `CDNMedia = "https://media.discordapp.net"`. | Broken media/avatar/icon URLs pointing at Discord instead of Fluxer or discovered instance CDN/media endpoints. |
| **Leftover Discord REST endpoints & models** | `rest/rest_endpoints.go` still defines `GuildTemplates`, `GuildScheduledEvents`, `GetGuildWelcomeScreen`, `GetGuildOnboarding`, `UpdateGuildIncidentActions`, and `MajorParameters` still includes `interaction.token`. `fluxer/` still contains `auto_moderation.go` and `guild_scheduled_event.go`; `rest.Rest` still exposes `GuildScheduledEvents`. | Unverified or nonexistent routes/models exposed as supported API. |
| **Gateway compression & close codes** | `gateway/gateway_transports.go` retains Discord's `zlib-payload`, `zlib-stream`, and `zstd-stream` code without Fluxer's documented `stream=1` verification. `gateway/gateway_opcodes.go` retains `CloseEventCodeShardingRequired` (`4011`) and `CloseEventCodeInvalidShard` (`4010`) despite removing `sharding/`. | Unverified wire behavior against Fluxer Gateway v1. |
| **Global find-and-replace artifacts** | 70 lines in `.go` files still mention `discord`, 100 mention `disgo`, and commit `9338f5000983` created 44 broken `https://fluxer.app/developers/docs/...` doc links (rewritten from `discord.com/developers/docs/...`). `README.md` links DisGo to `https://github.com/fluxergoorg/fluxergo`. `fluxergo.go` package doc still documents `Package discord`, `Package sharding`, and `Package httpserver`. | Confirms mechanical, incomplete port rather than protocol-verified implementation. |
| **Tests & CI** | Only 7 `*_test.go` files (all inherited from DisGo: `fluxer/icon_test.go`, `fluxer/permissions_test.go`, `gateway/identify_rate_limiter_test.go`, `internal/slicehelper/slice_helper_test.go`, `internal/xdebug/stack_test.go`, `rest/rest_error_test.go`, `webhook/webhook_test.go`). `.github/workflows/go.yml` runs `go build`, `go test`, and `golangci-lint` (no `-race`, no coverage gate). Zero tests for Fluxer endpoints, Gateway v1, or LiveKit voice. | No automated verification of any Fluxer-specific behavior. |

---

## 4. Conflicts & Open Questions

1. **Sharding on Fluxer**: FluxerGo removed `sharding/` in commit `a23e2e41f2bf` (`refactor: remove unused sharding code`), yet kept `Shard *[2]int` in `MessageDataIdentify` and `4010`/`4011` close codes. Meanwhile, `GOAL.md` notes Fluxer.js documents sharding. **Resolution needed**: Verify Fluxer's current Gateway sharding support against official Fluxer docs and target instance schema before designing GoFlux's `sharding` package.
2. **Voice architecture**: FluxerGo's `voice.LiveKitConn` interface abstraction (keeping LiveKit SDK out of the core module) aligns well with GoFlux's minimal-dependency goal, but its `State` struct (`Endpoint`, `Token`, `SessionID`, `ConnectionID`) must be verified against Fluxer's official voice docs and live/fixture Gateway `VOICE_SERVER_UPDATE` / `VOICE_STATE_UPDATE` payloads.
3. **Project naming / ecosystem**: FluxerGo (`github.com/fluxergo/fluxergo`) exists under a similar name and is Apache-2.0. GoFlux should remain clearly distinct, cite FluxerGo only as historical reference where inspected, and avoid implying official endorsement.

---

## 5. Recommended Action for GoFlux

1. **Use DisGo strictly as secondary architectural inspiration**: Adopt its modular package boundaries, narrow I/O interfaces, two-level functional options, generic typed event helpers, lock-free callback dispatch, and selective cache flags/policies — while fixing its pitfalls (bounded concurrency, deterministic stoppable rate-limiter cleanup with injectable clocks, root `Session` facade).
2. **Treat FluxerGo strictly as a historical reference, never a correctness oracle**: Do not port FluxerGo code directly. Its incomplete conversions (Discord CDN URLs, numeric `JSONErrorCode`, missing `/.well-known/fluxer` discovery, leftover Discord routes/models, and zero Fluxer-specific tests) demonstrate the exact failure modes GoFlux must avoid by grounding every wire contract in Fluxer's official docs and versioned instance OpenAPI schema.
3. **Preserve provenance**: If any small helper patterns are later adapted from DisGo (Apache-2.0), record exact file provenance, pinned SHA (`84243699e5ef22c6a2018ecc8f4001eb8de9f377`), Apache-2.0 license text, and modification notices in `THIRD_PARTY_NOTICES.md` and `docs/research/provenance.md`.
