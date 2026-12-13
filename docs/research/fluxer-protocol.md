# Fluxer Official API & Protocol Audit (Research Packet R3)

> **Audit date:** 2026-12-12 (UTC retrieval timestamps: 2026-12-13T02:22Z)
> **Scope:** Official Fluxer documentation (`docs.fluxer.com`), hosted instance discovery (`/.well-known/fluxer`), hosted OpenAPI 3.1.0 specification, and `fluxerapp/fluxer` repository metadata.
> **Provenance & license compliance:** All findings below are derived from official public docs and live metadata. No AGPL-3.0 server code or OpenAPI-generated code has been copied into this repository.

---

## 0. Upstream Artifacts, Versions, and Provenance

| Artifact / Source | URL | Version / Revision | License | Retrieval / Checksum |
| --- | --- | --- | --- | --- |
| Hosted Instance Discovery | `https://fluxer.com/.well-known/fluxer` (and `https://fluxer.app/.well-known/fluxer` -> 308 -> `https://api.fluxer.app/.well-known/fluxer`, byte-identical) | Server `2026.1212.230836`, `api_code_version: 1` | N/A (public JSON metadata) | Retrieved 2026-12-12; `ETag: "9cefd341693940ec95ed8f8357d1b7f943875035bcfdee1263bb52be244d4eec"` |
| Hosted OpenAPI 3.1.0 Spec | `https://fluxer.com/api/v1/openapi.json` (discovered via `endpoints.api_public` + `/v1/openapi.json`) | `openapi: 3.1.0`, `info.version: 1.0.0`, `X-Fluxer-Version: 2026.1212.230836` | **`AGPL-3.0`** (`https://www.gnu.org/licenses/agpl-3.0.html`) | Retrieved 2026-12-12; 1.6 MiB; 386 paths, 476 operations, 802 schemas; SHA-256: `2b553951720ec30b23056e71f77a739e5ebfa82710321ecdd7d1d8e9e00dd8a6` |
| Official Server Repo | `https://github.com/fluxerapp/fluxer` | `main` HEAD `c486c52f73b3b124da8f0fb2225cfbbf8554ab2d` (2026-12-13T00:59:23Z); latest gateway release tag `fluxer-gateway@2026.1213.3448` (`4e7650e8ec62e8251af921b8bc6c556f5df35de2`) | **`AGPL-3.0`** (`AGPL-3.0-or-later`) | Reference only; **never copy server code or generate code directly from the AGPL-3.0 OpenAPI document** without explicit owner/legal review. |
| Official Docs | `https://docs.fluxer.com/` (`/http-api/instance/`, `/authentication/`, `/http-api/errors/`, `/topics/rate-limits/`, `/gateway/overview/`, `/gateway/commands/`, `/gateway/opcodes-and-close-codes/`, `/gateway/limits-and-rate-limits/`, `/gateway/events/`, `/gateway/event-filtering/`, `/gateway/threads/`, `/http-api/gateway/`, `/voice/`, `/http-api/permissions/`) | Live docs matching `2026.1212.230836` | Official documentation | Retrieved 2026-12-12 (all returned HTTP 200) |

> **Important License Finding:** `openapi.json` explicitly declares `"license": {"name": "AGPL-3.0", "url": "https://www.gnu.org/licenses/agpl-3.0.html"}`. GoFlux (proposed Apache-2.0) must treat `openapi.json` strictly as a protocol reference specification and author its Go types, route definitions, and tests independently — never commit `openapi.json` into the repository or run codegen from it into shipped packages without explicit owner sign-off.

---

## 1. Instance Discovery (`/.well-known/fluxer`)

### Discovery Endpoint & Hosted Defaults

- **Canonical discovery path:** `GET /.well-known/fluxer` on the target instance origin (unauthenticated; also listed in OpenAPI under `Instance`).
- **Note on `/v1/instance`:** `GET https://api.fluxer.app/v1/instance` and `GET https://fluxer.com/api/v1/instance` both return `404 NOT_FOUND`. Instance discovery is exclusively served at `/.well-known/fluxer` (with custom guild badges paginated via `GET /v1/instance/badges`).
- **Redirect behavior:** `https://fluxer.app/.well-known/fluxer` returns `308 Permanent Redirect` to `https://api.fluxer.app/.well-known/fluxer`. `https://fluxer.com/.well-known/fluxer` returns `200 OK` directly with `ETag` and `Last-Modified`. GoFlux's discovery client should support following safe HTTPS redirects (never forwarding credentials on discovery or cross-origin redirects) and honor explicit `WithInstanceURL` / `WithAPIBaseURL` overrides.
- **Exact URL preservation:** Official docs state: *"Each value is an absolute URL. Use it exactly as published, including its scheme and port."* (And preserve any path prefix or query parameters.)

### Observed Hosted `endpoints` Object (`fluxer.com` / `fluxer.app`, 2026-12-12)

