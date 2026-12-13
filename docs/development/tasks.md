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
| `P1A-MOD-001` | P1 | Lead / Integrator | `15ad52e` | `dev` (root) | `model/{user,channel,message,resource_test}.go` | `P0-MOD-004` | `INTEGRATED` | `d732907`, `2212db7` |
| `P1A-DISC-001` | P1 | Lead / Integrator | `d732907` | `dev` (root) | `internal/clock/*`, `internal/testkit/clock.go`, `discovery/*` | `P1A-MOD-001` | `INTEGRATED` | `0651b04`, `75bec89` |
| `P1A-RL-001` | P1 | Lead / Integrator | `0651b04` | `dev` (root) | `internal/ratelimit/*` | `P1A-DISC-001` | `INTEGRATED` | `872a325`, `75bec89` |
| `P1A-REST-001` | P1 | Lead / Integrator | `872a325` | `dev` (root) | `rest/{client,users,channels,messages}*`, `examples/rest/*`, `docs/api/coverage.*` | `P1A-RL-001` | `INTEGRATED` | `77b5f8e`, `d4e540b`, `9cfe477`, `bb59431`, `75bec89` |
| `P1B-MOD-001` | P1 | Lead / Integrator | `308a859` | `dev` (root) | `model/{embed,attachment,emoji,permission,invite,message,channel,phase1b_test}.go` | `P1A-REST-001` | `INTEGRATED` | `02a5d1b`, `51ad786` |
| `P1B-MP-001` | P1 | Lead / Integrator | `02a5d1b` | `dev` (root) | `rest/{multipart,multipart_test}.go` | `P1B-MOD-001` | `INTEGRATED` | `2cbd821`, `51ad786` |
| `P1B-MSG-001` | P1 | Lead / Integrator | `2cbd821` | `dev` (root) | `rest/{messages,messages_test}.go` | `P1B-MP-001` | `INTEGRATED` | `964c73f`, `51ad786` |
| `P1B-CH-001` | P1 | Lead / Integrator | `964c73f` | `dev` (root) | `rest/{channels,invites,channels_invites_test}.go` | `P1B-MSG-001` | `INTEGRATED` | `43d89f1` |
| `P1B-RXN-001` | P1 | Lead / Integrator | `43d89f1` | `dev` (root) | `rest/{reactions,reactions_test}.go`, `model/emoji.go` | `P1B-CH-001` | `INTEGRATED` | `55d57ab`, `51ad786` |
| `P1B-EX-001` | P1 | Lead / Integrator | `55d57ab` | `dev` (root) | `examples/{messaging,attachments}/main.go`, `Makefile`, `docs/api/coverage.*` | `P1B-RXN-001` | `INTEGRATED` | `e017685` |
| `P2A-GW-001` | P2 | Unassigned | `51ad786` | worktree TBD | `rest/gateway.go` (`GET /v1/gateway/bot`), `gateway/*` (`coder/websocket@v1.8.16` behind `Dialer`/`Conn` interface), `events/*` | `P1B-EX-001` | `READY` | — |

## Phase 1B Verification Evidence (`2026-12-12`)

- **Go toolchain:** `go version go1.27.5 linux/amd64` (zero external runtime dependencies)
- **Independent second-agent review:** Completed (`research` subagent `43fcb790`) on Phase 1B multipart, messages, channels, invites, reactions, and models. Caught 1 HIGH (`.`/`..` emoji path traversal), 1 MEDIUM (control chars in multipart `File.Name`/`ContentType`), and 4 LOW findings (`RFC3339Nano` pin cursor, `ErrInsecureScheme` passthrough in `doMultipart`, pre-allocation `validateFiles`, stale GoDoc) — all 6 fixed in `51ad786` with regression tests.
- **`make check`:** exit `0`
  - `gofmt -l`, `go mod verify`, `go build ./...`, `go vet ./...`: clean
  - `tools/covercheck` (exact integer counters):
    - `github.com/maybeizen/goflux/discovery`: `127/127` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/clock`: `10/10` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/ratelimit`: `123/123` statements `[PASS]`
    - `github.com/maybeizen/goflux/model`: `133/133` statements `[PASS]`
    - `github.com/maybeizen/goflux/rest`: `477/477` statements `[PASS]`
    - **`TOTAL PRODUCTION: 870/870 statements`**
  - `go test -race -count=1 ./...`: `PASS` across all 6 test packages
  - Fuzz smoke targets: `FuzzSnowflake` (`697,063` execs), `FuzzPermissions` (`329,726` execs), `FuzzReactionEmoji` (`480,571` execs), `FuzzEncodeEmojiSegment` (`139,685` execs) — all `PASS`
- **`make lint`:** exit `0` (`staticcheck@v0.8.2`: 0 issues; `golangci-lint@v2.16.0`: `0 issues.`)
- **`make vuln`:** exit `0` (`govulncheck@v1.11.0`: `No vulnerabilities found.`)
- **API Coverage:** `29 / 153` bot-applicable REST operations implemented and tested against offline `httptest` contracts (`docs/api/coverage.md`, `docs/api/coverage.json`).

## Remaining REST Work & Recommendations for Phase 2A

- **Remaining REST categories (deferred to Phase 3):** Guilds/members/roles/bans/emojis/stickers, threads/forums/stages, presigned attachment uploads (`/attachments` + `/complete`), webhooks, and user DM management.
- **Recommended Phase 2A (`P2A-GW-001`):** Add `GET /v1/gateway/bot` in `rest/`, introduce `github.com/coder/websocket@v1.8.16` behind a narrow `gateway.Dialer`/`gateway.Conn` interface (per ADR 0002 & ADR 0005), build deterministic offline fake-WS harness, and implement Gateway v1 lifecycle (`Hello`, `Heartbeat` with post-dispatch `seq` pruning safety, raw-token `Identify` with `ignored_events`, `Ready`, `Resume`, `Reconnect`, typed dispatch events, and root `Session` facade).
