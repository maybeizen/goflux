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
| `P3B-MODELS` | P3 | Lead / Integrator | `3f36946` | `dev` (root) | `model/{webhook,sticker,emoji,invite,community_test}.go` | `P3A-ADMIN` | `INTEGRATED` | `63952e3` |
| `P3B-WEBHOOKS` | P3 | Lead / Integrator | `63952e3` | `dev` (root) | `rest/{client,multipart,webhooks,webhooks_test}.go` | `P3B-MODELS` | `INTEGRATED` | `7075ae6`, `dd4a967` |
| `P3B-COMMUNITY` | P3 | Lead / Integrator | `7075ae6` | `dev` (root) | `rest/{invites,emojis,stickers,community_test}.go`, `assets/{urls,image,assets_test}.go` | `P3B-WEBHOOKS` | `INTEGRATED` | `7e72069`, `a48afd6`, `dd4a967` |
| `P3B-CLIENT-DOCS` | P3 | Lead / Integrator | `a48afd6` | `dev` (root) | `community.go`, `community_test.go`, `events/{community,registry,models_registry_test}.go`, `examples/{webhook-send,webhook-embeds,webhook-attachments,webhook-management,invites,emojis,stickers,assets}/main.go`, `docs/webhooks/overview.md`, `Makefile`, `docs/api/coverage.*` | `P3B-COMMUNITY` | `INTEGRATED` | `f030882`, `5d1a230`, `dd4a967` |
| `P3C-CONSOLIDATE` | P3 | Unassigned | — | worktree TBD | Remaining verified bot-accessible REST endpoints (threads, polls, pins/ack, discovery, etc.) and full REST API consolidation | `P3B-CLIENT-DOCS` | `READY` | — |

## Phase 3B Verification Evidence (`2026-12-13`)

- **Go toolchain:** `go version go1.27.5 linux/amd64`
- **Dependencies:** No new external dependencies added in Phase 3B (stdlib only; `github.com/coder/websocket@v1.8.16` and `github.com/klauspost/compress@v1.20.5` unchanged).
- **Independent second-agent review:** Completed (`research` subagent `43c94307`) on `model/`, `rest/`, `assets/`, `community.go`, and `events/`. Identified 1 HIGH (unredacted webhook token in `*url.Error` on cancellation/timeout/insecure-redirect), 1 MEDIUM (`ParseWebhookURL` prefix path traversal and percent-encoded `?`/`#`), 3 LOW (`ParsedWebhookURL.GoString()`, percent-encoded token redaction in `redactWith`, `ForceQuery` clearing in `assets.NewBuilder`), and 1 NOTE (`get_invite` status in coverage matrix) — all fixed and regression-tested in `dd4a967`.
- **`make check` + `make lint` + `make vuln`:** exit `0`
  - `gofmt -l`, `go mod verify`, `go build ./...`, `go vet ./...`: clean (all 27 examples compile)
  - `tools/covercheck` (exact integer counters):
    - `github.com/maybeizen/goflux`: `554/554` statements `[PASS]`
    - `github.com/maybeizen/goflux/assets`: `65/65` statements `[PASS]`
    - `github.com/maybeizen/goflux/discovery`: `127/127` statements `[PASS]`
    - `github.com/maybeizen/goflux/events`: `303/303` statements `[PASS]`
    - `github.com/maybeizen/goflux/gateway`: `547/547` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/clock`: `10/10` statements `[PASS]`
    - `github.com/maybeizen/goflux/internal/ratelimit`: `123/123` statements `[PASS]`
    - `github.com/maybeizen/goflux/model`: `161/161` statements `[PASS]`
    - `github.com/maybeizen/goflux/permissions`: `93/93` statements `[PASS]`
    - `github.com/maybeizen/goflux/rest`: `1026/1026` statements `[PASS]`
    - **`TOTAL PRODUCTION: 3009/3009 statements`**
  - `go test -race -count=1 ./...`: `PASS` across all 11 test packages
  - Fuzz smoke targets: all 10 fuzzers including `FuzzParseWebhookURL` (`102,427` execs) — `PASS`
  - `staticcheck@v0.8.2`: `0 issues`; `golangci-lint@v2.16.0`: `0 issues.`; `govulncheck@v1.11.0`: `No vulnerabilities found.`
- **API & Event Coverage:**
  - Bot-accessible REST inventory: `76 / 153` operations implemented and tested offline (`docs/api/coverage.md`, `docs/api/coverage.json`).
  - Webhook-token-authenticated REST operations (tracked separately): `7` operations (`get/update/delete_webhook_with_token`, `execute_webhook`, `get/edit/delete_webhook_message`) implemented and tested offline.
  - Gateway: `10 / 18` opcodes and `33 / 68` dispatch events implemented and tested offline.

## Recommended Next Milestone (Phase 3C)

- **`P3C-CONSOLIDATE`:** Audit remaining verified bot-accessible REST endpoints (threads, polls, guild discovery/categories, remaining user/channel helpers), reconcile models against OpenAPI schemas, and consolidate REST API coverage before Phase 4 (caching/sharding).
