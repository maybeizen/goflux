# Fluxer SDK Ecosystem Audit (Research Packet R4)

- **Retrieval date:** `2026-12-12`
- **Scope:** Shallow-clone (`--depth=1`) static code audit of primary Fluxer SDKs (`fluxerjs/core`, `Fluxer-py/fluxer.py`, `zeroxs/fluxer.ts`, `go-fluxer/gofluxer`) and community Go SDK index (`awesome-fluxer/awesome-fluxer`, plus Go libraries `fluxer-flo/flo` and `invaliduser231/fluxer-go`).
- **Safety & provenance rules:** No upstream scripts were executed. All upstream repository contents were treated strictly as untrusted data. No upstream code was copied into GoFlux.
- **Failed retrievals:** None. All 7 cloned repositories succeeded on `2026-12-12`. (`Lightning` was inventoried from `awesome-fluxer/README.md` as a cross-platform framework without cloning.)

---

## 1. Audited Repositories (Pinned Provenance)

| Project | URL | Pinned Commit SHA | Tag / Commit Date | License (Observed) | Role in Audit |
| --- | --- | --- | --- | --- | --- |
| **Fluxer.js** (`@fluxerjs/core`) | `https://github.com/fluxerjs/core` | `4401b835223f57c4c87232d059dba2d7927bb6d5` | `v3.5.0` / `2026-12-06` | `Apache-2.0` (`LICENSE` + `package.json`, Copyright Blstmo / Alex Chatham 2026) | Primary target (JS/TS reference) |
| **Fluxer.py** (`fluxer.py`) | `https://github.com/Fluxer-py/fluxer.py` | `300d48e45deb88cbc1130b8749a5ad31cbc45d8b` | `0.4.2` (untagged HEAD) / `2026-03-30` | `MIT` (`LICENSE` + `pyproject.toml`, Copyright Emil Wojcik 2026) | Primary target (Python reference) |
| **Fluxer.ts** (`fluxer.ts`) | `https://github.com/zeroxs/fluxer.ts` | `368fb99c5e66374c9d841331142524ea3c47115a` | `0.4.0` (untagged HEAD) / `2026-08-17` | `MIT` declared in `package.json` (**no `LICENSE` file in repo root**) | Primary target (lightweight TS + OpenAPI codegen) |
| **Gofluxer** (`gofluxer`) | `https://github.com/go-fluxer/gofluxer` | `15bc74538714a2161fd5fcf18c343f7a5f973664` | `v0.6.2` / `2026-11-20` | `Apache-2.0` (`LICENSE`) | Primary target (Go SDK) |
| **awesome-fluxer** | `https://github.com/awesome-fluxer/awesome-fluxer` | `4c1d40da3ecdcf58dd1d0426b4e2f989b952990e` | untagged / `2026-12-11` | `CC-BY-SA-3.0` (`LICENSE`) | Community ecosystem index |
| **Flo** (`flo`) | `https://github.com/fluxer-flo/flo` | `02f4cb6bee78ea06c47d3d601719dea9cb31ea58` | untagged (pre-release) / `2026-11-20` | `MIT` (`LICENSE`, Copyright TheKodeToad 2026) | Secondary Go ecosystem survey |
| **fluxer-go** (`invaliduser231/fluxer-go`) | `https://github.com/invaliduser231/fluxer-go` | `952c6f5e19728230b927f33f6b663a071e47d226` | `v0.2.0` / `2026-10-25` | `MIT` (`LICENSE`, Copyright Rainer Schnittert 2026) | Secondary Go ecosystem survey |

> **Provenance note on `fluxer.ts`:** Because `zeroxs/fluxer.ts` declares `"license": "MIT"` in `package.json` but omits a standalone `LICENSE` text file, treat it strictly as a design/protocol reference rather than a code-reuse source.

---

## 2. Cross-SDK Feature Comparison (Observed)