| Field | Hosted Value | Purpose |
| --- | --- | --- |
| `api_public` | `https://fluxer.com/api` | **Public API base URL for bots and third-party clients.** Append `/v1/...` (e.g. `https://fluxer.com/api/v1/users/@me`, `https://fluxer.com/api/v1/openapi.json`). |
| `api` / `api_client` | `https://web.fluxer.app/api` | Official client API base URL (bots must use `api_public`, not `api_client`). Note: `openapi.json` `servers[0].url` currently reports `https://web.fluxer.app/api/v1`, so bots must rely on `endpoints.api_public` rather than OpenAPI's `servers`. |
| `gateway` | `wss://gateway.fluxer.com` | Gateway WebSocket URL (`ws` or `wss`). Bots may also obtain the URL + recommended shard count from `GET /v1/gateway/bot`. |
| `media` | `https://fluxerusercontent.com` | Media Proxy base URL (stored objects, signed external media). |
| `upload_relay` | `https://uploads.fluxer.app` | Optional attachment upload relay base URL. |
| `static_cdn` | `https://fluxerstatic.com` | Static asset CDN base URL. |
| `invite` | `https://fluxer.gg` | Invite link base URL. |
| `gift` | `https://fluxer.gift` | Gift link base URL. |
| `marketing` / `webapp` | `https://fluxer.com` | Marketing site & web app base URLs. |
| `admin` | `https://admin.fluxer.app` | Admin UI base URL. |
| `api_transport` / `docs` | *(optional, omitted in hosted)* | Desktop-only transport override / docs URL when configured. |

### Top-Level Discovery Schema (`WellKnownFluxerResponse`)

Key fields documented and observed:
- `api_code_version` (`int`, currently `1`): Incremented when clients must change behavior.
- `version` (`string`, optional, e.g. `"2026.1212.230836"` or `"dev"`): Server release version (also echoed in `X-Fluxer-Version` response header).
- `codename` (`string`, optional): Protocol generation codename.
- `endpoints`: Service URLs object (above).
- `captcha`: `{ "provider": "altcha" | "none" }`.
- `features`: Instance-wide capability switches, including:
  - `voice_enabled` (`bool`, hosted `true`)
  - `self_hosted` (`bool`, hosted `false`)
  - `presigned_attachment_uploads` (`bool`, hosted `true`)
  - `proxy_attachments_through_api` (`bool`, optional, default `false`)
  - `discovery_enabled` (`bool`, optional, default `true`)
  - `premium_enabled`, `stripe_enabled`, `stripe_serviceable`, `emails_enabled`, `account_identity`, `tag_style`, `interaction_tier` (`"legacy"` | `"enforced"`), `guild_join_gate`, `email_delivery_state`, `verification_basis`.
- `limits`: Versioned rule-based limit configuration (`version: 2`, `traitDefinitions`, `rules[]` with `id`, `filters`, `overrides`, `defaultsHash`). Hosted rules include `default` (e.g., `max_guild_emojis: 500`, `max_guild_stickers: 500`), `premium` (e.g., `max_message_length: 4000`, `max_attachment_file_size: 524288000`, `max_guilds: 200`), and `very_large_guild` (`max_guild_members: 10000000`).
- `community`: `{ single_community, single_community_guild_id, direct_messages_disabled, friends_disabled, personal_notes_enabled, guild_create_access }`.
- `sso`, `registration`, `gif`, `services`, `push`, `app_public`, `age_policy`, `notice`, `guild_badges` (first 100), `guild_badges_partial`, `custom_badges_version`, `built_in_guild_badge_images`, `hidden_built_in_guild_badges`, `voice_origins` (hosted: `["wss://*.fluxer.media"]`), `domain_migration` (observed in live hosted payload; preserve unknown fields for forward compatibility).

---

## 2. REST API: Auth, Base Path, Errors, and Rate Limits

### Base Path & Versioning
- All REST routes live beneath `/v1` relative to `endpoints.api_public` (e.g. `https://fluxer.com/api/v1/...`).
- Every API response includes `X-Request-ID` (for diagnostics/bug reports) and exposes `X-Fluxer-Version` and `ETag`.

### Authentication (`Authorization` Header)
- **Bot token:** `Authorization: Bot <token>` (case-sensitive prefix). Token format: `<application_id>.<secret>`.
- **Other schemes (non-bot, for completeness):**
  - OAuth2 access token: `Authorization: Bearer <token>` (scopes: `identify`, `email`, `guilds`, `connections`, `bot`).
  - User session token: `Authorization: <token>` (prefix `flx_`, out of scope for GoFlux bot SDK — never support self-bots).
  - Admin API key: `Authorization: Admin <token>` (only under `/v1/admin`, out of scope).
- **Auth outcomes:**
  - `401 UNAUTHORIZED` (or `MISSING_AUTHORIZATION` / `INVALID_AUTH_TOKEN` on `GET /v1/gateway/bot`): missing, malformed, unknown, expired, or revoked token. Do **not** retry rejected credentials — repeated auth failures can trigger an IP ban (`403 GLOBAL_IP_TEMPORARILY_BANNED` with `expires_at`).
  - `403 ACCESS_DENIED`: valid bot token calling a user-only operation (or `403 BOT_USER_AUTH_ENDPOINT_ACCESS_DENIED` on login/registration routes).
  - **Sudo mode:** Bots automatically pass sudo mode without proof.
  - **Threads/forums:** Bot tokens always have thread/forum REST access without needing the user `channel_threads` capability.
  - **Webhooks & Media Proxy:** Webhook execution uses `/{webhook_id}/{token}` in the path with no `Authorization` header; Media Proxy ignores `Authorization`.

