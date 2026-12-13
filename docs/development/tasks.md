# GoFlux Canonical Task Ledger

**Branch:** `dev` (edited only by the designated integrator)
**Status flow:** `READY` -> `CLAIMED` -> `IN_PROGRESS` -> `REVIEW` -> `INTEGRATED` (or `BLOCKED`)

## Active & Completed Tasks

| ID | Priority | Owner / Session | Base SHA | Branch / Worktree | Owned Files | Dependencies | Status | Dev Commit |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| `P0-GIT-001` | P0 | Lead / Integrator | `1ffc977` | `dev` (root) | `GOAL.md`, `AGENTS.md`, `.agents/rules/*` | — | `INTEGRATED` | `993a38f` |
| `P0-RES-001` | P0 | R1–R5 Subagents + Lead | `993a38f` | `dev` (root) | `docs/research/*`, `spec/manifest.json`, `docs/api/coverage.*`, `docs/adr/0001..0006` | `P0-GIT-001` | `INTEGRATED` | `d468caa` |
| `P0-BOOT-002` | P0 | Lead / Integrator | `d468caa` | `dev` (root) | `README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md`, `.gitignore`, `.editorconfig`, `.env.example`, `LICENSE`, `THIRD_PARTY_NOTICES.md`, `licenses/README.md`, `go.mod`, `docs/development/tasks.md` | `P0-RES-001` | `IN_PROGRESS` | — |
| `P0-GATE-003` | P0 | Lead / Integrator | — | `dev` (root) | `tools/covercheck/*`, `Makefile`, `.github/workflows/ci.yml` | `P0-BOOT-002` | `READY` | — |
| `P0-MOD-004` | P0 | Lead / Integrator | — | `dev` (root) | `model/*`, `examples/modelcheck/*` | `P0-GATE-003` | `READY` | — |
| `P1-DISC-001` | P1 | Unassigned | — | worktree TBD | `discovery/*`, `internal/clock/*` | `P0-MOD-004` | `READY` | — |
| `P1-REST-001` | P1 | Unassigned | — | worktree TBD | `rest/*`, `internal/ratelimit/*`, `internal/retry/*` | `P1-DISC-001` | `READY` | — |
| `P2-GW-001` | P2 | Unassigned | — | worktree TBD | `gateway/*`, `events/*`, root facade | `P1-REST-001` | `READY` | — |

## Open Blockers & Owner Decisions Needed

1. **Canonical Go module path:** Currently using temporary `example.com/goflux` in `go.mod` because no remote repository or GitHub owner is configured. Must be replaced consistently before any remote push or publication.
2. **License confirmation:** `LICENSE` is proposed as `Apache-2.0` per `GOAL.md`; confirm with owner Briar before publication.
3. **Empty `PROMPT.md`:** A 0-byte `PROMPT.md` existed in the working directory at preflight and has been left untracked/untouched to preserve user files.
4. **Independent review:** Phase 0 bootstrap commits were authored by a single coordinator session; independent second-agent review of `tools/covercheck/` and `model/` is recommended before Phase 1 integration.
