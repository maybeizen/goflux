# DiscordGo Primary Port Source Audit (Research Packet R1)

## 1. Metadata

| Field | Value |
| --- | --- |
| Retrieval date | `2026-12-12` |
| Repository URL | `https://github.com/bwmarrin/discordgo` |
| Pinned commit SHA | `f43dd94faaacd5b163e9e783f14b5bd8be639fc9` (`2026-02-14 15:39:28 +0300`, `fix(SelectMenu, TextInput): Add Required field and omitempty to TextInput.Label (#1672)`) |
| Latest release tag / date | `v0.29.0` (`6e8fa27c7917ea54d8b9ec26f126becae59058d2`, `2025-05-24 14:19:24 +0300`) |
| License | `BSD-3-Clause` (verified in `LICENSE`: `Copyright (c) 2015, Bruce Marriner`; standard 3-clause BSD text) |
| Go version (`go.mod`) | `go 1.13` |
| Direct dependency (`go.mod`) | `github.com/gorilla/websocket v1.4.2` |
| Codebase footprint | Single root package (`package discordgo`), 22 non-test `.go` files (~16,100 LOC) + 7 `*_test.go` files (~865 LOC) + 15 example directories + 1 codegen tool (`tools/cmd/eventhandlers/main.go`) |

---

## 2. File & Symbol Mapping Table

All upstream files are licensed `BSD-3-Clause`. Dispositions follow GoFlux's target layout (`GOAL.md` §5):
- **reuse**: port logic with minimal structural change (preserving BSD-3-Clause attribution in `THIRD_PARTY_NOTICES.md` and file provenance).
- **adapt**: retain the ergonomic API shape or core algorithm, refactor to fit GoFlux package boundaries, context propagation, concurrency safety, and Fluxer wire contracts.
- **rewrite**: implement from scratch for Fluxer's actual protocol and GoFlux's architectural invariants.
- **exclude**: Discord-only feature or incompatible mechanism; do not port unless Fluxer documents an equivalent.