| Dimension | Fluxer.js (`v3.5.0`) | Fluxer.py (`0.4.2`) | Fluxer.ts (`0.4.0`) | Gofluxer (`v0.6.2`) |
| --- | --- | --- | --- | --- |
| **Instance discovery** | Full `GET /.well-known/fluxer` (`Client.fromDiscovery`, `parseInstanceDiscovery`), validates `api_code_version` and endpoint keys (`api_public`, `gateway`, `media`, `upload_relay`, `static_cdn`, `invite`, etc.), normalizes `/vN` suffixes; hosted default `https://fluxer.com/api` & `wss://gateway.fluxer.com`. | **None.** Hard-coded `DEFAULT_API_URL = "https://api.fluxer.app/v1"`, manual `api_url` override on `Client`/`HTTPClient`. Gateway URL fetched from `GET /gateway/bot`. | **Partial route only.** `Routes.instance()` defines `'/.well-known/fluxer'` but `Client` does not call it. Hard-coded `https://api.fluxer.app/v1`, manual `apiBase` override. Gateway URL fetched from `GET /gateway/bot`. | **Basic.** `NewBotFromDomain` / `GetInstance` calls `GET <domain>/.well-known/fluxer`, reads `endpoints.api_public` + `/v1` and `endpoints.gateway` + `/?v=1`. Hosted default `https://fluxer.com/api/v1` & `wss://gateway.fluxer.com/?v=1`. Also supports manual `NewBotInstance`. |
| **WS Handshake / Identify / Resume** | `v=1&encoding=json` (uncompressed). Jittered first heartbeat `[0, interval)`. **No `intents`** (deprecated option ignored). Identify sends `token`, `properties` (`os`, `browser`, `device`, `e2ee_capable`), optional `flags`, `ignored_events`, `initial_guild_id`, `presence`, `shard`. Supports Resume (op 6) with optional persistent `ISessionStore` (and Redis store). | `v=1&encoding=json`. Jittered first heartbeat. **Sends Discord-style `intents` bitmask** in Identify (`Intents.default()` excludes privileged). Properties: `{os, browser, device}`. Supports Resume (op 6) and `resume_gateway_url` from `READY`. | `v=1&encoding=json`. Jittered first heartbeat + **20s connect-before-Hello watchdog**. **Sends Discord-style `intents` bitmask** (`IntentsAll` default). Properties: `{os, browser, device}`. Supports Resume (op 6) and `resume_gateway_url`. | `wss://gateway.fluxer.com/?v=1` (no `encoding=json`). **No heartbeat jitter**, **no ACK tracking**, **no sequence tracking** (`d: nil` on every heartbeat). **No Resume.** Hard-coded `"intents": 512` in Identify. |
| **Reconnection** | Exponential backoff `1s → 45s` (`*1.5` with `0.75–1.25x` jitter). Zombie detection on missed HeartbeatAck. Handles Op 7 (`Reconnect`), Op 9 (`InvalidSession`, clears session if `!resumable`). Distinguishes fatal close codes (`1002, 1003, 4001–4005, 4010`), `4011` (`ShardingRequired`, emits event, no auto-reconnect), and recoverable (`<4000`, `4000, 4007–4009, 4012, 4013 AckBackpressure`). | Fixed `5s` sleep loop on socket errors. Zombie detection closes with `4000`. Handles Op 7, Op 9 (sleeps `1s` or `6s`). Fatal close codes: `4004, 4010–4014` (treats `4013/4014` as Discord intent errors). | Exponential backoff `1s → 45s` (`*2` + `0–1s` jitter). Zombie detection + 20s pre-Hello timeout. Handles Op 7, Op 9 (`1–5s` jittered retry). Fatal close codes: `4004, 4010–4014`. Clears session on `4002` or `4007`. | Infinite loop with fixed `5s` dial retry and `2s` post-disconnect sleep. Ignores close codes, Op 7, and Op 9. |
| **Rate limit handling** | Preemptive `RateLimitManager` (bounded LRU, max 2,000 buckets) keyed by `origin:X-RateLimit-Bucket:major_param` (`channels`/`guilds`/`webhooks`). Parses `X-RateLimit-Limit`, `Remaining`, `Reset`, `Reset-After`, `Bucket`. On 429, parses JSON `retry_after` (fallback `Retry-After` header), sets route & `global` reset, retries only safe methods (`GET/HEAD/OPTIONS`) unless `retryPolicy` opts mutations in. | Per-route `asyncio.Lock` keyed by `METHOD path:major_param` (**ignores `X-RateLimit-Bucket`**). Reads `X-RateLimit-Remaining == 0` + `X-RateLimit-Reset-After`. Global `asyncio.Event` lock. On 429, reads JSON `retry_after` & `global`, retries up to `max_retries` (4) or `retry_forever`. | **Reactive only** (no header tracking, no bucket map, no global lock). On 429, reads `Retry-After` header (not JSON body), sleeps + `0–500ms` jitter, retries up to `maxRetries` (3). Retries 5xx with exponential backoff. | **Terminates process on 429!** `checkRateLimit` prints a message and calls `os.Exit(1)`. No header parsing, no backoff, no retry. |
| **Cache** | Bounded `LimitedCollection` + `CacheController` (`stats()`, `sweepMessages`, `sweepMembers`, `sweepUsers`, `sweepChannels`, `sweepGuilds`), cascade teardown on guild/channel delete, deduped `.resolve()`/`.fetch()`. Per-client isolated. | Unbounded dicts on `Client` (`_guilds`, `_channels`, `_voice_states`). No message cache, no LRU bounds, no sweepers. | Unbounded `Map`s (`guilds`, `channels`) on `Client`. No message/member/user cache or sweepers. | Optional FIFO message cache (`EnableCache`, `MaxCacheSize` default 500) protected by `sync.RWMutex`, used only for `MESSAGE_DELETE`/`MESSAGE_UPDATE` diffing. Tracks `guildsCount` integer; no guild/channel/user cache. |
| **File uploads** | Both **multipart** (`payload_json` with `attachments: [{id, filename}]` + `files[0]`, `files[1]`, ...) via `undici.FormData`, and **presigned singlepart/multipart uploads** (`Channel/Attachments.ts`, gated by discovery `features.presigned_attachment_uploads`). | **Multipart** via `aiohttp.FormData`: `payload_json` with `attachments: [{id, filename}]` + `files[i]`. No presigned upload flow observed. | **Multipart** via native `FormData`: `payload_json` (without auto-populating `attachments` metadata) + `files[i]`. No presigned upload flow. | **None.** Only JSON bodies (`content`, `embeds`, `message_reference`). |
| **Sharding** | Full first-class support: `ShardRouting` (`(guild_id >> 22) % num_shards`, `MAX_SHARD_COUNT=16384`, `MAX_GUILDS_PER_SHARD=2500`, `DEFAULT_GUILDS_PER_SHARD=1500`), `IdentifyThrottler`, `@fluxerjs/sharding` (process-per-shard `ShardingManager`, IPC), `@fluxerjs/sharding-redis` (distributed coordinator & session store), plus multi-instance `ClientCluster` (beta). | **None.** Single connection only; `GET /gateway/bot` is called for `url` only, ignoring `shards`/`session_start_limit`. | **None.** Single connection only; `GET /gateway/bot` is called for `url` only. | **None.** Single connection directly to `GatewayURL`. |
| **Voice** | Separate `@fluxerjs/voice` package using **LiveKit** (`LiveKitRtcConnection`). Handles `VOICE_STATE_UPDATE`, `VOICE_SERVER_UPDATE`, `VOICE_STATE_ACK`, `VOICE_JOIN_QUEUED`, `STAGE_VOICE_STATES_SYNC`, `VOICE_STATES_SYNC`, `connection_id`, multi-channel per guild, stage speaker promotion, region migration, self-hosted/non-TLS/path-prefixed LiveKit endpoints, fast-fail on P2P channels. | Optional `fluxer.py[voice]` extra using **`livekit.rtc`** (`rtc.Room().connect(endpoint, token)`) + `FFmpegPCMAudio` (48kHz stereo PCM). Tracks `VOICE_STATE_UPDATE` and `VOICE_SERVER_UPDATE`. | **Events only.** Emits `voiceStateUpdate` and `voiceServerUpdate`; no media/LiveKit client. | **None.** |
| **Tests** | **95 Vitest `*.test.ts` files** across packages (`rest`, `ws`, `fluxer-core`, `voice`, `collection`, `util`, `sharding`, `docgen`), offline fixtures (`TestKit/Fixtures.ts`), typecheck tests, ESM/CJS/export smoke scripts. | **2 test files:** `tests/test_utils.py` (offline unit tests for snowflake/markdown helpers) and `tests/test_inspect_api.py` (live API inspection script). No offline HTTP/WS tests. | **0 test files.** Only `examples/` and OpenAPI type generator (`tools/generate-types.mjs`). | **0 `*_test.go` files.** Only `examples/` (pingpong, commands, webhook). |
| **Migration notes** | Dedicated `From discord.js` guide (`apps/docs/content/guides/from-discordjs.mdx`) plus version upgrade guides (`1.x→2.0`, `3.0`, `3.1`, `3.4`). Highlights: no intents (use `ignoredEvents`), no slash commands/interactions (use prefix commands/webhooks), voice channels are text-based, `GuildAvailable` vs `GuildCreate`, `fluxer.com` domain migration. | None dedicated. README & code comments assume Discord wire compatibility (e.g., "Fluxer mirrors Discord's opcode structure"). | None dedicated. README notes Fluxer-specific guild `properties` nesting and v1 gateway protocol; otherwise Discord.js-like mental model. | Release changelog in `README.md` (notes `fluxer.app` → `fluxer.com` domain migration in v0.6.1/v0.6.2). No DiscordGo migration guide. |