### Error Response Schema
Non-2xx responses return JSON with string `code` (never numeric Discord error codes) and localized `message`:

```json
{
  "code": "INVALID_FORM_BODY",
  "message": "Invalid form body.",
  "errors": [
    {
      "path": "embeds.0.title",
      "code": "STRING_LENGTH_INVALID",
      "message": "String length must be between 0 and 256 characters."
    }
  ]
}
```

- `code` (`string`, required): Stable machine-readable `APIErrorCode` string (e.g., `MISSING_PERMISSIONS`, `NOT_FOUND`, `RATE_LIMITED`, `SLOWMODE_RATE_LIMITED`, `INVALID_FORM_BODY`, `RESOURCE_LOCKED`, `CANNOT_SEND_EMPTY_MESSAGE`). Match on `code`, never `message`.
- `message` (`string`, required): Human-readable localized text (`Accept-Language` fallback English).
- `errors` (`[]ValidationError`, optional): Present on `400 INVALID_FORM_BODY` (and `VALIDATION_ERROR`); each entry has `path` (dot-joined field/index path, or `"root"`), `message`, and usually `code`.
- **Extra top-level fields:** Some error codes attach additional fields (e.g. `retry_after` + `global` on `429 RATE_LIMITED`; `retry_after` on `400 SLOWMODE_RATE_LIMITED`; `required_scope` on `403 MISSING_OAUTH_SCOPE`; `ban_kind`/`expires_at`/`reason` on IP blocks). GoFlux's error decoder should preserve unknown extra fields or raw body bytes.
- **Status codes to handle specifically:**
  - `423 Locked`: Another request holds a resource lock; honor `Retry-After` header.
  - `429 Too Many Requests`: Rate limit (`RATE_LIMITED`, `MESSAGE_CROSSPOST_RATE_LIMITED`, `PUBLISHED_MESSAGE_EDIT_RATE_LIMITED`) or resource lock (`RESOURCE_LOCKED`). Wait `retry_after` seconds.
  - `400 SLOWMODE_RATE_LIMITED`: Includes `retry_after` in body and `Retry-After` header (note: bots are exempt from channel slowmode).
  - `500/502/503/504`: Transient server errors; honor `Retry-After` if present or bounded exponential backoff.
  - OAuth2 protocol routes return RFC 6749 `{ "error", "error_description" }` instead of `{ "code", "message" }`.

### Rate Limits (Headers, Buckets, and 429 Body)
- **Global bucket:** 50 req/s per caller (a bot token is its own caller). Accounts with `HIGH_GLOBAL_RATE_LIMIT` get 1,200 req/s. Webhook token execution routes do **not** count against the global bucket.
- **Route buckets:** Continuous refill per route + major path parameter (e.g. `guild:emojis:list::guild_id`). Error responses still consume bucket quota.
- **Successful responses for bot tokens & webhook tokens** include route rate limit headers:
  - `X-RateLimit-Limit`: Max burst allowance for the route bucket.
  - `X-RateLimit-Remaining`: Remaining requests right now (`0` on denial).
  - `X-RateLimit-Reset`: Unix timestamp in seconds when the bucket is **full again**.
  - `X-RateLimit-Reset-After`: Seconds until the bucket is **full again**.
  - `X-RateLimit-Bucket`: 16-character hex bucket ID (omitted on operation limits).
- **429 responses** include:
  - Body (`ThrottledError`): `{ "code": "RATE_LIMITED", "message": "...", "global": false, "retry_after": 0.428 }`.
    - `retry_after` (`float64`): Exact seconds (minimum `0.001`) until **one more request** can be sent (may be fractional; whole seconds for most operation limits). **Always prefer body `retry_after` over the `Retry-After` header.**
    - `global` (`bool`): When `true`, pause all requests using that bot token for `retry_after`.
  - Headers:
    - `Retry-After`: Rounded-up integer seconds (minimum `1`).
    - `X-RateLimit-Scope`: `"user"` (per-caller route bucket), `"global"` (global bucket), or `"shared"` (shared allowance such as announcement channel crosspost/edit limits; note: shared limits must NOT stall other callers/buckets globally).
    - `X-RateLimit-Global`: `"true"` on global denial (sent without route headers).
    - Route headers (`X-RateLimit-Limit/Remaining/Reset/Reset-After/Bucket`) on route bucket denials.
- **Key subtlety:** `X-RateLimit-Reset` / `X-RateLimit-Reset-After` report when the continuously-refilling bucket is **completely full again**, whereas `retry_after` reports when **one request** can next be sent.

---

## 3. Gateway Protocol

