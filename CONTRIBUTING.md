# Contributing to GoFlux

Thank you for your interest in contributing to GoFlux.

## Core Principles

1. **Fluxer-native contracts:** Official Fluxer documentation (`https://docs.fluxer.com/`) and versioned instance behavior govern all wire contracts. Do not invent unsupported Discord endpoints, intents, or interaction APIs.
2. **Branching model:**
   - `main` is release-only.
   - `dev` is the shared integration branch. All completed changes reach `dev` as focused Conventional Commits after passing all quality gates.
   - Use isolated branches/worktrees for concurrent work; never commit directly to `main`.
3. **100% unit statement coverage (fail closed):**
   - Every shipped production SDK package and the aggregate total must maintain exact 100% statement coverage (`covered == total` integer counters via `tools/covercheck`), with meaningful assertions and error-path tests.
   - Offline deterministic tests only in the default unit suite (fake clocks, loopback `httptest`/WebSocket fixtures, zero live tokens or `time.Sleep` synchronization).
4. **License & provenance hygiene:**
   - GoFlux is permissively licensed (proposed `Apache-2.0`).
   - **Never copy AGPL-3.0 code** from `fluxerapp/fluxer` or commit Fluxer's AGPL `openapi.json` into this repository.
   - Preserve upstream licenses and attribution in `licenses/` and `THIRD_PARTY_NOTICES.md` for any permissively licensed adapted code.

## Local Checks

Run the full quality gate before committing:

```sh
make check
```

Additional pinned static/security checks (when network/tool cache is available):

```sh
make lint
make vuln
```