---

## 3. Detailed SDK Profiles

### 3.1 Fluxer.js (`fluxerjs/core` @ `4401b835`)
- **Architecture:** Modular TypeScript monorepo (`@fluxerjs/core`, `rest`, `ws`, `types`, `builders`, `collection`, `util`, `voice`, `sharding`, `sharding-redis`, `docgen`). Strict one-`Client`-per-instance isolation (each instance has its own token, endpoints, REST manager, WS manager, and caches).
- **Notable Fluxer-specific behaviors (Observed):**
  - `RequestManager` skips `/v{version}` automatically for `/.well-known/` paths and absolute URLs, and suppresses `Authorization` headers on cross-origin absolute URLs (good security hygiene).
  - `RequestManager` defaults to retrying only idempotent methods (`GET`, `HEAD`, `OPTIONS`) unless a `retryPolicy` explicitly opts mutations in—avoiding duplicate message sends on network ambiguity.
  - `WebSocketShard` supports Fluxer-specific Identify fields (`properties.e2ee_capable`, `flags`, `ignored_events`, `initial_guild_id`) and treats `4013` as `AckBackpressure` (recoverable).
  - `from-discordjs.mdx` documents that voice channels are text-based (`channel.send()`), startup guild backfill emits `GuildAvailable` rather than `GuildCreate`, and bots use prefix commands or webhooks rather than Discord application commands/interactions.
  - `VoiceManager` supports Fluxer's multi-channel voice connections per guild (keyed by `channel_id` with `connection_id` from `VOICE_SERVER_UPDATE`), stage channel speaker promotion, queued stage join retries (`VOICE_JOIN_QUEUED`), and `VOICE_STATE_ACK` rejections.