### Connection & Framing
- **Discovery:** Obtain `url` from `GET /v1/gateway/bot` (recommended for bots; also returns `shards = max(1, ceil(guild_count / 2500))` and a static compatibility `session_start_limit` of `{total: 1000, remaining: 999, reset_after: 14400000, max_concurrency: 1}` which the Gateway does **not** enforce) or from `endpoints.gateway` in `/.well-known/fluxer`.
- **Query parameters (preserve any existing query params on discovered URL):**
  - `v=1` (**required**; missing or non-`1` closes with `4012 Invalid API version` before Hello).
  - `encoding=json` (always JSON; no ETF/zlib-stream).
  - `compress=zstd-stream` + `stream=1` (or `stream=true`) — optional continuous connection-scoped Zstandard stream. Both `compress=zstd-stream` and `stream=1|true` are required to enable compression. When enabled, **every** server frame (starting with Hello) is binary and fed through one persistent decompressor for the lifetime of the connection, and every client frame is sent through one persistent compressor.
- **Payload size limit:** Client messages must be **<= 16,384 bytes** both on the wire and after decompression (larger closes with `4002 Payload too large`). Server Dispatches can be larger (single Dispatches > ~2 MiB are sent but not retained in the replay buffer).
- **Snowflakes:** Decimal strings on the wire.
- **Envelope:** `{ "op": int, "d": any, "s": int (Dispatch only), "t": string (Dispatch only) }`. (`op: 11` Heartbeat ACK and `op: 7` Reconnect omit `d`; `RATE_LIMITED` for Identify omits `s`.)

### Opcodes

| Op | Name | Direction | Notes |
| --- | --- | --- | --- |
| `0` | Dispatch | S -> C | Event in `t`, sequence in `s` (`READY` has `s: 1`; `RATE_LIMITED` for Identify has no `s`). |
| `1` | Heartbeat | C <-> S | Client sends last processed `s` or `null`. Server sends `op: 1, d: null` at 90% of interval (37,125 ms) if unacknowledged — respond immediately. |
| `2` | Identify | C -> S | Starts a new session (`token` raw without `Bot ` prefix, `properties`, optional `presence`, `ignored_events`, `flags`, `initial_guild_id`, `shard`). |
| `3` | Presence Update | C -> S | Replaces session presence (`status`, optional `afk`, `mobile`, `custom_status`). Over-limit dropped silently. |
| `4` | Voice State Update | C -> S | Join/move/update/leave voice (`guild_id`, `channel_id`, `connection_id`, etc.). |
| `5` | Voice Server Ping | Reserved | Sending it closes the connection (`4001`). |
| `6` | Resume | C -> S | Restores retained session (`token`, `session_id`, `seq`) within 60,000 ms. |
| `7` | Reconnect | S -> C | No `d`; followed by close `4000`. Reconnect and Resume (or re-Identify if no session existed). |
| `8` | Request Guild Members | C -> S | Requests member chunks -> `GUILD_MEMBERS_CHUNK`. |
| `9` | Invalid Session | S -> C | **Always `d: false`** (Fluxer never sends `d: true`). Socket stays open; send Identify. |
| `10` | Hello | S -> C | Sent immediately on connect with `{ "heartbeat_interval": 41250 }` (ms). |
| `11` | Heartbeat ACK | S -> C | No `d`. |
| `12` | Gateway Error | S -> C | No `s` or `t`; connection stays open. Reports refused voice join/update (`{ "code", "message" }`). |
| `13` | Voice Signal | C -> S | P2P voice signaling payload. |
| `14` | Lazy Request | C -> S | Guild/channel/member-list/thread/stage subscriptions (not needed for bots unless subscribing to presences or stage audiences). |
| `15` | Request Guild Counts | C -> S | -> `GUILD_COUNTS_UPDATE`. |
| `16` | Request Channel Member Counts | C -> S | -> `CHANNEL_MEMBER_COUNTS_UPDATE`. |
| `28` | Request Forum Unreads | C -> S | -> `FORUM_UNREADS`. |

*(Ignore unknown server opcodes for forward compatibility.)*

### Close Codes & Resumability

