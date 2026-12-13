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
| `P2B-ADR-0007` | P2 | Lead / Integrator | `0bba7b9` | `dev` (root) | `docs/adr/0007-client-naming-and-event-system.md`, `GOAL.md`, `.agents/rules/01-architecture.md`, `docs/adr/0001*`, `docs/adr/0006*` | `P2A-GW` | `INTEGRATED` | `b034667` |
| `P2B-MODELS` | P2 | Lead / Integrator | `b034667` | `dev` (root) | `model/{guild,role,member,guild_test}.go` | `P2B-ADR-0007` | `INTEGRATED` | `d25599e` |
| `P2B-EVENTS` | P2 | Lead / Integrator | `d25599e` | `dev` (root) | `events/{event,lifecycle,message,channel,guild,member_role,reaction_user,registry,dispatcher,*_test}.go` | `P2B-MODELS` | `INTEGRATED` | `00c8a79`, `b33be24`, `e55ef4d` |
| `P2B-CLIENT` | P2 | Lead / Integrator | `b33be24` | `dev` (root) | `gateway/client.go`, `client.go`, `config.go`, `errors.go`, `handlers.go`, `rest_methods.go`, `client_test.go`, `handlers_test.go`, `integration_test.go` | `P2B-EVENTS` | `INTEGRATED` | `ab76e42`, `e2fcb9f`, `aee198e`, `e55ef4d` |
| `P2B-DOCS-EX` | P2 | Lead / Integrator | `aee198e` | `dev` (root) | `examples/{ping,event-handlers,message-logger,reactions,custom-instance,graceful-shutdown,raw-events}/main.go`, `docs/events/overview.md`, `README.md`, `Makefile`, `docs/api/coverage.*` | `P2B-CLIENT` | `INTEGRATED` | `a620d96`, `9db29c4` |
| `P3-EXPAND` | P3 | Unassigned | — | worktree TBD | Remaining REST resources (guilds, members, roles, bans, webhooks, threads), optional opt-in state cache, multi-shard manager | `P2B-DOCS-EX` | `READY` | — |

## Phase 2B Verification Evidence (`2026-12-13`)

- **Go toolchain:** `go version go1.27.5 linux/amd64`
- **Dependencies:** No new external dependencies added in Phase 2B (stdlib only; existing `github.com/coder/websocket@v1.8.16` and `github.com/klauspost/compress@v1.20.5` unchanged).
- **Independent second-agent review:** Completed (`research` subagent `5e8ef7dd`) on `events/`, root `goflux`, `gateway/client.go`, and `integration_test.go`. Identified 1 HIGH (potential deadlock between `Client.Close()` and `handleGatewayError` under backpressure), 3 MEDIUM (in-session non-disconnect Gateway errors flipping `IsReady()` and emitting spurious disconnect/reconnect events, concurrent `Open`/`Close` race, typed-nil func passing `AddHandler` validation), 2 LOW (`BackpressureDropNewest` lock scope, `events.AddHandler[events.Event]` wildcard mapping), and 1 NOTE (`Close()` GoDoc handler warning) — all addressed in `e55ef4d` with regression tests.
- **`make check` + `make lint` + `make vuln`:** exit `0`
  - `gofmt -l`, `go mod verify`, `go build ./...`, `go vet ./...`: clean
  - `tools/covercheck` (exact integer counters):
    - `github.com/maybeizen/goflux`: `390/390` statements `[PASS]`
    - `github.com/maybeizen/goflux/discovery`: `127/127` statements `[PASS]`
    - `github.com/maybeizen/goflux/events`: `284/284` statements `[PASS]`
    - `github.com/maybeizen/goflux/gateway`: `547/547` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/clock`: `10/10` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/ratelimit`: `123/123` statements `[PASS]`
    - `github.com/maybeizen/goflux/model`: `133/133` statements `[PASS]`
    - `github.com/maybeizen/goflux/rest`: `481/481` statements `[PASS]`
    - **`TOTAL PRODUCTION: 2095/2095 statements`**
  - `go test -race -count=1 ./...` & `go test -race -count=5 . ./events ./gateway`: `PASS`
  - Fuzz smoke targets: all 8 fuzzers including `FuzzRegistryDecode` (`225,960` execs) — `PASS`
  - `staticcheck@v0.8.2`: `0 issues`; `golangci-lint@v2.16.0`: `0 issues.`; `govulncheck@v1.11.0`: `No vulnerabilities found.`
- **Benchmarks (`go test -bench=. -benchmem ./events`):**
  - `BenchmarkDispatchSingleHandler-8`: `267.3 ns/op`, `0 B/op`, `0 allocs/op`
  - `BenchmarkDispatchMultipleHandlers-8`: `415.5 ns/op`, `127 B/op`, `0 allocs/op`
  - `BenchmarkRegisterRemove-8`: `266.7 ns/op`, `120 B/op`, `5 allocs/op`
  - `BenchmarkRegistryDecode-8`: `2866 ns/op`, `817 B/op`, `13 allocs/op`
- **API & Event Coverage:** `30 / 153` bot-applicable REST operations, `10 / 18` Gateway opcodes, and `26 / 68` Gateway dispatch events implemented and verified offline (`docs/api/coverage.md`, `docs/api/coverage.json`).

## Recommended Next Milestone (Phase 3)

- **`P3-EXPAND`:** Guild/member/role/ban/webhook REST wrappers, opt-in bounded state cache (`state/`), multi-shard coordination (`sharding/`), and optional live smoke-test suite (`-tags=integration`) once owner authorizes a test instance and token.