| Upstream File / Symbol | Proposed GoFlux Package | Disposition | Reason | License |
| --- | --- | --- | --- | --- |
| `discord.go` (`New`, `VERSION`) | Root (`session.go`, `options.go`) | **adapt** | Preserve ergonomic `New(token, opts...) (*Session, error)` constructor and zero-dial initialization; remove `"Bot "` manual prefix requirement (auto-format REST `Bot <token>` vs unprefixed Gateway token), remove `Identify.Intents`, replace mutable struct fields with functional options and immutable config. | BSD-3-Clause |
| `structs.go` (`Session`) | Root (`session.go`) | **rewrite** | DiscordGo's `Session` is a monolithic god-struct mixing REST, Gateway, Voice, State, sharding, and deprecated fields (`Debug`, `DataReady`, `VoiceReady`, `UDPReady`, `MFA`). GoFlux `Session` composes isolated `discovery`, `rest`, `gateway`, `events`, and `cache` services. | BSD-3-Clause |
| `structs.go` (domain models: `Guild`, `Channel`, `Role`, `Member`, `PermissionOverwrite`, `Invite`, `Emoji`, `VoiceState`, `Presence`) | `model/` | **adapt** | Split 3,096-line `structs.go` into focused resource files (`guild.go`, `channel.go`, `role.go`, `member.go`, etc.). Verify every field, snowflake representation (decimal string), nullable/optional patch semantics, and enum value against Fluxer's OpenAPI 3.1 schema. | BSD-3-Clause |
| `structs.go` (`APIErrorMessage`, `ErrCode*`) | `rest/` | **rewrite** | DiscordGo uses integer `Code int` and Discord's numeric `ErrCode*` constants (`10001`–`500xxx`). Fluxer uses string error codes with optional validation details. | BSD-3-Clause |
| `structs.go` (`TooManyRequests`) | `internal/ratelimit/`, `rest/` | **adapt** | Custom `UnmarshalJSON` converting fractional seconds `retry_after` (`float64`) into `time.Duration` is a clean pattern; adapt to also parse `global`, `scope`, and integer `Retry-After` headers without relying on a global `Unmarshal` var. | BSD-3-Clause |
| `structs.go` (`Identify`, `IdentifyProperties`, `Intent`, `Intents*`, `MakeIntent`) | `gateway/` | **rewrite** | Fluxer Gateway v1 does not use Discord's intents bitmask; `IdentifyProperties` and `Identify` payload must match Fluxer Gateway v1 docs. Exclude all `Intent*` constants. | BSD-3-Clause |
| `structs.go` (`Permission*` constants) | `model/` | **rewrite** | Permission bit flags must be derived strictly from Fluxer's documented permissions specification, not copied from Discord's bit positions. | BSD-3-Clause |
| `structs.go` (`StageInstance*`, `GuildScheduledEvent*`, `AutoModeration*`, `Entitlement*`, `Subscription*`, `SKU*`, `ApplicationRoleConnection*`) | *(none)* | **exclude** | Discord-specific monetization/stage/automod/linked-role features. Do not port unless documented on Fluxer. | BSD-3-Clause |
| `message.go` (`Message`, `MessageSend`, `MessageEdit`, `File`, `MessageEmbed*`, `MessageAttachment`, `MessageAllowedMentions`) | `model/` | **adapt** | Ergonomic request/payload structs (`MessageSend`, `MessageEdit`, `File`). Must preserve omitted/null/zero distinctions in `MessageEdit` (explicit optional/nullable wrapper) and validate all fields against Fluxer's message schema. | BSD-3-Clause |
| `user.go` (`User`, `UserFlags`, `AvatarURL`, `BannerURL`) | `model/` | **adapt** | Retain helper method ergonomics (`AvatarURL`, `BannerURL`, `Mention`), but resolve CDN base URLs from instance discovery (`discovery/`) rather than global `EndpointCDN` variables; exclude Discord Nitro-only `UserPremiumType` / `UserPrimaryGuild` unless documented. | BSD-3-Clause |
| `endpoints.go` (`APIVersion`, `Endpoint*`) | `discovery/`, `rest/` | **rewrite** | Hardcodes `https://discord.com/api/v9/`, `https://cdn.discordapp.com/`, and global mutable `var` endpoints. Replace with per-instance `/.well-known/fluxer` discovery (`endpoints.api_public`, media/CDN/gateway URLs) and `/v1` relative route builders. | BSD-3-Clause |
| `restapi.go` (`Request*`, `RequestConfig`, `RequestOption`, `RESTError`, `RateLimitError`) | `rest/` | **rewrite** | Retain the functional `RequestOption` ergonomics (`WithHeader`, `WithAuditLogReason`, etc.), but make `context.Context` the mandatory first parameter on all REST methods, bound response body reads, redact secrets in debug/error logs, enforce safe redirect policies, remove global `Marshal`/`Unmarshal` vars, and make write retries opt-in. | BSD-3-Clause |
| `restapi.go` (resource methods: `User*`, `Guild*`, `Channel*`, `ChannelMessage*`, `MessageReaction*`, `Webhook*`, `Invite*`) | `rest/` + root `Session` facade | **adapt** | Split 3,778-line monolith into per-resource files (`rest/messages.go`, `rest/channels.go`, `rest/guilds.go`, `rest/users.go`, etc.) with `Session` facade delegations. Keep familiar method naming (`ChannelMessageSend`, `ChannelMessageEdit`, etc.) while adding `ctx context.Context` and restricting routes strictly to documented Fluxer bot endpoints. | BSD-3-Clause |
| `restapi.go` (`memberPermissions`, `UserChannelPermissions`) | `cache/` or `model/` | **adapt** | Permission calculation algorithm (base guild/role perms + channel `@everyone`/role/member overwrites + Administrator short-circuit) is reusable in concept, but bit definitions and overwrite semantics must be verified against Fluxer docs; decouple from network fallback inside state lookup. | BSD-3-Clause |
| `ratelimit.go` (`RateLimiter`, `Bucket`, `LockBucket`, `Release`) | `internal/ratelimit/` | **rewrite** | Retain per-bucket + global coordination concept, but rewrite completely to: (a) honor `context.Context` cancellation while waiting, (b) never sleep while holding bucket mutexes, (c) reconcile server `X-RateLimit-Bucket` hashes with route/major-resource/credential/instance scopes, (d) inject fakeable clock (`internal/clock`), (e) drop hardcoded Discord `//reactions//` custom limit and `250ms` fudge factor. | BSD-3-Clause |
| `wsapi.go` (`Open`, `Close`, `listen`, `heartbeat`, `onEvent`, `identify`, `reconnect`, `UpdateStatus*`, `RequestGuildMembers*`) | `gateway/` | **rewrite** | Rewrite as an explicit state machine (`idle`, `connecting`, `identifying/resuming`, `ready`, `reconnecting`, `closing`, `closed`) for Fluxer Gateway v1: preserve discovery URL query params, use unprefixed token, implement Fluxer opcodes/close codes, bounded dispatch queue, jittered capped reconnect, context-aware `Open(ctx)`/`Close()`, goroutine joining on shutdown, and optional `zstd-stream` (not per-message `zlib`). | BSD-3-Clause |
| `wsapi.go` (`ChannelVoiceJoin*`, `onVoiceStateUpdate`, `onVoiceServerUpdate`) | `voice/` (Phase 5) | **exclude** (core) / **rewrite** (Phase 5) | Fluxer uses LiveKit media grants after Gateway voice-state updates, not Discord's Voice WS + UDP handshake. Keep core `Session` free of mandatory voice state/maps. | BSD-3-Clause |
| `event.go` (`EventHandler`, `EventInterfaceProvider`, `AddHandler`, `AddHandlerOnce`, `handleEvent`) | `events/` + root `Session` facade | **adapt** | The returned `func()` unsubscribe handle and `AddHandlerOnce` ergonomics are worth preserving. Replace reflection-free codegen / `interface{}` runtime dispatch with typed `On...` helpers (and optional generic registration); fix the `handlersMu.RLock()` deadlock/data-race bugs (mutating `onceHandlers` under `RLock` and holding lock across synchronous callbacks). | BSD-3-Clause |
| `events.go` (event structs) | `events/` | **adapt** | Keep typed event structs and `BeforeUpdate`/`BeforeDelete` snapshot convention where backed by cache; populate only Fluxer-documented dispatch events and retain raw/unknown event envelopes for forward compatibility. | BSD-3-Clause |
| `eventhandlers.go` & `tools/cmd/eventhandlers/main.go` | `events/` | **exclude** | 1,774 lines of pre-generics Go 1.13 boilerplate generated via `go:generate` to map `func(*Session, *T)` to string event names. Go 1.18+ generics and typed `On...` registration eliminate the need for this codegen pattern. | BSD-3-Clause |
| `state.go` (`State`, `NewState`, `OnInterface`, `GuildAdd`, `ChannelAdd`, etc.) | `cache/` | **rewrite** | Retain configurable tracking toggles (`TrackChannels`, `TrackMembers`, `MaxMessageCount`, etc.) and update-before-dispatch ordering, but rewrite behind a narrow `Cache` interface that returns copies/snapshots (never live internal pointers), supports complete disablement, and never holds locks during callbacks. | BSD-3-Clause |
| `voice.go` (`VoiceConnection`, `udpOpen`, `opusSender`, `opusReceiver`, `aead_aes256_gcm_rtpsize`) | *(none in core)* | **exclude** | Entirely Discord Voice Gateway + UDP IP discovery + RTP/AEAD encryption. Incompatible with Fluxer's LiveKit-based voice architecture. | BSD-3-Clause |
| `webhook.go` (`Webhook`, `WebhookParams`, `WebhookEdit`) | `webhook/`, `model/` | **adapt** | Separate webhook client with explicit webhook ID/token credentials (no bot token leakage, credential redaction in logs/errors); verify fields against Fluxer webhook docs. | BSD-3-Clause |
| `oauth2.go` (`Application*`, `Team*`) | `oauth2/` (Phase 5) | **rewrite** | DiscordGo's `oauth2.go` mixes user-account developer-portal endpoints (`POST /oauth2/applications`) with bot SDK methods and omits `RequestOption`/context. GoFlux OAuth2 will be a separate opt-in package covering only documented Fluxer OAuth2 flows. | BSD-3-Clause |
| `components.go`, `interactions.go` | *(none initially)* | **exclude** | Discord slash commands, message components, modals, and interaction callbacks. Exclude unless and until Fluxer documents bot interaction routes/events. | BSD-3-Clause |
| `locales.go` | *(none initially)* | **exclude** | Discord-specific `X-Discord-Locale` enum; exclude unless Fluxer documents locale headers/fields. | BSD-3-Clause |
| `logging.go` (`Logger`, `msglog`, `LogLevel`) | Root (`options.go`) | **rewrite** | Uses global mutable `var Logger` and `runtime.Caller` + stdlib `log.Printf`. Replace with per-session structured logger injection (e.g., `*slog.Logger` or narrow interface) with secret redaction. | BSD-3-Clause |
| `util.go` (`MultipartBodyWithJSON`, `SnowflakeTimestamp`, `avatarURL`) | `rest/`, `model/` | **adapt** | Adapt `MultipartBodyWithJSON` (`payload_json` + `files[i]` MIME parts with filename escaping) to stream or bound memory instead of buffering everything into `[]byte` via global `Marshal`. **Do not** copy `SnowflakeTimestamp`'s hardcoded Discord epoch (`1420070400000`); verify Fluxer's snowflake epoch first. | BSD-3-Clause |
| `*_test.go` (`discord_test.go`, `restapi_test.go`, `ratelimit_test.go`, etc.) | `internal/testkit/`, package `*_test.go` | **exclude** (pattern) | Most DiscordGo tests skip unless live env tokens (`DGU_TOKEN`, `DG_CHANNEL`) are set, use `time.Sleep` (`TestRatelimitReset` sleeps 2s; `TestOpenClose` sleeps 2s + busy-spins `runtime.Gosched()`), and have low coverage. GoFlux requires 100% offline deterministic statement coverage with fake clocks and HTTP/WS harnesses. | BSD-3-Clause |
| `examples/pingpong/main.go` | `examples/` | **adapt** | Excellent minimal-bot UX benchmark (`New` -> register handler -> `Open` -> wait on OS signal -> `Close`). Adapt to GoFlux's context-first API (`signal.NotifyContext`, `OnMessageCreate`, error checking on send/close). | BSD-3-Clause |