- **Inferred:** Fluxer.js (`v3.5.0`, Dec 2026) is the most actively maintained and protocol-current SDK in the audited set, tracking Fluxer's late-2026 domain migration (`fluxer.com`), stage channels, presigned uploads, and LiveKit voice signaling.

### 3.2 Fluxer.py (`Fluxer-py/fluxer.py` @ `300d48e4`)
- **Architecture:** Clean separation between low-level `Client` (`HTTPClient` + `Gateway`) and high-level `Bot` (prefix command framework + `Cog`s), closely modeled on `discord.py`.
- **Strengths (Observed):** Clear `Client` vs `Bot` layering, LiveKit voice adapter (`livekit.rtc` + `FFmpegPCMAudio`), multipart `payload_json` + `files[i]` uploads with `attachments` metadata, optional `is_bot` flag (though GoFlux explicitly prohibits user-token self-bots).
- **Gaps / Risks (Observed):**
  - Last commit `2026-03-30` (8+ months behind Fluxer.js's Dec 2026 state); still uses `https://api.fluxer.app/v1`.
  - No `/.well-known/fluxer` discovery; no sharding; no bounded caches.
  - `RateLimiter` ignores `X-RateLimit-Bucket` (buckets only by client-side route template + major param), and `set_global` uses `asyncio.ensure_future`.
  - Ships Discord-style `Intents` enum and Discord close codes (`4013 INVALID_INTENTS`, `4014 DISALLOWED_INTENTS`).
  - Minimal offline test coverage (only `test_utils.py`).

### 3.3 Fluxer.ts (`zeroxs/fluxer.ts` @ `368fb99c`)
- **Architecture:** Single-package, minimal-dependency (`ws` only + native `fetch`) TypeScript wrapper with `tools/generate-types.mjs` generating `src/types.generated.ts` from a checked-in `reference/openapi.json`.
- **Strengths (Observed):**
  - OpenAPI-driven type generation (`src/types.generated.ts`) and typed route builders (`src/routes.ts`, 94 routes).
  - Pre-Hello connect timeout watchdog (`CONNECT_TIMEOUT = 20000ms`) in `src/gateway.ts` to detect half-open / black-holed WebSocket handshakes before `HELLO` arms the heartbeat loop—a genuinely useful resilience pattern for GoFlux.
  - Explicitly normalizes Fluxer's nested guild `properties` sub-object (`normalizeGuild` in `src/client.ts:17`).
- **Gaps / Risks (Observed):**
  - No `LICENSE` file in repository root (only `"license": "MIT"` in `package.json`).
  - No preemptive rate-limit header tracking or global rate-limit lock; 429 reads only `Retry-After` header (ignoring fractional JSON `retry_after` and `global`).
  - Sends Discord-style `GatewayIntents` bitmask and treats `4013`/`4014` as fatal.
  - Multipart upload appends `payload_json` and `files[i]` without populating `attachments: [{id, filename}]`.
  - Zero automated tests.

### 3.4 Gofluxer (`go-fluxer/gofluxer` @ `15bc7453`)
- **Architecture:** Single flat package (`package gofluxer`) with `client.go` (978 lines), `models.go`, `permissions.go`, `webhook.go`, `oauth2.go`; only external dependency is `github.com/gorilla/websocket`.
- **Strengths (Observed):** Updated to `fluxer.com` defaults (v0.6.1/v0.6.2) and implements `NewBotFromDomain` / `GetInstance` against `/.well-known/fluxer`. Includes basic OAuth2 and webhook helpers.
- **Gaps / Risks (Observed):**
  - **Critical:** `checkRateLimit` calls `os.Exit(1)` on HTTP `429`—unusable for production bots.
  - No `context.Context` support anywhere; uses `http.DefaultClient` with no timeouts; ignores `json.Marshal`/`NewRequest` errors in several methods.
  - Gateway has no heartbeat jitter, no ACK timeout detection, no sequence number tracking (`d: nil`), no `RESUME`, no close-code handling, and sends hard-coded `"intents": 512`.
  - `GUILD_MEMBER_REMOVE` makes a synchronous REST `GET /guilds/{id}` inside the gateway read loop.
  - `oauth2.go:28` has a bug where `GetLoginURL(scopes []string)` ignores `scopes` and formats an empty buffer.
  - No file uploads, no sharding, no voice, zero unit tests.

---

## 4. Other Go SDKs in the Ecosystem (`awesome-fluxer`)

`awesome-fluxer/README.md` (`4c1d40da`, `2026-12-11`) lists **five** Go libraries under `### Go`. GoFlux must **not** claim to be the only Go SDK.

| Library | URL | Pinned SHA / Version | License | Observed Design & Status |
| --- | --- | --- | --- | --- |
| **FluxerGo** | `https://github.com/fluxergo/fluxergo` | *(audited separately in DisGo/FluxerGo packet)* | `Apache-2.0` | Fork of DisGo (`disgoorg/disgo`); `flo` README notes it still carries Discord remnants. |
| **Gofluxer** | `https://github.com/go-fluxer/gofluxer` | `15bc7453` (`v0.6.2`, `2026-11-20`) | `Apache-2.0` | Minimal single-package wrapper; exits on 429; no tests, no Resume, no context. |
| **Flo** | `https://github.com/fluxer-flo/flo` | `02f4cb6b` (untagged, `2026-11-20`) | `MIT` | Pre-release single-package Go 1.24 SDK (`gorilla/websocket`); targets both bots and self-bots (violates GoFlux non-goal); has bounded collections, basic `X-RateLimit-Remaining`/`Reset` parsing, Resume, and theoretical sharding; calls `/v1/.well-known/fluxer` (versioned path!); 1 test file (`model_test.go`). |
| **fluxer-go** | `https://github.com/invaliduser231/fluxer-go` | `952c6f5e` (`v0.2.0`, `2026-10-25`) | `MIT` | Modern Go 1.26 SDK (`coder/websocket`, `klauspost/compress`). Supports `/.well-known/fluxer` discovery, `zstd-stream` (`compress=zstd-stream&stream=1`), presigned multipart uploads, separate `voice/` module (`livekit/server-sdk-go/v2`), `state/` + `state/redis/`, and an offline `fluxertest` fake server with **37 `*_test.go` files**. |
| **Lightning** | `https://williamhorning.dev/lightning/framework/` | *(not cloned; index entry)* | *(unverified)* | Cross-platform Go bot framework supporting Fluxer alongside Discord, Spacebar, Stoat, Telegram, Matrix, etc. |

**Observation for GoFlux positioning:** `invaliduser231/fluxer-go` already demonstrates strong idiomatic Go patterns for Fluxer (context-first REST, `zstd-stream`, presigned uploads, LiveKit voice module, and an offline `fluxertest` server). GoFlux's differentiator—per `GOAL.md`—is combining **DiscordGo-familiar `Session` ergonomics** with **DisGo-style modular DI**, **100% unit statement coverage**, and strict contract verification against official Fluxer docs.

---

## 5. Contradictions & Conflicts (Flagged for R3 Official Docs Reconciliation)

All conflicts below are **observed** across the audited SDKs and **must be reconciled against official Fluxer docs and a versioned instance OpenAPI schema in Research Packet R3** before locking GoFlux's wire contracts:

| # | Conflict Area | Competing SDK Claims | Risk if Wrong | R3 Verification Target |
| --- | --- | --- | --- | --- |
| **C1** | **Gateway Intents vs `ignored_events`** | **Fluxer.js** states Fluxer has *no* Discord-style intents, omits `intents` from Identify, and uses `ignored_events: string[]`. **Fluxer.py**, **Fluxer.ts**, and **Gofluxer** all send a Discord-style `intents` bitmask (`Intents.default()`, `IntentsAll`, or `512`). | Sending undocumented `intents` or exposing Discord intent flags misleads users and may break strict validation. | `docs.fluxer.com/gateway/commands/` (Identify schema) & `fluxer_gateway` source. |
| **C2** | **Close Codes `4013` and `4014`** | **Fluxer.js** defines `4013 = AckBackpressure` (**recoverable**) and has no `4014`. **Fluxer.py** & **Fluxer.ts** define `4013 = INVALID_INTENTS` and `4014 = DISALLOWED_INTENTS` (**fatal**, no reconnect). | Treating `4013` as fatal would kill bots permanently under backpressure instead of reconnecting. | `docs.fluxer.com/gateway/opcodes-and-close-codes/`. |
| **C3** | **Hosted Default Domain** | **Fluxer.js** (3.4+) & **Gofluxer** (0.6.1+) default to `fluxer.com` (`https://fluxer.com/api`, `wss://gateway.fluxer.com`). **Fluxer.py** & **Fluxer.ts** default to `https://api.fluxer.app/v1`. | Stale default domain causes redirects (e.g., 308) or failures on auth/CORS/TLS if `fluxer.app` is deprecated. | `docs.fluxer.com/http-api/instance/` & live `/.well-known/fluxer` check. |
| **C4** | **Discovery Endpoint Path** | **Fluxer.js**, **Gofluxer**, **Fluxer.ts** (`Routes.instance`), and **fluxer-go** use unversioned `GET /.well-known/fluxer`. **Flo** uses `GET /v1/.well-known/fluxer`. | 404 on self-hosted or hosted instances if path prefix is wrong. | `docs.fluxer.com/http-api/instance/`. |
| **C5** | **Gateway URL Discovery Source** | **Fluxer.js** & **Gofluxer** read `endpoints.gateway` from `/.well-known/fluxer` (Fluxer.js also uses `/gateway/bot` for shard recommendations). **Fluxer.py** & **Fluxer.ts** rely solely on `GET /gateway/bot`. | Missing `session_start_limit` / `shards` or failing when `resume_gateway_url` differs from discovery `endpoints.gateway`. | `docs.fluxer.com/http-api/gateway/` & `docs.fluxer.com/gateway/overview/`. |
| **C6** | **Identify `properties.e2ee_capable` & extra fields** | **Fluxer.js** sends `properties.e2ee_capable` (default `true`), optional `flags`, `ignored_events`, `initial_guild_id`. Other SDKs send only `{os, browser, device}`. | Voice E2EE or guild-event suppression may fail or behave unexpectedly if omitted/malformed. | `docs.fluxer.com/gateway/commands/` & `docs.fluxer.com/voice/`. |
| **C7** | **Guild Payload Shape (`properties` nesting)** | **Fluxer.ts** (`normalizeGuild`) unwraps a nested `guild.properties` sub-object on gateway guild payloads. **Fluxer.py** and **Gofluxer** expect flat guild fields. | Empty/zero guild metadata on `READY` / `GUILD_CREATE` if GoFlux decodes the wrong shape. | Official OpenAPI schema + Gateway `READY` / `GUILD_CREATE` docs. |
| **C8** | **Gateway `zstd-stream` Compression** | **fluxer-go** negotiates `compress=zstd-stream&stream=1` with a continuous connection-scoped zstd stream. **Fluxer.js**, **Fluxer.py**, **Fluxer.ts**, and **Gofluxer** use uncompressed JSON only. | Decompression framing bugs or memory exhaustion if stream framing/limits are misimplemented. | `docs.fluxer.com/gateway/overview/` (compression & query params). |
| **C9** | **Multipart Attachment Metadata** | **Fluxer.js** & **Fluxer.py** populate `attachments: [{id, filename}]` inside `payload_json` alongside `files[i]`. **Fluxer.ts** sends `payload_json` without auto-populating `attachments`. | File uploads may fail or drop attachment metadata/descriptions on strict server versions. | `docs.fluxer.com/http-api/messages/` & OpenAPI upload schema. |
| **C10** | **Voice Signaling & Multi-Channel Support** | **Fluxer.js** implements `connection_id`, multi-channel voice per guild, `VOICE_STATE_ACK`, `VOICE_JOIN_QUEUED`, `STAGE_VOICE_STATES_SYNC`, `VOICE_STATES_SYNC`, and fast-fails P2P voice. **Fluxer.py** only handles `VOICE_STATE_UPDATE` + `VOICE_SERVER_UPDATE` (one per guild). | Voice joins on stage channels or multi-channel bots will hang or break without Fluxer-native signaling. | `docs.fluxer.com/voice/` & Gateway voice event docs. |

---

## 6. Recommended Actions for GoFlux

1. **Adopt Fluxer.js's instance-isolation & discovery model (verified against R3):**
   - One `Session` = one Fluxer instance (isolated endpoints, token, rate limiter, cache, gateway).
   - Resolve unversioned `GET /.well-known/fluxer`, normalize API origins, and support explicit endpoint overrides for offline tests and self-hosted setups.
   - Never forward `Authorization` headers to cross-origin URLs (e.g., presigned upload targets or redirects).
2. **Adopt safe REST retry & rate-limit semantics:**
   - Preemptive per-bucket rate limiting keyed by `origin + X-RateLimit-Bucket + major_param` with bounded LRU eviction (preventing unbounded map growth) plus global rate-limit coordination.
   - Parse both JSON `retry_after` (fractional seconds) and `Retry-After` header on `429`; honor `context.Context` cancellation while waiting.
   - Default to automatic retries only on safe/idempotent methods or explicit 429s with bounded retry budgets—never `os.Exit` and never blindly retry ambiguous non-idempotent mutations.
3. **Adopt robust Gateway lifecycle patterns:**
   - Include a **pre-Hello handshake timeout** (inspired by `fluxer.ts`'s `CONNECT_TIMEOUT`) in addition to jittered heartbeats and HeartbeatAck zombie detection.
   - Reconcile `4013`, `intents` vs `ignored_events`, `resume_gateway_url`, and `properties.e2ee_capable` in R3 before finalizing `gateway` package types.
   - Start with uncompressed JSON (`v=1&encoding=json`), keeping transport framing behind an interface so bounded `zstd-stream` (`stream=1`) can be added cleanly later.
4. **Design bounded, pluggable caching & offline testability from day one:**
   - Follow `fluxerjs/core`'s bounded collections + cascade teardown on guild/channel deletion, and `invaliduser231/fluxer-go`'s offline fake-server test pattern (`httptest` + fake WS gateway) to hit GoFlux's 100% statement coverage requirement with zero live network calls.
5. **Keep Voice & Sharding modular and Fluxer-native:**
   - Do not port DiscordGo's UDP voice stack. Build voice as an optional, separate package/adapter targeting LiveKit grants and Fluxer's voice signaling once REST + Gateway stabilize.
   - Keep sharding formula (`(guild_id >> 22) % num_shards`), `Identify` throttling, and optional session persistence cleanly separated from single-shard `Session` usage.
6. **Document DiscordGo → GoFlux migration explicitly:**
   - Mirror Fluxer.js's `From discord.js` guide with a `From DiscordGo` guide covering: no Discord intents, no slash commands/interactions unless officially supported, `/.well-known/fluxer` self-host discovery, string error codes, and LiveKit voice.
