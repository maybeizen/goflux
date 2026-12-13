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
| `P3A-ADMIN` | P3 | Lead / Integrator | `f63bb8e` | `dev` (root) | `model/{permission,guild,member,role,ban,auditlog}*`, `rest/{audit_reason,guilds,members,roles,bans,auditlog}*`, `permissions/*`, `guilds.go`, `examples/*`, `docs/permissions/overview.md` | `P2B-CLIENT` | `INTEGRATED` | `3f43a01`..`3f36946` |
| `P3B-COMMUNITY` | P3 | Lead / Integrator | `3f36946` | `dev` (root) | `model/{webhook,sticker,emoji,invite}*`, `rest/{client,multipart,webhooks,invites,emojis,stickers}*`, `assets/*`, `community.go`, `events/community.go`, `examples/*`, `docs/webhooks/overview.md` | `P3A-ADMIN` | `INTEGRATED` | `63952e3`..`fa208ea` |
| `P3C-THREADS` | P3 | Lead / Integrator | `fa208ea` | `dev` (root) | `model/thread.go`, `rest/threads.go`, `rest/threads_test.go`, `events/thread.go`, `events/registry.go`, `events/models_registry_test.go` | `P3B-COMMUNITY` | `INTEGRATED` | `75a222d` |
| `P3C-RESOURCES` | P3 | Lead / Integrator | `75a222d` | `dev` (root) | `model/resources.go`, `rest/users.go`, `rest/polls_channels.go`, `rest/stages_discovery.go`, `rest/resources_test.go` | `P3C-THREADS` | `INTEGRATED` | `4548352` |
| `P3C-CONSOLIDATE` | P3 | Lead / Integrator | `4548352` | `dev` (root) | `rest/bench_test.go`, `examples/{threads,bot-metadata,api-errors}/main.go`, `README.md`, `docs/api/coverage.*` | `P3C-RESOURCES` | `INTEGRATED` | `f98387a` |
| `P4A-STATE-CACHE` | P4 | Unassigned | — | worktree TBD | Optional, concurrency-safe, bounded resource caching and state management (`state/`) | `P3C-CONSOLIDATE` | `READY` | — |

## Phase 3C Verification Evidence (`2026-12-13`)

- **Go toolchain:** `go version go1.27.5 linux/amd64`
- **Pinned Fluxer API Baseline:** OpenAPI 3.1.0 (`X-Fluxer-Version: 2026.1212.230836`, SHA-256 `2b553951720ec30b23056e71f77a739e5ebfa82710321ecdd7d1d8e9e00dd8a6`).
- **Dependencies:** No new external dependencies added in Phase 3C (stdlib only; `github.com/coder/websocket@v1.8.16` and `github.com/klauspost/compress@v1.20.5` unchanged).
- **`make check` + `make lint` + `make vuln`:** exit `0`
  - `gofmt -l`, `go mod verify`, `go build ./...`, `go vet ./...`: clean (all 30 examples compile)
  - `tools/covercheck` (exact integer counters):
    - `github.com/maybeizen/goflux`: `554/554` statements `[PASS]`
    - `github.com/maybeizen/goflux/assets`: `65/65` statements `[PASS]`
    - `github.com/maybeizen/goflux/discovery`: `127/127` statements `[PASS]`
    - `github.com/maybeizen/goflux/events`: `321/321` statements `[PASS]`
    - `github.com/maybeizen/goflux/gateway`: `547/547` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/clock`: `10/10` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/ratelimit`: `123/123` statements `[PASS]`
    - `github.com/maybeizen/goflux/model`: `161/161` statements `[PASS]`
    - `github.com/maybeizen/goflux/permissions`: `93/93` statements `[PASS]`
    - `github.com/maybeizen/goflux/rest`: `1321/1321` statements `[PASS]`
    - **`TOTAL PRODUCTION: 3322/3322 statements`**
  - `go test -race -count=1 ./...`: `PASS` across all 11 test packages
  - Fuzz smoke targets: all 10 fuzzers `PASS`
  - `staticcheck@v0.8.2`: `0 issues`; `golangci-lint@v2.16.0`: `0 issues.`; `govulncheck@v1.11.0`: `No vulnerabilities found.`
- **REST Performance Baseline (`go test -bench=. -benchmem -run='^$' ./rest`, `linux/amd64`, Intel i5-1135G7):**
  - `BenchmarkRESTCurrentUser-8`: `36,134 ns/op`, `7,793 B/op`, `91 allocs/op`
  - `BenchmarkRESTChannelMessageSend-8`: `44,645 ns/op`, `9,625 B/op`, `113 allocs/op`
  - `BenchmarkParseWebhookURL-8`: `1,200 ns/op`, `560 B/op`, `11 allocs/op`
  - `BenchmarkSnowflakeAndPermissionsJSON-8`: `2,074 ns/op`, `240 B/op`, `10 allocs/op`
  - `BenchmarkAPIErrorDecode-8`: `413.6 ns/op`, `80 B/op`, `1 allocs/op`
  - `BenchmarkWebhookExecuteWithFile-8`: `66,256 ns/op`, `11,519 B/op`, `149 allocs/op`
- **Consolidated API Coverage:**
  - In-scope bot-accessible REST inventory: `111 / 140` (`79.3%`) implemented & tested offline; `29` specialized/advanced endpoints remain `planned`; `13` user-client/sudo-only endpoints explicitly classified `out_of_scope`.
  - Webhook-token REST operations (tracked separately): `7 / 7` core operations implemented & tested offline.
  - Gateway: `10 / 18` opcodes and `39 / 68` dispatch events implemented & tested offline.

## Recommended Next Milestone (Phase 4A)

- **`P4A-STATE-CACHE`:** Optional, concurrency-safe, bounded resource caching (`state/`) decoupled from `goflux.Client` so lightweight bots can continue running with zero cache overhead.
