# Infrastructure, Toolchain & Dependencies Audit (Research Packet R5)

- **Retrieval date:** 2026-12-12
- **Scope:** Go toolchain, WebSocket client library comparison, optional/deferred runtime and dev-time dependencies, quality & supply-chain tools, agent rule discovery & Git worktree support, and design notes for `tools/covercheck/` and the offline HTTP/WS test harness.
- **Purpose:** Verified evidence baseline for `docs/adr/0002-dependencies.md` and Phase 0 bootstrap.
- **Evidence convention:** Facts labeled **Observed** were directly fetched from authoritative upstream endpoints or local commands on 2026-12-12; **Inferred / Recommended** marks architectural analysis and proposed decisions derived from those observations.

---

## 1. Go Toolchain Audit

### Observed

- **Upstream release registry** (`https://go.dev/dl/?mode=json`, queried 2026-12-12):
  - Latest stable release: **`go1.27.5`** (`stable: true`, 45 distribution archives).
  - Previous supported release line: **`go1.26.12`** (`stable: true`, 45 distribution archives).
- **Release notes** (`https://go.dev/doc/devel/release`, queried 2026-12-12):
  - `go1.27.0` released 2026-08-19.
  - `go1.27.5` released **2026-12-08**. Includes **security fixes** to `encoding/json`, `encoding/json/v2`, `mime`, `mime/multipart`, and `net/http`, plus bug fixes to `cgo`, the `go` command, compiler, runtime, `crypto/fips140`, `crypto/tls`, `encoding/json`, `net`, `net/http`, and `time`.
- **Local workstation environment** (`go version`, `go env GOTOOLCHAIN GOPROXY`):
  - Installed binary: `go1.27.4-X:nodwarf5 linux/amd64` (one patch release behind `go1.27.5`, missing the 2026-12-08 security fixes).
  - `GOTOOLCHAIN=auto`
  - `GOPROXY=https://proxy.golang.org,direct`

### Inferred / Recommended for `docs/adr/0002-dependencies.md`