---

## 3. Reusable Patterns vs. Incompatible Discord-Specific Assumptions

### 3.1 Reusable Algorithms & Ergonomic Patterns (Worth Preserving / Adapting)

1. **Minimal-Ceremony Session Facade (`discord.go`, `examples/pingpong/main.go`)**
   - Single import, `New(token)` -> register handler -> `Open(ctx)` -> wait -> `Close()`.
   - `New` performs pure struct construction with safe defaults and does not dial network sockets or spawn background goroutines.
   - Resource convenience methods live on `*Session` (`ChannelMessageSend`, `ChannelMessageSendComplex`, `ChannelMessageEdit`, `Guild`, `Channel`, etc.) so common bot tasks stay concise.

2. **Unsubscribable & One-Shot Event Handlers (`event.go`)**
   - Returning an unsubscribe closure (`func()`) from handler registration and offering a one-shot variant (`AddHandlerOnce` / `On...Once`) is highly ergonomic for bots.
   - Dispatching internal state/cache updates *before* user callbacks ensures handlers see consistent state (and enables optional `BeforeUpdate` / `BeforeDelete` snapshots).

3. **Functional Per-Request Options (`restapi.go`)**
   - `RequestOption` (`WithHeader`, `WithAuditLogReason`, `WithRetryOnRatelimit`, `WithRestRetries`) cleanly separates cross-cutting per-call overrides from method signatures without exploding parameter lists.

