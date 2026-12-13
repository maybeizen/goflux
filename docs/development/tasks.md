# GoFlux Canonical Task Ledger

**Branch:** `dev` (edited only by the designated integrator)
**Status flow:** `READY` -> `CLAIMED` -> `IN_PROGRESS` -> `REVIEW` -> `INTEGRATED` (or `BLOCKED`)

## Active & Completed Tasks

| ID | Priority | Owner / Session | Base SHA | Branch / Worktree | Owned Files | Dependencies | Status | Dev Commit |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `P0-GIT-001` | P0 | Lead / Integrator | `1ffc977` | `dev` (root) | `GOAL.md`, `AGENTS.md`, `.agents/rules/*` | — | `INTEGRATED` | `993a38f` |
| `P0-RES-001` | P0 | R1–R5 Subagents + Lead | `993a38f` | `dev` (root) | `docs/research/*`, `spec/manifest.json`, `docs/api/coverage.*`, `docs/adr/0001..0006` | `P0-GIT-001` | `INTEGRATED` | `d468caa` |
| `P0-BOOT-002` | P0 | Lead / Integrator | `d468caa` | `dev` (root) | `README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`, `.gitignore`, `.editorconfig`, `.env.example`, `LICENSE`, `THIRD_PARTY_NOTICES.md`, `licenses/README.md`, `go.mod`, `docs/development/tasks.md` | `P0-RES-001` | `INTEGRATED` | `99fe93d` |
| `P0-GATE-003` | P0 | Lead / Integrator | `99fe93d` | `dev` (root) | `tools/covercheck/*`, `Makefile`, `.github/workflows/ci.yml` | `P0-BOOT-002` | `INTEGRATED` | `edf6f49`, `a687872` |
| `P0-MOD-004` | P0 | Lead / Integrator | `a687872` | `dev` (root) | `model/*`, `examples/modelcheck/*` | `P0-GATE-003` | `INTEGRATED` | `f1312e5` |
| `P1A-REST` | P1 | Lead / Integrator | `15ad52e` | `dev` (root) | `model/*`, `internal/clock/*`, `discovery/*`, `internal/ratelimit/*`, `rest/*`, `examples/rest/*` | `P0-MOD-004` | `INTEGRATED` | `d732907`..`15c9f89` |
| `P1B-REST` | P1 | Lead / Integrator | `308a859` | `dev` (root) | `model/*`, `rest/{multipart,messages,channels,invites,reactions}*`, `examples/{messaging,attachments}/*` | `P1A-REST` | `INTEGRATED` | `02a5d1b`..`6d71151` |
| `P2A-REST-GW` | P2 | Lead / Integrator | `6d71151` | `dev` (root) | `model/gateway.go`, `rest/gateway.go`, `rest/gateway_test.go` | `P1B-REST` | `INTEGRATED` | `f02236f` |
| `P2A-GW-PROTO` | P2 | Lead / Integrator | `f02236f` | `dev` (root) | `gateway/{doc,opcode,payload,closecode,errors,protocol_test}.go` | `P2A-REST-GW` | `INTEGRATED` | `42b9237` |
| `P2A-GW-TRANS` | P2 | Lead / Integrator | `42b9237` | `dev` (root) | `go.mod`, `go.sum`, `gateway/{transport,compression}*` | `P2A-GW-PROTO` | `INTEGRATED` | `421d05f` |
| `P2A-GW-CFG` | P2 | Lead / Integrator | `421d05f` | `dev` (root) | `gateway/{config,session,config_session_test}.go` | `P2A-GW-TRANS` | `INTEGRATED` | `3ffb0ad`, `1e32d32` |
| `P2A-GW-LIFE` | P2 | Lead / Integrator | `3ffb0ad` | `dev` (root) | `gateway/{client,client_test}.go`, `docs/gateway/overview.md`, `examples/gateway/main.go`, `THIRD_PARTY_NOTICES.md`, `Makefile`, `docs/api/coverage.*` | `P2A-GW-CFG` | `INTEGRATED` | `e14e277`, `ce291bc`, `1e32d32` |
| `P2B-EVENTS` | P2 | Unassigned | `1e32d32` | worktree TBD | `events/*` (typed dispatch models & registry), root `goflux` `Session` facade (`session.go`, `options.go`, `On...` handlers), `examples/ping/*` | `P2A-GW-LIFE` | `READY` | — |

## Phase 2A Verification Evidence (`2026-12-12`)

- **Go toolchain:** `go version go1.27.5 linux/amd64`
- **Direct runtime dependencies pinned:** `github.com/coder/websocket@v1.8.16` (ISC, 0 transitive deps), `github.com/klauspost/compress@v1.20.5` (BSD-3-Clause, 0 transitive deps)
- **Independent second-agent review:** Completed (`research` subagent `2e1b47d7`) on `gateway/`. Identified 3 HIGH (`ZstdStreamCodec` teardown race with `SendCommand`, untrusted `resume_gateway_url` origin/scheme & poison loop, stale-session sequence corruption) + 1 MEDIUM (`dispatchCh` blocking heartbeat timeout) + 2 LOW findings (concurrent `Close`/`Open` guard, stripping preexisting `compress`/`stream` query params when uncompressed) — all fixed in `1e32d32` with regression tests.
- **`make check` + `make lint` + `make vuln` + 5x gateway race:** exit `0`
  - `gofmt -l`, `go mod verify`, `go build ./...`, `go vet ./...`: clean
  - `tools/covercheck` (exact integer counters):
    - `github.com/maybeizen/goflux/discovery`: `127/127` statements `[PASS]`
    - `github.com/maybeizen/goflux/gateway`: `539/539` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/clock`: `10/10` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/ratelimit`: `123/123` statements `[PASS]`
    - `github.com/maybeizen/goflux/model`: `133/133` statements `[PASS]`
    - `github.com/maybeizen/goflux/rest`: `481/481` statements `[PASS]`
    - **`TOTAL PRODUCTION: 1413/1413 statements`**
  - `go test -race -count=1 ./...` & `go test -race -count=5 ./gateway`: `PASS` across all 7 test packages
  - Fuzz smoke targets: `FuzzSnowflake` (`702,103`), `FuzzPermissions` (`387,800`), `FuzzReactionEmoji` (`483,399`), `FuzzEncodeEmojiSegment` (`140,960`), `FuzzDecodeEnvelope` (`93,992`), `FuzzBuildGatewayURL` (`74,498`), `FuzzZstdDecompress` (`18,106`) — all `PASS`
  - `staticcheck@v0.8.2`: 0 issues; `golangci-lint@v2.16.0`: `0 issues.`; `govulncheck@v1.11.0`: `No vulnerabilities found.`
- **API Coverage:** `30 / 153` bot-applicable REST operations and `10 / 18` Gateway opcodes implemented and tested offline (`docs/api/coverage.md`, `docs/api/coverage.json`).

## Next Milestone (Phase 2B)

- **`P2B-EVENTS`:** Strongly typed Gateway dispatch event models (`READY`, `RESUMED`, `MESSAGE_CREATE`, `MESSAGE_UPDATE`, `MESSAGE_DELETE`, `CHANNEL_*`, `GUILD_*`, `REACTION_*`), typed handler registration (`OnMessageCreate`, unsubscribe closures, bounded dispatch), root `goflux.Session` facade composing `discovery`, `rest`, and `gateway`, and compilable `!ping` bot example.
