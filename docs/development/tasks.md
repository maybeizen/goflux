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
| `P1-DISC-001` | P1 | Unassigned | `f1312e5` | worktree TBD | `discovery/*`, `internal/clock/*` | `P0-MOD-004` | `READY` | — |
| `P1-REST-001` | P1 | Unassigned | — | worktree TBD | `rest/*`, `internal/ratelimit/*`, `internal/retry/*`, `examples/restbot/*` | `P1-DISC-001` | `READY` | — |
| `P2-GW-001` | P2 | Unassigned | — | worktree TBD | `gateway/*`, `events/*`, root facade, `examples/ping/*` | `P1-REST-001` | `READY` | — |

## Phase 0 Verification Evidence (`2026-12-12`)

- **Go toolchain:** `go version go1.27.5 linux/amd64`
- **`make check`:** exit `0`
  - `gofmt -l`: clean
  - `go mod verify`: `all modules verified`
  - `go build ./...`: clean
  - `go vet ./...`: clean
  - `tools/covercheck`: `example.com/goflux/model` = `90/90` statements (`100%` exact integer match, `[PASS]`); `TOTAL PRODUCTION: 90/90 statements`; excluded non-production: `examples/modelcheck`, `tools/covercheck`
  - `go test -race -count=1 ./...`: `PASS` (`example.com/goflux/model`, `example.com/goflux/tools/covercheck`)
  - `go test ./model -run='^$' -fuzz='^FuzzSnowflake$' -fuzztime=5s`: `PASS` (`546,945` execs, `0` failures)
- **`make lint`:** exit `0` (`staticcheck@v0.8.2`: 0 issues; `golangci-lint@v2.16.0`: `0 issues.`)
- **`make vuln`:** exit `0` (`govulncheck@v1.11.0`: `No vulnerabilities found.`)
- **`go run ./examples/modelcheck`:** exit `0` (`Channel 1234567890123456789 patch: {"name":"announcements","topic":null}`)

## Open Blockers & Owner Decisions Needed

1. **Canonical Go module path:** Currently using temporary `example.com/goflux` in `go.mod` because no remote repository or GitHub owner is configured. Must be replaced consistently before any remote push or publication.
2. **License confirmation:** `LICENSE` is proposed as `Apache-2.0` per `GOAL.md`; confirm with owner Briar before publication.
3. **Empty `PROMPT.md`:** A 0-byte `PROMPT.md` existed in the working directory at preflight and has been left untracked/untouched to preserve user files.
4. **Independent review:** Phase 0 bootstrap commits were authored by a single coordinator session; independent second-agent review of `tools/covercheck/` and `model/` is pending.
5. **Phase 1 authorization:** Phase 0 gates are green; ready to start Wave C (`P1-DISC-001` + `P1-REST-001`) in isolated worktrees once owner confirms.