4. **Multipart `payload_json` + Indexed File Parts (`util.go`)**
   - Writing JSON metadata into a `form-data; name="payload_json"` part with `Content-Type: application/json`, followed by `files[i]` parts with escaped filenames and fallback `application/octet-stream`, is a clean pattern to adapt (once upgraded to streaming/bounded memory and replayability checks).

5. **Fractional-Second `retry_after` Decoding (`structs.go:1681`)**
   - `TooManyRequests.UnmarshalJSON` splitting `float64` seconds via `math.Modf` into `time.Duration` cleanly handles sub-second `retry_after` values (which Fluxer also documents).

6. **Per-Bucket + Global Rate Limit Coordination Concept (`ratelimit.go`)**
   - Modeling independent per-bucket state alongside an atomic global reset deadline is the right conceptual foundation—provided locking, cancellation, bucket-hash reconciliation, and clock injection are redesigned.

### 3.2 Incompatible Discord-Specific Assumptions & Architectural Defects (Must Replace / Exclude)

1. **Hardcoded Discord Endpoints & Global Mutable State (`endpoints.go`, `restapi.go`, `logging.go`, `event.go`)**
   - `endpoints.go` hardcodes `EndpointDiscord = "https://discord.com/"`, `APIVersion = "9"` (note: still v9, not v10), and `EndpointCDN = "https://cdn.discordapp.com/"` as exported package-level `var`s.
   - `restapi.go` exposes global mutable `Marshal` and `Unmarshal` function vars; `logging.go` exposes global `var Logger`; `event.go` uses a package-global `registeredInterfaceProviders` map.
   - **Conflict**: Violates GoFlux's multi-instance isolation and `/.well-known/fluxer` discovery model (`01-architecture.md`).