| Code | Name | Resumable / Action |
| --- | --- | --- |
| `1000` / `1001` (client-sent) | Normal / Going Away | **Ends session immediately** (cannot resume). Close with `4000` if you plan to resume. |
| `4000` | Unknown error | Resume (after `op: 7` drain, `Session unavailable`, or `Failed to start session`). |
| `4001` | Unknown opcode | Fix client bug; do not blindly retry same payload. |
| `4002` | Decode error | Payload > 16 KiB, bad zstd/JSON, missing `op`, or invalid Identify/Resume/Presence/Voice fields. |
| `4003` | Not authenticated | Command sent before Identify/Resume, or no Identify/Resume within 1 heartbeat interval of Hello. |
| `4004` | Authentication failed | **Fatal** — invalid/revoked token (or token doesn't own session on Resume). Stop and surface error. |
| `4005` | Already authenticated | Identify/Resume sent while authenticated or without `d`. |
| `4007` | Invalid sequence | Heartbeat `d` non-int/non-null, or Resume `seq` negative / > last dispatched / < last acked. Session stays alive on Resume `4007`. |
| `4008` | Rate limited | Exceeded payload/connection/IP/session budget, > 64 queued commands before Ready/Resumed, or bot shard > 6 session starts / 60s (preceded by `RATE_LIMITED` dispatch with `retry_after`). Back off. |
| `4009` | Session timeout | No heartbeat ACK within 45,000 ms (checked every 13,750 ms). Reconnect and Resume. |
| `4010` | Invalid shard | **Fatal** — malformed `[shard_id, shard_count]` (`shard_count` 1..16,384, `0 <= shard_id < shard_count`). |
| `4011` | Sharding required | **Fatal until resharded** — bot shard owns > 2,500 guilds. |
| `4012` | Invalid API version | **Fatal** — `v` query param missing or != `1`. |

### Lifecycle, Heartbeat, Replay & Rate Limits
- **Hello -> Identify deadline:** Must send Identify or Resume within 1 heartbeat interval (41,250 ms) of Hello, or closed with `4003`.
- **Identify payload:** Required: `token` (raw, 1..256 bytes, no `Bot ` prefix) and `properties` (`os`, `browser`, `device`, plus optional `e2ee_capable`, `mobile`, `latitude`, `longitude`). Optional: `presence`, `ignored_events` (up to 256 Dispatch names; bots not using typing/reactions can pass `["TYPING_START", "MESSAGE_REACTION_ADD", "MESSAGE_REACTION_REMOVE"]`), `flags` (bitfield: `1<<1 DEBOUNCE_MESSAGE_REACTIONS`, `1<<2 CHANNEL_THREADS`, `1<<3 GUILD_VISITS`, `1<<4 STAGE_CHANNELS`, `1<<5 FAVORITES`; bots automatically receive threads and stage channels without needing these flags), `initial_guild_id`, `shard` (`[shard_id, shard_count]`).
- **NO Discord Intents:** Fluxer has **no gateway intents**. Identify ignores any `intents` field. Filtering is via channel permissions, `ignored_events`, session `flags`, and `Lazy Request`.
- **Pending Identify:** While the Gateway is busy, Identify may wait with no immediate reply — **keep heartbeating until `READY` arrives**. Up to 64 commands may queue before `READY`/`RESUMED` (more closes with `4008`).
- **Heartbeat semantics (critical!):**
  - Default interval: `41,250 ms`; server checks every `13,750 ms`; server sends `op: 1` nudge at `37,125 ms`; timeout at `45,000 ms` -> `4009`.
  - **The Gateway drops replayable Dispatches up to the `seq` you send in Heartbeat.** Only send a `seq` after your client has finished processing/dispatching that event!
- **Resume & Replay Buffer:**
  - Retained for `60,000 ms` after disconnect (unless client closed with `1000`/`1001`).
  - Buffer holds at most **4,096 Dispatch events** and **~16 MiB**; single Dispatches > ~2 MiB are never retained.
  - Non-replayed (live-only) events: `READY`, `GUILD_SYNC`, `GUILD_MEMBER_LIST_UPDATE`, `GUILD_MEMBERS_CHUNK`, `THREAD_LIST_SYNC`, `THREAD_MEMBER_LIST_UPDATE`, `STAGE_AUDIENCE_LIST_UPDATE`, `VOICE_JOIN_QUEUED`.
  - If `seq` is older than the replay floor or session expired -> `op: 9` (`d: false`), socket stays open for fresh `Identify`.
- **Sharding:** Guild-to-shard formula: `(guild_id >> 22) % shard_count`. Max 2,500 guilds per bot shard. Non-guild Dispatches (DMs, account events) go only to shard `0` (or unsharded sessions), except `RATE_LIMITED`, `GUILD_COUNTS_UPDATE`, `CHANNEL_MEMBER_COUNTS_UPDATE`.
- **Bot `READY` specifics:** `guilds` contains `{"id": "...", "unavailable": true}` stubs followed by `GUILD_CREATE` / `GUILD_DELETE` bursts. `users` and `presences` are empty for bots; initial `GUILD_CREATE` members contain only `{"id": "..."}` user stubs (use `Request Guild Members` for full member accounts).
- **Gateway rate limits:**
  - 600 payloads / rolling 60s per WebSocket; 600 / fixed 60s per session; 6,000 / fixed 60s per IP (`4008`).
  - 256 concurrent WebSockets per IP; 300 Identify+Resume / fixed 60s per IP (`4008`).
  - **6 session starts per bot shard / rolling 60s** (`RATE_LIMITED` dispatch + `4008`).
  - Per-command limits: Presence Update 5/20s (dropped), Request Guild Members 12/10s per account & 40/10s per guild (dropped; full member list dump once per 30s per guild -> `RATE_LIMITED`), Voice State Update 2/s then queued (max 64, 1 per 500ms).

### Dispatch Events Inventory (Server -> Client, `op: 0`)

Grouped by category (all 89 documented Dispatch events):
- **Session & Current User (21):** `READY`, `RESUMED`, `SESSIONS_REPLACE`, `AUTH_SESSION_CHANGE`, `RATE_LIMITED`, `USER_UPDATE`, `USER_SETTINGS_UPDATE`, `USER_GUILD_SETTINGS_UPDATE`, `USER_NOTE_UPDATE`, `USER_PINNED_DMS_UPDATE`, `USER_CONNECTIONS_UPDATE`, `WEBAUTHN_CREDENTIALS_UPDATE`, `RELATIONSHIP_ADD`, `RELATIONSHIP_UPDATE`, `RELATIONSHIP_REMOVE`, `SAVED_MESSAGE_CREATE`, `SAVED_MESSAGE_DELETE`, `RECENT_MENTION_DELETE`, `FAVORITE_MEME_CREATE`, `FAVORITE_MEME_UPDATE`, `FAVORITE_MEME_DELETE`, `FAVORITE_ITEM_CREATE`, `FAVORITE_ITEM_UPDATE`, `FAVORITE_ITEMS_UPDATE`, `FAVORITE_ITEM_DELETE`, `FAVORITES_STATE_UPDATE`, `OPERATOR_PASS_UPDATE` *(note: 27 in this section; mostly user-client events, bots primarily use `READY`, `RESUMED`, `RATE_LIMITED`, `USER_UPDATE`)*.
- **Guilds & Channels (19):** `GUILD_CREATE`, `GUILD_SYNC`, `GUILD_UPDATE`, `GUILD_DELETE`, `GUILD_HEALTH_UPDATE`, `GUILD_ROLE_CREATE`, `GUILD_ROLE_UPDATE`, `GUILD_ROLE_UPDATE_BULK`, `GUILD_ROLE_DELETE`, `GUILD_EMOJIS_UPDATE`, `GUILD_STICKERS_UPDATE`, `CHANNEL_CREATE`, `CHANNEL_UPDATE`, `CHANNEL_UPDATE_BULK`, `CHANNEL_DELETE`, `CHANNEL_RECIPIENT_ADD`, `CHANNEL_RECIPIENT_REMOVE`, `WEBHOOKS_UPDATE`, `INVITE_CREATE`, `INVITE_DELETE`.
- **Threads & Forums (8):** `THREAD_CREATE`, `THREAD_UPDATE`, `THREAD_DELETE`, `THREAD_LIST_SYNC`, `THREAD_MEMBER_UPDATE`, `THREAD_MEMBERS_UPDATE`, `THREAD_MEMBER_LIST_UPDATE`, `FORUM_UNREADS`.
- **Members & Moderation (10):** `GUILD_MEMBER_ADD`, `GUILD_MEMBER_UPDATE`, `GUILD_MEMBER_REMOVE`, `GUILD_MEMBERS_CHUNK`, `GUILD_MEMBER_LIST_UPDATE`, `GUILD_AUDIT_LOG_ENTRY_CREATE`, `GUILD_BAN_ADD`, `GUILD_BAN_REMOVE`, `PRESENCE_UPDATE`, `PASSIVE_UPDATES`.
- **Messages, Reactions & Polls (18):** `MESSAGE_CREATE`, `MESSAGE_UPDATE`, `MESSAGE_DELETE`, `MESSAGE_DELETE_BULK`, `MESSAGE_ACK`, `MESSAGE_REACTION_ADD`, `MESSAGE_REACTION_ADD_MANY`, `MESSAGE_REACTION_REMOVE`, `MESSAGE_REACTION_REMOVE_ALL`, `MESSAGE_REACTION_REMOVE_EMOJI`, `MESSAGE_POLL_VOTE_ADD`, `MESSAGE_POLL_VOTE_REMOVE`, `MESSAGE_POLL_VOTE_ADD_MANY`, `MESSAGE_POLL_VOTE_REMOVE_MANY`, `MESSAGE_POLL_OWN_VOTES_UPDATE`, `TYPING_START`, `CHANNEL_PINS_UPDATE`, `CHANNEL_PINS_ACK`.
- **Voice, Stages & Calls (14):** `VOICE_STATE_UPDATE`, `VOICE_SERVER_UPDATE`, `VOICE_SIGNAL`, `ENTRANCE_SOUND_PLAY`, `VOICE_JOIN_QUEUED`, `STAGE_INSTANCE_CREATE`, `STAGE_INSTANCE_UPDATE`, `STAGE_INSTANCE_DELETE`, `STAGE_COUNTS_UPDATE`, `STAGE_VOICE_STATES_SYNC`, `STAGE_AUDIENCE_LIST_UPDATE`, `CALL_CREATE`, `CALL_UPDATE`, `CALL_DELETE`.
- **Counts (2):** `GUILD_COUNTS_UPDATE`, `CHANNEL_MEMBER_COUNTS_UPDATE`.

*(Note: **No** `INTERACTION_CREATE` or slash command events exist.)*

---

## 4. Bot-Applicable REST Endpoints Summary (from OpenAPI 3.1.0)

Of **476 total operations** across **386 paths** in `openapi.json`:
- **148 operations** accept `botToken` (`140` accept `botToken|sessionToken`, `4` accept `botToken` only, `4` accept `botToken|oauth2Token|sessionToken`).
- **14 additional public / token-in-path operations** are bot-relevant (`/.well-known/fluxer`, `/gateway/bot`, `/instance/badges`, and 11 webhook token execution/message routes).
- **238 operations** are strictly `sessionToken` (user-only) and out of scope for GoFlux.

### Grouped Inventory of Bot-Applicable Operations

| Resource Group | Count | Representative Endpoints |
| --- | --- | --- |
| **Instance & Gateway** *(public / bot)* | 3 | `GET /.well-known/fluxer`, `GET /v1/gateway/bot`, `GET /v1/instance/badges` |
| **Channels, Messages, Reactions, Polls, Threads & Stages** | 60 | Channel CRUD (`/channels/{channel_id}`), message CRUD & bulk delete, pins, reactions, polls, presigned attachment uploads (`/attachments`, `/abort`, `/complete`), announcement followers & crosspost, permission overwrites, slowmode, typing, forum tags & post-data, threads & thread members, stage instances (`/stage-instances/{channel_id}`). |
| **Guilds, Members, Roles, Bans, Emojis, Stickers & Voice States** | 52 | Guild get/update/delete/transfer/vanity/audit-logs, bans CRUD, channels list/create/positions, emojis & stickers CRUD/bulk/clone, members list/search/get/update/remove/roles, roles CRUD/positions/hoist/self-assignable, voice states (`@me` and `{user_id}`), `/users/@me/guilds` list & leave. |
| **Users** | 10 | `GET /users/@me`, `GET /users/{user_id}`, `GET /users/{target_id}/profile`, private/DM channels list/create/pin/unpin, message preload, `GET /users/check-tag`. |
| **Webhooks** *(6 botToken + 11 token-in-path)* | 17 | Channel/guild webhook CRUD (`botToken`), plus token-in-path execute (`POST /webhooks/{id}/{token}`, `/github`, `/slack`, `/instatus`, `/libredesk`) and webhook message get/edit/delete. |
| **Discovery** | 6 | Categories, search discoverable guilds, guild discovery status/apply/edit/withdraw. |
| **Invites** | 4 | Channel invites create/list, guild invites list, delete invite. |
| **OAuth2 / Applications** | 2 | `GET /applications/@me`, `GET /oauth2/applications/@me`. |
| **Emojis / Stickers Metadata** | 4 | `GET /emojis/{id}/metadata\|source`, `GET /stickers/{id}/metadata\|source`. |
| **Messages / Search / Misc** | 4 | `POST /attachments/refresh-urls`, `POST /search/messages`, `GET /experiments`, `POST /auth/logout`. |

### Phase 1 Target Endpoints (Detailed Wire Contract)

| Method & Path (under `<api_public>/v1`) | Auth | Query / Body | Success Response |
| --- | --- | --- | --- |
| `GET /.well-known/fluxer` *(on instance origin)* | None | — | `200 WellKnownFluxerResponse` |
| `GET /gateway/bot` | `Bot <token>` (also accepts `Bearer` or bare; must be valid bot token) | — | `200 GatewayBotResponse` (`url`, `shards`, `session_start_limit`) |
| `GET /users/@me` | `Bot <token>` | — | `200 UserPrivateResponse` (`id`, `username`, `discriminator`, `global_name`, `avatar`, `bot`, `system`, `flags`, ...) |
| `GET /users/@me/guilds` | `Bot <token>` | `before`, `after`, `limit`, `with_counts` | `200 GuildListResponse` |
| `GET /channels/{channel_id}` | `Bot <token>` | — | `200 ChannelResponse` (`id`, `type`, `guild_id`, `name`, `topic`, `position`, `parent_id`, `permission_overwrites`, ...) |
| `PATCH /channels/{channel_id}` | `Bot <token>` | JSON `ChannelUpdateRequestBody` | `200 ChannelResponse` |
| `DELETE /channels/{channel_id}` | `Bot <token>` | Query `silent`, `delete_messages` | `204 No Content` |
| `GET /channels/{channel_id}/messages` | `Bot <token>` | Query `limit`, `before`, `after`, `around`, `with_saved` | `200 MessageListResponse` |
| `POST /channels/{channel_id}/messages` | `Bot <token>` | JSON or `multipart/form-data` `MessageRequestSchema` (`content`, `embeds`, `poll`, `attachments`, `message_reference`, `allowed_mentions`, `flags`, `nonce`, `sticker_ids`, `tts`, ...) | `200 MessageResponseSchema` *(note: HTTP 200, not 201)* |
| `GET /channels/{channel_id}/messages/{message_id}` | `Bot <token>` | Query `with_saved` | `200 MessageResponseSchema` |
| `PATCH /channels/{channel_id}/messages/{message_id}` | `Bot <token>` | JSON or `multipart/form-data` `MessageUpdateRequestSchema` (`content`, `embeds`, `allowed_mentions`, `flags`, `attachments`, `message_snapshots`) | `200 MessageResponseSchema` |
| `DELETE /channels/{channel_id}/messages/{message_id}` | `Bot <token>` | — | `204 No Content` |
| `POST /channels/{channel_id}/messages/bulk-delete` | `Bot <token>` | JSON `BulkDeleteMessagesRequest` | `204 No Content` |

---

## 5. Exact Protocol Differences from Discord & Unresolved / Ambiguous Cases

### Key Differences from Discord (Do NOT Port Discord Assumptions)

1. **Multi-instance discovery first:** No fixed `discord.com` hostname. Clients resolve `/.well-known/fluxer`, use `endpoints.api_public` + `/v1`, `endpoints.gateway`, `endpoints.media`, `endpoints.static_cdn`, and per-instance `features` & `limits`.
2. **REST API version `/v1` & string error codes:** Base path is `/v1` (not `/api/v10`). Error `code` is a stable string (`MISSING_PERMISSIONS`, `INVALID_FORM_BODY`), not a numeric Discord code (`50013`). Validation errors are a flat array `errors: [{path, code, message}]`, not Discord's nested `_errors` tree.
3. **Rate limit semantics:** `X-RateLimit-Reset` / `X-RateLimit-Reset-After` indicate when the continuously-refilling bucket is **full again**, whereas 429 body `retry_after` (float seconds) indicates when **one more request** can be sent. `423` locks and `429 RESOURCE_LOCKED` also exist.
4. **Gateway version `v=1`, no intents, `zstd-stream` compression:**
   - Query param `v=1` is mandatory (`4012` otherwise).
   - **No gateway intents bitfield** (Identify ignores `intents`). Filtering uses `ignored_events` (up to 256 names), session `flags`, and `Lazy Request` (`op: 14`).
   - Compression is `compress=zstd-stream&stream=1` (not `zlib-stream`), and both client->server and server->client frames use persistent connection-scoped Zstd streams.
   - Client frame cap is **16,384 bytes** (Discord is 4,096 bytes).
   - `op: 9` Invalid Session is **always `d: false`** (never resumable).
   - `op: 12` Gateway Error is a Fluxer-specific non-fatal voice refusal frame.
   - `Heartbeat` sequence **acknowledges and prunes** the server replay buffer up to that `seq`.
   - `GET /v1/gateway/bot` returns a static dummy `session_start_limit`; actual enforcement is **6 session starts per bot shard per rolling 60s** (`RATE_LIMITED` + `4008`).
5. **No Slash Commands, Interactions, Modals, or Message Components:** None exist in OpenAPI or Gateway events. Do not expose fake slash-command or interaction APIs.
6. **Voice is LiveKit (not Discord UDP/WebSocket voice):** Gateway `VOICE_STATE_UPDATE` (`op: 4`) supports multiple concurrent connections via `connection_id` and returns a LiveKit `endpoint` + `token` (valid 600s, optional `e2ee_key`) via `VOICE_SERVER_UPDATE` (or P2P ICE servers + `VOICE_SIGNAL` `op: 13`).
7. **Guild ready payload shape:** `GUILD_CREATE` wraps core guild metadata inside a `properties` sub-object alongside top-level `id`, `roles`, `channels`, `emojis`, `stickers`, `members`, `voice_states`, `threads`, `stage_instances`, `stage_counts` — unlike Discord's flat guild object.

### Unresolved / Ambiguous Cases to Track

1. **OpenAPI `servers[0].url` vs `endpoints.api_public`:** `https://fluxer.com/api/v1/openapi.json` lists `servers[0].url = "https://web.fluxer.app/api/v1"` (the client API) while `/.well-known/fluxer` and docs specify `endpoints.api_public = "https://fluxer.com/api"` for bots. GoFlux must always use `endpoints.api_public` + `/v1` (or explicit user override).
2. **`GET /v1/gateway/bot` OpenAPI `security` field:** OpenAPI lists `security: []` on `GET /gateway/bot`, whereas `docs.fluxer.com/http-api/gateway/` specifies that it **requires a working bot token** (returning `401 MISSING_AUTHORIZATION` / `INVALID_AUTH_TOKEN` otherwise). GoFlux must always send `Authorization: Bot <token>` on `GET /v1/gateway/bot`.
3. **Self-hosted older instances:** Docs note that older self-hosted instances may omit newer discovery fields (`custom_badges_version`, `position` on badges, `voice_origins`, `proxy_attachments_through_api`, `discovery_enabled`). Discovery decoding must treat optional fields gracefully and preserve unknown fields.
4. **Live bot-token wire verification:** This audit used unauthenticated public endpoints and official docs only (no live bot token). Before locking Phase 1 wire structs, verify exact JSON shapes for `GET /v1/users/@me`, `POST /v1/channels/{id}/messages`, and Gateway `READY` / `GUILD_CREATE` / `MESSAGE_CREATE` against a real or local test Fluxer instance with an owner-approved test bot token.
5. **OpenAPI AGPL-3.0 licensing boundary:** Confirm with the project owner that `openapi.json` remains strictly out-of-repo (scratch/reference only) and that all GoFlux model/route definitions are hand-authored from documented wire contracts.
