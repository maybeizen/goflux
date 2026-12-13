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
| `P2A-GW` | P2 | Lead / Integrator | `6d71151` | `dev` (root) | `model/gateway.go`, `rest/gateway*`, `gateway/*`, `docs/gateway/overview.md`, `examples/gateway/main.go` | `P1B-REST` | `INTEGRATED` | `f02236f`..`0bba7b9` |
| `P2B-CLIENT` | P2 | Lead / Integrator | `0bba7b9` | `dev` (root) | `docs/adr/0007*`, `model/{guild,role,member}*`, `events/*`, `client.go`, `config.go`, `errors.go`, `handlers.go`, `rest_methods.go`, `integration_test.go`, `examples/*`, `docs/events/overview.md` | `P2A-GW` | `INTEGRATED` | `b034667`..`f63bb8e` |
| `P3A-MODELS` | P3 | Lead / Integrator | `f63bb8e` | `dev` (root) | `model/{permission,guild,member,role,ban,auditlog,guild_test}.go` | `P2B-CLIENT` | `INTEGRATED` | `3f43a01` |
| `P3A-REST-GM` | P3 | Lead / Integrator | `3f43a01` | `dev` (root) | `rest/{audit_reason,client,guilds,members,guilds_members_test}.go` | `P3A-MODELS` | `INTEGRATED` | `57faa09`, `e2b8d35` |
| `P3A-REST-RM` | P3 | Lead / Integrator | `57faa09` | `dev` (root) | `rest/{roles,bans,auditlog,roles_moderation_test}.go` | `P3A-REST-GM` | `INTEGRATED` | `5e2c422` |
| `P3A-PERMS` | P3 | Lead / Integrator | `5e2c422` | `dev` (root) | `permissions/{calculate,hierarchy,permissions_test}.go` | `P3A-MODELS` | `INTEGRATED` | `b99b1d6`, `e2b8d35` |
| `P3A-CLIENT-DOCS` | P3 | Lead / Integrator | `b99b1d6` | `dev` (root) | `guilds.go`, `guilds_test.go`, `events/{guild,registry,models_registry_test}.go`, `examples/{guild-info,member-pagination,role-management,permission-checks,effective-permissions,audit-logs,moderation}/main.go`, `docs/permissions/overview.md`, `Makefile`, `docs/api/coverage.*` | `P3A-REST-RM`, `P3A-PERMS` | `INTEGRATED` | `424c6d4`, `621494e`, `e2b8d35` |
| `P3B-COMMUNITY` | P3 | Unassigned | — | worktree TBD | Webhooks, invites, emojis, stickers, and additional verified community REST endpoints | `P3A-CLIENT-DOCS` | `READY` | — |

## Phase 3A Verification Evidence (`2026-12-13`)

- **Go toolchain:** `go version go1.27.5 linux/amd64`
- **Dependencies:** No new external dependencies added in Phase 3A (stdlib only; `github.com/coder/websocket@v1.8.16` and `github.com/klauspost/compress@v1.20.5` unchanged).
- **Independent second-agent review:** Completed (`research` subagent `861a2812`) on `model/`, `rest/`, `permissions/`, `guilds.go`, and `events/`. **Zero Critical/High/Medium findings**; 3 Low edge-case findings (checking stalled pagination before callback invocation, excluding `@everyone` in `CanManageRole`/`CanManageMember`, preserving top-level `OnlineCount` in `GuildCreate.UnmarshalJSON`) + 1 defense-in-depth Note (stripping `X-Audit-Log-Reason` on cross-origin redirects) — all resolved in `e2b8d35`.
- **`make check` + `make lint` + `make vuln`:** exit `0`
  - `gofmt -l`, `go mod verify`, `go build ./...`, `go vet ./...`: clean (all 19 examples compile)
  - `tools/covercheck` (exact integer counters):
    - `github.com/maybeizen/goflux`: `478/478` statements `[PASS]`
    - `github.com/maybeizen/goflux/discovery`: `127/127` statements `[PASS]`
    - `github.com/maybeizen/goflux/events`: `288/288` statements `[PASS]`
    - `github.com/maybeizen/goflux/gateway`: `547/547` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/clock`: `10/10` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/ratelimit`: `123/123` statements `[PASS]`
    - `github.com/maybeizen/goflux/model`: `151/151` statements `[PASS]`
    - `github.com/maybeizen/goflux/permissions`: `93/93` statements `[PASS]`
    - `github.com/maybeizen/goflux/rest`: `725/725` statements `[PASS]`
    - **`TOTAL PRODUCTION: 2542/2542 statements`**
  - `go test -race -count=1 ./...` & `go test -race -count=30 ./gateway`: `PASS`
  - Fuzz smoke targets: all 9 fuzzers including `FuzzAuditLogDecode` (`343,522` execs) and `FuzzPermissions` (`362,671` execs) — `PASS`
  - `staticcheck@v0.8.2`: `0 issues`; `golangci-lint@v2.16.0`: `0 issues.`; `govulncheck@v1.11.0`: `No vulnerabilities found.`
- **API & Event Coverage:** `55 / 153` bot-applicable REST operations, `10 / 18` Gateway opcodes, and `28 / 68` Gateway dispatch events implemented and verified offline (`docs/api/coverage.md`, `docs/api/coverage.json`).

## Recommended Next Milestone (Phase 3B)

- **`P3B-COMMUNITY`:** Verified bot-accessible webhooks, guild invites, emojis, and stickers REST endpoints + models, examples, and coverage matrix updates.