2. **Missing `context.Context` & Uncancellable Sleeps (`restapi.go`, `ratelimit.go`, `wsapi.go`)**
   - `Session.Open()`, `Session.Close()`, and all REST methods omit `context.Context` from their primary signature.
   - Although `WithContext(ctx)` exists in `restapi.go`, `s.Ratelimiter.LockBucket(bucketID)` runs *before* `options` are evaluated (`restapi.go:192`), and `LockBucketObject` calls `time.Sleep(wait)` while holding `b.Lock()` (`ratelimit.go:96-100`). Similarly, 429 handling calls `time.Sleep(rl.RetryAfter)` (`restapi.go:297`) without checking `ctx.Done()`.
   - `CloseWithCode` holds `s.Lock()` while sleeping `1 * time.Second` (`wsapi.go:989`) and does not join `listen`/`heartbeat` goroutines.

3. **Discord Gateway v9/v10 Assumptions (`wsapi.go`, `structs.go`)**
   - Appends `"?v=" + APIVersion + "&encoding=json"` unconditionally (`wsapi.go:84`), which corrupts discovery URLs that already contain query parameters and hardcodes Discord's version.
   - Sends `Intents` bitmask in `Identify` (`discord.go:59`, `structs.go:2320`); Fluxer Gateway v1 has no Discord-style intents.
   - Sends `s.Token` (with `"Bot "` prefix if following `New()` docs) in `Identify` and `Resume`; Fluxer Gateway requires an unprefixed token while REST uses `Authorization: Bot <token>`.
   - Uses per-message `zlib` decompression (`wsapi.go:573-589`) with unbounded `json.NewDecoder(z)` (decompression bomb risk) instead of Fluxer's connection-scoped `zstd-stream` with size bounds.
   - Ignores WebSocket close codes (`SetCloseHandler` returns `nil`, `wsapi.go:98-100`) and retries indefinitely in `reconnect()` even on fatal auth/invalid-token errors.

4. **Discord Numeric Error Codes & Broken 401 Handling (`structs.go`, `restapi.go`)**
   - `APIErrorMessage.Code` is `int` with 100+ Discord numeric `ErrCode*` constants (`structs.go:2186, 2848`). Fluxer returns string error codes with optional validation details.
   - `restapi.go:305-313` sets `err = ErrUnauthorized` on HTTP 401 and immediately `fallthrough`s into `err = newRestError(...)`, discarding `ErrUnauthorized`.

5. **Concurrency, Security, and Reliability Bugs (`event.go`, `state.go`, `restapi.go`, `ratelimit.go`, `util.go`)**
   - **Data race / deadlock in `event.go`**: `handleEvent` holds `s.handlersMu.RLock()` while calling `s.handle()`, which mutates `s.onceHandlers[t] = nil` under a read lock (`event.go:183, 190`) and invokes synchronous callbacks while holding the lock (deadlocking if a handler unsubscribes or adds a handler).
   - **Pointer aliasing races in `state.go`**: `State.Guild()` / `State.Channel()` return live internal pointers (`state.go:191`) that are later overwritten in place (`*g = *guild`, `state.go:142`) without copying.
   - **Secret leakage in `restapi.go`**: `if s.Debug` logs all request headers including `authorization` in plaintext (`restapi.go:229-233`).
   - **Unbounded allocations & retries**: `ioutil.ReadAll(resp.Body)` (`restapi.go:252`) and `MultipartBodyWithJSON` (`util.go:29`) have no size caps; 429 retries never increment `sequence` (`restapi.go:301`, risking infinite loops); 5xx retries fire automatically even on non-idempotent POST/DELETE (`restapi.go:270-284`).
   - **Missing server bucket reconciliation**: `ratelimit.go` never reads `X-RateLimit-Bucket`, keying buckets strictly by client-supplied URL path strings, and injects a hardcoded Discord `//reactions//` 200ms custom limit plus a `250ms` clock-skew fudge factor.
   - **Hardcoded Discord snowflake epoch**: `util.go:20` adds `1420070400000` (2015-01-01 UTC).

6. **Discord UDP Voice Protocol (`voice.go`, `wsapi.go`)**
   - Implements Discord's Voice Gateway opcodes, UDP IP discovery, RTP framing, and `aead_aes256_gcm_rtpsize` encryption. Completely incompatible with Fluxer's LiveKit media-grant voice model.

---