- **Pin CI and local development toolchain to `go1.27.5`** because `go1.27.5` patches security vulnerabilities in `net/http`, `encoding/json`, and `mime/multipart` — all directly exercised by GoFlux REST and multipart upload paths.
- **`go.mod` directive choice:**
  - Setting `go 1.26.0` with `toolchain go1.27.5` maximizes downstream consumer compatibility (supporting both currently maintained Go release lines, 1.26 and 1.27, matching `github.com/coder/websocket v1.8.16`'s `go 1.26` floor) while ensuring `GOTOOLCHAIN=auto` automatically selects `go1.27.5` locally and in CI.
  - Alternatively, if GoFlux adopts Go 1.27 language/stdlib features, set `go 1.27.5` directly. Either way, CI (`actions/setup-go`) must explicitly run **`1.27.5`** (and optionally test the minimum `go` version in a secondary matrix job if `go 1.26.0` is chosen).

---

## 2. WebSocket Library Comparison

### Observed

| Attribute | `github.com/coder/websocket` | `github.com/gorilla/websocket` |
| --- | --- | --- |
| **Latest stable version** (`proxy.golang.org`) | **`v1.8.16`** (2026-12-04T16:19:19Z; GitHub release 2026-12-07) | **`v1.5.3`** (2024-06-14T03:18:03Z) |
| **Minimum Go version** (`.mod`) | `go 1.26` | `go 1.12` |
| **License** (GitHub API) | **ISC** (permissive, Apache-2.0 compatible) | **BSD-2-Clause** (permissive, Apache-2.0 compatible) |
| **External runtime dependencies** | **0** | **0** |
| **Maintenance status** (GitHub API) | Active (`archived: false`, `pushed_at: 2026-12-09`, 5,617 stars) | Low activity (`archived: false`, `pushed_at: 2025-03-19`, no tagged release since June 2024, 24,893 stars) |
| **`vuln.go.dev` advisories** | **0 entries** (also 0 for legacy `nhooyr.io/websocket`) | 2 entries: `GO-2020-0019` (fixed in `v1.4.1`); `GO-2026-6278` (`GHSA-w67g-5rqw-f597`, **WITHDRAWN** — invalid third-party advisory with no CVE and inaccurate version bounds). No active unpatched CVE. |
| **Context cancellation** | **First-class**: `Dial`, `Read`, `Write`, `Ping`, `Reader`, `Writer` all accept `context.Context` and abort immediately on cancel/timeout. | **Dial-only** (`DialContext`); `ReadMessage` / `WriteMessage` do not accept `context.Context` and require manual `SetReadDeadline` / `SetWriteDeadline` + cancel watcher goroutines. |
| **Concurrency semantics** | Safe for concurrent `Write` calls (serialized internally) and one concurrent reader. | Strictly single reader and single writer; concurrent writes **panic** (`concurrent write to websocket connection`). |
| **Close & limit semantics** | Explicit `Close(status, reason)` handshake, `CloseNow()` hard abort, `CloseRead(ctx)` drain helper, `CloseStatus(err)` inspection, and built-in `SetReadLimit(bytes)` (default 32 KiB). | Manual `WriteControl`/`WriteMessage(CloseMessage, ...)` followed by `Close()`; `SetReadLimit(bytes)` supported; blocked readers require deadline/close coordination to prevent goroutine leaks. |

**Sources:**
- `https://proxy.golang.org/github.com/coder/websocket/@latest` and `@v/v1.8.16.mod`
- `https://proxy.golang.org/github.com/gorilla/websocket/@latest` and `@v/v1.5.3.mod`
- `https://api.github.com/repos/coder/websocket` and `/releases/latest`
- `https://api.github.com/repos/gorilla/websocket`
- `https://vuln.go.dev/index/modules.json` and `https://vuln.go.dev/ID/GO-2026-6278.json`

### Inferred / Recommended for `docs/adr/0002-dependencies.md`

- **Adopt `github.com/coder/websocket@v1.8.16`** as the default WebSocket implementation for `gateway/`.
  - **Why:** Native `context.Context` cancellation across `Dial`, `Read`, `Write`, and `Ping` aligns directly with GoFlux's architecture rules (clean shutdown, no goroutine leaks, explicit cancellation). Built-in `SetReadLimit`, clean `CloseStatus(err)` mapping for Fluxer Gateway close codes, zero transitive dependencies, ISC license, and active maintenance (updated through Dec 2026) make it clearly superior to `gorilla/websocket` for a greenfield Go 1.26+/1.27 SDK.
  - **Architectural boundary:** Wrap `coder/websocket` behind a narrow `gateway.Conn` / `gateway.Dialer` interface so:
    1. Callers can inject custom dialers (`WithGatewayDialer`) without leaking third-party types into the core state machine.
    2. Unit tests can inject deterministic fake connections for 100% branch/error coverage.
    3. Even though `coder/websocket` supports concurrent writes, the Gateway state machine should still maintain a serialized writer/outbound queue so heartbeat frames, close frames, and rate-limited commands obey explicit ordering and backpressure.

---

## 3. Other Candidate Dependencies Audit

### Observed

| Module | Latest Stable (`proxy.golang.org`) | Date | Min Go | License | Direct/Transitive Deps (`.mod` `require` lines) | `vuln.go.dev` Status |
| --- | --- | --- | --- | --- | --- | --- |
| `github.com/klauspost/compress` | **`v1.20.5`** | 2026-11-19 | `go 1.25` | **BSD-3-Clause** (verified from raw `LICENSE`; GitHub API reports `NOASSERTION` due to bundled notices) | 0 | Clean at `v1.20.5` (`GO-2026-5841` fixed `v1.18.7`; `GO-2026-6865` fixed `v1.20.2`) |
| `golang.org/x/time` | **`v0.16.0`** | 2026-08-19 | `go 1.26.0` | **BSD-3-Clause** | 0 | 0 entries |
| `golang.org/x/oauth2` | **`v0.38.0`** | 2026-11-06 | `go 1.26.0` | **BSD-3-Clause** | 0 (core) | 0 entries (not in targeted set; verify via `govulncheck` if adopted) |
| `github.com/livekit/server-sdk-go/v2` | **`v2.20.1`** | 2026-11-25 | `go 1.26.8` | **Apache-2.0** | ~113 (Pion WebRTC, gRPC, protobuf, etc.) | Not audited in full (deferred to Phase 5) |
| `github.com/oapi-codegen/oapi-codegen/v2` | **`v2.9.0`** | 2026-11-21 | `go 1.26.0` | **Apache-2.0** | ~14 (pulls `kin-openapi v0.153.0`) | Dev tool only |
| `github.com/getkin/kin-openapi` | **`v0.154.0`** | 2026-12-08 | `go 1.26` | **MIT** | ~6 | 14 historical advisories in 2025–2026 (`GO-2025-3533` through `GO-2026-6804`), all fixed by `v0.149.0`; `v0.154.0` is clean. |

### OpenAPI 3.1 Evaluation (`oapi-codegen` / `kin-openapi`)

- **Observed:**
  - `kin-openapi` added OpenAPI 3.1 parsing/validation support (`IsOpenAPI31OrLater()`, JSON Schema 2020-12 alignment) starting around `v0.136.0` and is actively updated (`v0.154.0`, 2026-12-08).
  - `oapi-codegen/v2` (`v2.9.0`, 2026-11-21) builds on `kin-openapi v0.153.0`, includes native OpenAPI 3.1 support (multi-type unions, constant `oneOf` enum folding, and a rewritten `allOf`/`anyOf`/`oneOf` Go type generator introduced as an option in `v2.9.0`).
- **Inferred / Recommended:**
  - **Do NOT add `oapi-codegen` or `kin-openapi` to root `go.mod` runtime dependencies** (consistent with `GOAL.md`: zero consumer build-time codegen, minimal dependencies, and `kin-openapi`'s high advisory churn).
  - **Use selectively as dev-time tooling only** (in `tools/`):
    - `kin-openapi@v0.154.0` is suitable for offline contract validation and generating/auditing the machine-readable endpoint inventory from Fluxer's `/v1/openapi.json` (OpenAPI 3.1).
    - Avoid blind full-SDK code generation with `oapi-codegen`: generated client code often conflicts with DiscordGo-style ergonomics, explicit omitted/null/zero patch types, and GoFlux's mandatory 100% statement coverage requirement for generated production code. If ever used for isolated model DTOs, audit output and test 100% of generated statements.

### Disposition of Other Candidate Dependencies (Recommended for ADR 0002)

1. **`github.com/klauspost/compress` (`v1.20.5`) — DEFER to Phase 4 (`zstd-stream`):**
   - Start Phase 2 Gateway with uncompressed JSON. When implementing optional `zstd-stream` (`stream=1`), adopt `klauspost/compress` with explicit memory/output bounds (`zstd.WithDecoderMaxMemory(...)` and `io.LimitReader`) to prevent decompression bombs.
2. **`golang.org/x/time` (`v0.16.0`) — OPTIONAL / DO NOT ADD YET:**
   - Fluxer REST rate limits are server-driven dynamic buckets (`X-RateLimit-Bucket`, `Remaining`, `Reset-After`, global 429 `retry_after`), not static token buckets, and GoFlux requires injectable fake clocks (`internal/clock`) rather than `time.Now()` inside `rate.Limiter`. Build `internal/ratelimit` with zero external deps; revisit `golang.org/x/time` only if a static token bucket is needed later.
3. **`golang.org/x/oauth2` (`v0.38.0`) — DEFER to Phase 5 (`oauth2/`):**
   - Opt-in package only; do not pull into core module until Phase 5 OAuth2 flows are scoped and verified against Fluxer docs.
4. **`github.com/livekit/server-sdk-go/v2` (`v2.20.1`) — STRICTLY DEFER to Phase 5 (`voice/`):**
   - Pulls ~113 transitive dependencies (WebRTC, gRPC, protobuf). When Phase 5 begins, strongly consider isolating `voice/` as a separate Go module (`voice/go.mod`) or build-separated adapter so core bot users never inherit its dependency tree.

---

## 4. Quality & Supply-Chain Tools (Go 1.27 Compatibility)

### Observed

| Tool | Import Path | Latest Stable Version | Release Date | Min Go | License | Go 1.27 Compatibility |
| --- | --- | --- | --- | --- | --- | --- |
| **govulncheck** | `golang.org/x/vuln/cmd/govulncheck` | **`v1.11.0`** | 2026-12-10 | `go 1.26.0` | BSD-3-Clause | **Confirmed** (uses `golang.org/x/tools v0.54.0`, official Go team release post-1.27.5). |
| **staticcheck** | `honnef.co/go/tools/cmd/staticcheck` | **`v0.8.2`** (tag `2026.2.2`) | 2026-10-12 | `go 1.26.0` | MIT | **Confirmed**: Go 1.27 support added in `2026.2` (`v0.8.0`, 2026-08-20), including generic methods & embedded struct initializers; `2026.2.2` fixes SA4023 false positives. |
| **golangci-lint (v2)** | `github.com/golangci/golangci-lint/v2/cmd/golangci-lint` | **`v2.16.0`** | 2026-12-09 | `go 1.26.0` | GPL-3.0 (CLI only) | **Confirmed**: Go 1.27 support added in `v2.13.0` (2026-08-19, PR #6642). |
| *golangci-lint (v1 — DO NOT USE)* | `github.com/golangci/golangci-lint` | `v1.64.8` | 2025-03-17 | `go 1.23.0` | GPL-3.0 | **Incompatible / Frozen** — superseded by v2. |

**Sources:**
- `https://proxy.golang.org/golang.org/x/vuln/@latest` and `@v/v1.11.0.mod`
- `https://proxy.golang.org/honnef.co/go/tools/@latest`, `@v/v0.8.2.mod`, and `https://api.github.com/repos/dominikh/go-tools/releases/tags/2026.2`
- `https://proxy.golang.org/github.com/golangci/golangci-lint/v2/@latest`, `@v/v2.16.0.mod`, and `https://api.github.com/repos/golangci/golangci-lint/releases`

### Inferred / Recommended

- **Pin exact versions in CI and quality-gate scripts**, e.g.:
  - `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...`
  - `go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...`
  - `golangci-lint` `v2.16.0` (installed via official binary release / `golangci-lint-action` pinned to `v2.16.0` or `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0`).
- **Do NOT add `golangci-lint` (~207 `require` lines, GPL-3.0) to root `go.mod` `tool` directives**, as doing so pollutes root `go.sum` and the consumer module graph. Keep root `go.mod` strictly limited to runtime SDK dependencies (initially only `github.com/coder/websocket@v1.8.16`).
- Because `golangci-lint` v2 is GPL-3.0 and invoked strictly as an out-of-process CLI linter during development/CI (never imported or linked into GoFlux binaries), it has zero license impact on GoFlux's Apache-2.0 SDK code.

---

## 5. Agent Rules Activation & Git Worktree Verification

### Observed

1. **Antigravity Rules Discovery** (verified from `/home/maybeizen/.gemini/antigravity/builtin/skills/agy-customizations/SKILL.md` and `docs/rules.md`):
   - Antigravity discovers `GEMINI.md`, `AGENTS.md`, and `.agents/rules/*.md` hierarchically by walking up from CWD to the Git repository root.
   - Standalone `AGENTS.md` / `GEMINI.md` files are always active for their directory scope.
   - `.agents/rules/*.md` files with `trigger: always_on` in YAML frontmatter are loaded unconditionally; `trigger: model_decision` uses progressive disclosure.
   - Limits: 24,000 bytes per rule file; 20,000-token aggregate rules budget; automatic path-based deduplication.
   - **Repository verification:** All 5 files in `.agents/rules/` were inspected:
     - `01-architecture.md` (968 B) — `trigger: always_on`
     - `02-quality.md` (919 B) — `trigger: always_on`
     - `03-git.md` (629 B) — `trigger: always_on`
     - `04-security-and-provenance.md` (965 B) — `trigger: always_on`
     - `05-collaboration.md` (800 B) — `trigger: always_on`
     - Total size: ~4.3 KB (well within per-file and aggregate budgets).
2. **Codex CLI `AGENTS.md` Discovery** (verified from OpenAI Codex documentation):
   - Codex discovers `AGENTS.override.md` (preferred) or `AGENTS.md` walking from the Git repository root down to the launch directory (at most one file per directory, concatenated root-to-leaf, default 32 KiB `project_doc_max_bytes` cap).
   - Codex does **not** automatically discover `.agents/rules/*.md`.
   - **Repository verification:** Root `AGENTS.md` explicitly instructs agents (specifically naming Codex as well as Antigravity) to read `GOAL.md`, `PROMPT.md`, and all five `.agents/rules/*.md` files before making changes, closing the discovery gap.
3. **Git Worktree Support** (verified locally):
   - `git --version`: **`git version 2.56.1`**.
   - `git worktree list`: succeeds and reports `/run/media/maybeizen/External/projects/active/goflux 993a38f [dev]`.
   - `git worktree add ../goflux-<task> -b <type>/<task> dev` is fully supported for isolated concurrent agent branches while keeping `dev` owned by the designated integrator.

---

## 6. Design Notes: `tools/covercheck/` & Offline HTTP/WS Test Harness

### 6.1 `tools/covercheck/` (Strict Integer Statement Coverage Gate)

`go tool cover -func` formats percentages to one decimal place (`99.96%` rounds to `100.0%`), which violates GoFlux's rule against rounding or skipping statements.

**Recommended design (`tools/covercheck/main.go`, zero external dependencies):**

1. **Input:** A coverage profile produced by:
   ```bash
   go test -covermode=atomic -coverpkg=./... -coverprofile=coverage.out ./...
   ```
   (or per-package `go test -covermode=atomic -coverprofile=...` over the enumerated shipped SDK package list).
2. **Parser:** Read the `mode: ...` header and parse every subsequent line `<file>:<startLine>.<startCol>,<endLine>.<endCol> <numStmt> <count>` using standard library `strings` + `strconv` (no `x/tools` dependency needed).
3. **Deduplication / aggregation:** For profiles generated with `-coverpkg` (where multiple test binaries emit the same block), merge identical `(file, blockRange)` keys by summing `count` (preserving `numStmt` once per unique block).
4. **Scope filtering (explicit allowlist, never silent):**
   - Accept `-module <modulePath>` and `-packages <comma-or-file-list>` derived from `go list ./...` filtered explicitly to shipped SDK packages (excluding `./examples/...`, `./tools/...`, `./internal/testkit/...` by documented rule).
   - **Fail if any expected shipped package has `totalStmts == 0`** (catches accidentally untested packages or empty coverage profiles).
5. **Strict integer check:**
   - Track exact `int64` counters `coveredStmts` and `totalStmts` per package and in aggregate.
   - Pass **only** if `coveredStmts == totalStmts && totalStmts > 0` for **every** shipped package AND in aggregate.
   - On failure, exit non-zero and print exact uncovered blocks (`<file>:<startLine>-<endLine> (<numStmt> stmts)`) and exact integer ratios (`covered/total`) per package.
6. **Self-tests:** Ship `tools/covercheck/main_test.go` covering 100% of `covercheck` itself (valid 100%, 99.96% failing case, duplicate block merging, missing/empty package failure, malformed profile error).

### 6.2 Offline HTTP/WS Test Harness (`internal/clock/` & `internal/testkit/`)

To achieve 100% deterministic unit coverage with zero live calls and zero `time.Sleep` synchronization:

1. **Deterministic Clock (`internal/clock/`):**
   - Define narrow `Clock` interface: `Now() time.Time`, `NewTimer(d time.Duration) Timer`, `NewTicker(d time.Duration) Ticker` (plus `AfterFunc` if needed).
   - `RealClock` wraps standard `time`.
   - `FakeClock` (in `internal/clock` or `internal/testkit`) provides thread-safe `Advance(d)`, `Set(t)`, and `WaitForWaiters(n)` / `WaitForTimer()` synchronization barriers so heartbeat loops, rate-limit reset waits, and reconnect backoff tests advance deterministically without race conditions or real delays.
2. **Offline HTTP Harness (`internal/testkit/http.go`):**
   - Provide both:
     - **In-memory `RoundTripper` (`FakeTransport`)**: zero sockets, supports scripted response queues, request inspection (method, path, headers, body), deterministic error injection (`io.ErrUnexpectedEOF`, `context.Canceled`, mid-body read failure), and redirect-chain testing (verifying `Authorization: Bot ...` is stripped on cross-host redirects).
     - **Loopback `httptest.NewServer` helper**: for full `net/http` stack tests (TLS/HTTP2/redirect/multipart streaming behavior).
   - Include reusable fixture builders for Fluxer `/.well-known/fluxer` discovery payloads, `/v1` JSON errors (string codes + validation details), and `X-RateLimit-*` / `429` (`retry_after` float + `Retry-After` int) responses.
3. **Offline WebSocket Harness (`internal/testkit/ws.go`):**
   - **Layer 1 — Scripted `FakeWSConn` (implements `gateway.Conn`):**
     - Channel-backed deterministic frame injector (`EnqueueText`, `EnqueueBinary`, `EnqueueClose(code, reason)`, `EnqueueError(err)`) and outbound frame recorder (`SentFrames()`, `WaitForSent(n)`).
     - Enables instant, deterministic unit testing of every Gateway state-machine branch: `Hello` -> heartbeat -> `Identify` -> `Ready`, `Resume`, `Reconnect`, `InvalidSession`, heartbeat ACK timeout, concurrent `Close()` from inside a handler, bounded queue overflow, unknown dispatch events, and `Read`/`Write`/`Close` error paths.
   - **Layer 2 — Loopback RFC 6455 test server (`httptest.NewServer` + `coder/websocket.Accept`):**
     - Used specifically to test the real `coder/websocket` adapter (`gateway.NewDefaultDialer`), verifying URL query-param preservation, HTTP upgrade errors, `SetReadLimit` enforcement, real WebSocket close frames/codes, and `context.Context` cancellation over loopback TCP.

---

## 7. Summary of Recommended Decisions for `docs/adr/0002-dependencies.md`

| Decision Area | Recommendation | Pinned Version |
| --- | --- | --- |
| **Go toolchain** | Target `go1.27.5` in CI/dev (`go 1.26.0` + `toolchain go1.27.5`, or `go 1.27.5`) | `go1.27.5` |
| **Core WebSocket library** | `github.com/coder/websocket` behind `gateway.Conn`/`Dialer` interface | `v1.8.16` (ISC, 0 deps) |
| **zstd compression** | `github.com/klauspost/compress` — **deferred to Phase 4** | `v1.20.5` (BSD-3-Clause) |
| **Rate limiting** | Custom `internal/ratelimit` with injectable `clock.Clock`; defer `golang.org/x/time` | `v0.16.0` (optional/deferred) |
| **OAuth2** | `golang.org/x/oauth2` — **deferred to Phase 5** | `v0.38.0` (BSD-3-Clause) |
| **Voice (LiveKit)** | `github.com/livekit/server-sdk-go/v2` — **deferred to Phase 5** (isolate module) | `v2.20.1` (Apache-2.0, ~113 deps) |
| **OpenAPI 3.1 tooling** | Dev-only contract validation (`kin-openapi` / selective `oapi-codegen`); never runtime | `kin-openapi v0.154.0`, `oapi-codegen/v2 v2.9.0` |
| **Vulnerability scanner** | `golang.org/x/vuln/cmd/govulncheck` (CLI, Go 1.27 ready) | `v1.11.0` |
| **Static analyzer** | `honnef.co/go/tools/cmd/staticcheck` (CLI, Go 1.27 ready) | `v0.8.2` (`2026.2.2`) |
| **Meta-linter** | `github.com/golangci/golangci-lint/v2/cmd/golangci-lint` (CLI, Go 1.27 ready) | `v2.16.0` |
