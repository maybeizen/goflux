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
| `P1B-REST-002` | P1 | Unassigned | `75bec89` | worktree TBD | Message history (`GET /channels/{id}/messages`), message get/edit/delete, bulk delete, channel patch/delete, current bot guilds (`GET /users/@me/guilds`), and `GET /gateway/bot` | `P1A-REST-001` | `READY` | — |
| `P2-GW-001` | P2 | Unassigned | — | worktree TBD | `gateway/*`, `events/*`, root facade, `examples/ping/*` | `P1B-REST-002` | `READY` | — |

## Phase 1A Verification Evidence (`2026-12-12`)

- **Go toolchain:** `go version go1.27.5 linux/amd64` (module path updated by owner to `github.com/maybeizen/goflux`)
- **Independent second-agent review:** Completed (`research` subagent `1bfea61d`) on `discovery`, `internal/ratelimit`, `rest`, and `model`. Caught 1 HIGH (`majorParam` bucket collision) and 2 MEDIUM findings (HTTPS->HTTP downgrade redirects; `validateWSURL` rejecting Gateway query params) — all 3 fixed in `75bec89` with regression tests.
- **`make check`:** exit `0`
  - `gofmt -l`, `go mod verify`, `go build ./...`, `go vet ./...`: clean
  - `tools/covercheck` (exact integer counters):
    - `github.com/maybeizen/goflux/discovery`: `127/127` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/clock`: `10/10` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/ratelimit`: `123/123` statements `[PASS]`
    - `github.com/maybeizen/goflux/model`: `95/95` statements `[PASS]`
    - `github.com/maybeizen/goflux/rest`: `131/131` statements `[PASS]`
    - **`TOTAL PRODUCTION: 486/486 statements`**
  - `go test -race -count=1 ./...`: `PASS` across all 6 test packages
  - `go test ./model -run='^$' -fuzz='^FuzzSnowflake$' -fuzztime=5s`: `PASS` (`705,029` execs, `0` failures)
- **`make lint`:** exit `0` (`staticcheck@v0.8.2`: 0 issues; `golangci-lint@v2.16.0`: `0 issues.`)
- **`make vuln`:** exit `0` (`govulncheck@v1.11.0`: `No vulnerabilities found.`)
- **Offline vs Live:** All Phase 1A tests are deterministic offline `httptest`/fake-clock contract tests; no live Fluxer server calls or real bot tokens were used.

## Open Blockers & Owner Decisions Needed

1. **Owner uncommitted edits:** Local modifications to `go.mod`, `README.md`, `examples/modelcheck/main.go`, and `model/model_test.go` (updating the module path to `github.com/maybeizen/goflux`) were preserved untouched/unstaged for the owner to commit.
2. **License confirmation:** `LICENSE` is proposed as `Apache-2.0` per `GOAL.md`; confirm before publication.
3. **Live integration testing:** Authorized smoke tests against a real or local test Fluxer instance remain opt-in and unrun pending owner authorization and test credentials.
4. **Next milestone:** Phase 1B (`P1B-REST-002` — message history/edit/delete, channel patch/delete, attachments/multipart, and `GET /v1/gateway/bot`).