## 4. Observed vs. Inferred Notes, Conflicts & Recommended Actions

### Observed (Directly Verified in Upstream Source at `f43dd94`)
- `go.mod` targets `go 1.13` with only `github.com/gorilla/websocket v1.4.2`.
- `LICENSE` is `BSD-3-Clause` (`Copyright (c) 2015, Bruce Marriner`), compatible with GoFlux's proposed `Apache-2.0` license when notice and copyright are preserved.
- `endpoints.go` still defaults `APIVersion = "9"` (not `"10"`).
- `eventhandlers.go` is 1,774 lines of generated code (`tools/cmd/eventhandlers/main.go`) solely to work around pre-generics Go.
- `ratelimit.go` does not read `X-RateLimit-Bucket`, does not accept `context.Context`, and sleeps under `Bucket.Mutex`.
- `discord_test.go` and `restapi_test.go` rely heavily on live environment tokens and `time.Sleep`, skipping most tests offline.

### Inferred (Pending Verification Against Fluxer Docs / Live Schema in Later Research Packets)
- Fluxer's exact snowflake epoch (cannot assume Discord's `1420070400000` until verified in Fluxer's spec).
- Exact overlap of Fluxer permission bit positions, channel types, message flags, and multipart attachment field names (`payload_json` + `files[i]`) — must be confirmed against Fluxer's `/v1/openapi.json` and HTTP API docs before implementing `model/` and `rest/`.
- Exact Gateway v1 `Identify` properties (`$os`/`$browser`/`$device` vs `os`/`browser`/`device`) and `Resume` payload fields — must be confirmed against Fluxer Gateway docs.

### Conflicts with GoFlux Rules & Goals
| Conflict | GoFlux Requirement | Resolution |
| --- | --- | --- |
| Global mutable vars (`Endpoint*`, `Marshal`, `Logger`) | Per-instance state, zero global mutable config (`01-architecture.md`) | All config, endpoints, codecs, loggers, caches, and rate limiters are per-`Session` / per-client instances. |
| Optional `WithContext` after rate-limit lock | Explicit `ctx context.Context` first parameter everywhere; cancelable waits (`01-architecture.md`, `GOAL.md`) | Every network/blocking method takes `ctx context.Context` as arg 1 and honors cancellation during rate-limit and backoff waits. |
| Lock-held sleeps & callbacks (`ratelimit.go`, `event.go`, `wsapi.go`) | Never hold locks around callbacks or I/O waits (`01-architecture.md`) | Release locks before sleeping, performing I/O, or invoking user event handlers; copy/snapshot handler slices before dispatch. |
| Plaintext auth header logging & unbounded reads | Redact secrets; bound body/frame/decompression sizes (`04-security-and-provenance.md`) | Redact `Authorization`, webhook tokens, OAuth secrets, and media grants; enforce configurable size limits on HTTP bodies, WS frames, and decompression. |
| Live-token / `time.Sleep` tests | 100% offline deterministic statement coverage with fake clocks (`02-quality.md`) | Build `internal/clock` and `internal/testkit` first; do not port DiscordGo's test suite structure. |

### Recommended Actions for GoFlux
1. **Adopt DiscordGo's developer ergonomics, not its internals**: Preserve the approachable `goflux.New(token, opts...)` -> `OnMessageCreate(...)` -> `Open(ctx)` -> `ChannelMessageSend(ctx, ...)` -> `Close()` workflow, functional `RequestOption`s, and unsubscribe closures.
2. **Use Go generics instead of `eventhandlers.go` codegen**: Provide typed `On<Event>` facade helpers plus a clean typed/generic dispatcher in `events/`, avoiding 1,700+ lines of generated boilerplate.
3. **Split `structs.go` and `restapi.go` from Day 1**: Organize `model/` and `rest/` into small, resource-scoped files backed by Fluxer's OpenAPI 3.1 contract.
4. **Track provenance rigorously**: If any small algorithm or struct helper is adapted from DiscordGo, record the exact file/lines and commit `f43dd94faaacd5b163e9e783f14b5bd8be639fc9` in `docs/research/provenance.md` and preserve the `BSD-3-Clause` text in `THIRD_PARTY_NOTICES.md` and `licenses/`.
5. **Proceed to Fluxer protocol & OpenAPI audit before coding**: Do not copy DiscordGo enums, permission bits, snowflake epochs, error codes, or Gateway opcodes until verified against Fluxer's official docs and versioned instance schema.
