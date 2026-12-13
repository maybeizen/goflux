# ADR 0002: Toolchain, Dependencies, and Supply-Chain Policy

- **Status:** Accepted (Phase 0 baseline)
- **Date:** 2026-12-12
- **Sources:** `docs/research/toolchain.md`, `docs/research/fluxer-protocol.md`

## Context

GoFlux requires reproducible builds, minimal mandatory runtime dependencies, strict license hygiene (Apache-2.0 core; zero AGPL code copied into the SDK), and pinned quality/security tools.

## Decision

1. **Go toolchain:** Pin `go 1.27.5` (and `toolchain go1.27.5`) in `go.mod` and CI. As of `2026-12-12`, Go `1.27.5` (released `2026-12-08`) is the verified latest stable patched release, addressing security issues in `net/http`, `encoding/json`, `mime`, and `mime/multipart`. Any future lowering of the minimum `go` directive requires explicit compatibility tests and a superseding ADR.
2. **Stdlib-first core:** Phase 0 (`model/`, `tools/covercheck/`) and Phase 1 (`discovery/`, `rest/`, `internal/clock`, `internal/ratelimit`, `internal/retry`) use the Go standard library exclusively (`zero` external runtime dependencies).
3. **WebSocket transport (Phase 2):** Select **`github.com/coder/websocket@v1.8.16`** (ISC license, zero runtime dependencies, `go 1.26`, zero `vuln.go.dev` entries) over `github.com/gorilla/websocket@v1.5.3` (low maintenance, no native `context.Context` on Read/Write, panics on concurrent writes). Hide it behind a narrow `gateway.Dialer` / `gateway.Conn` interface. Do not add it to `go.mod` until Phase 2 implements the adapter.
4. **Deferred optional dependencies (not added in Phase 0–1):**
   - `github.com/klauspost/compress@v1.20.5` (BSD-3-Clause) — deferred to Phase 4 (`zstd-stream` continuous Gateway compression).
   - `golang.org/x/time@v0.16.0` (BSD-3-Clause) — not needed; Fluxer's continuous-refill route/global buckets require a custom `internal/ratelimit` with injectable `clock.Clock`.
   - `golang.org/x/oauth2@v0.38.0` (BSD-3-Clause) — deferred to Phase 5 (`oauth2/`).
   - `github.com/livekit/server-sdk-go/v2@v2.20.1` (Apache-2.0, ~113 transitive deps) — deferred to Phase 5 (`voice/`, candidate separate `voice/go.mod`).
5. **OpenAPI 3.1.0 (`openapi.json`) & code generation:** Fluxer's `openapi.json` declares **`AGPL-3.0`**. GoFlux will **not** commit `openapi.json` into the repository or generate redistributed SDK source files from it. All models and routes are hand-authored independently against Fluxer's documented wire contracts; `spec/manifest.json` records the SHA-256 and manual drift-check procedure.
6. **Pinned dev/CI quality tools (kept out of root `go.mod` runtime dependencies):**
   - `golang.org/x/vuln/cmd/govulncheck@v1.11.0` (BSD-3-Clause)
   - `honnef.co/go/tools/cmd/staticcheck@v0.8.2` (`2026.2.2`, MIT)
   - `github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0` (GPL-3.0 CLI tool only, never linked into SDK)

## Consequences

- Phase 0–1 builds with zero third-party runtime dependencies and clean `go mod verify`.
- Avoids AGPL license contamination while maintaining traceable schema drift detection.
- `coder/websocket` gives first-class context cancellation and clean close-code handling in Phase 2.
