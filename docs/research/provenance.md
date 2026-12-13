# Upstream Source Provenance & License Audit

**Baseline / Retrieval Date:** `2026-12-12`
**Proposed GoFlux License:** `Apache-2.0` (subject to project owner approval before publication).

This document reconciles Research Packets R1–R5 and establishes the exact provenance, pinned revisions, licenses, and reuse boundaries for every external source consulted during GoFlux design and development.

## 1. Authoritative Fluxer Protocol Sources

| Source | URL | Pinned Revision / Version | License | Reuse Policy |
| --- | --- | --- | --- | --- |
| Fluxer Official Docs | `https://docs.fluxer.com/` | Retrieved `2026-12-12` | Docs / Proprietary reference | Authoritative wire contract reference. Do not copy prose wholesale. |
| Fluxer Discovery (`/.well-known/fluxer`) | `https://fluxer.com/.well-known/fluxer` | `X-Fluxer-Version: 2026.1212.230836` | Server output | Runtime protocol contract. Original minimal synthetic fixtures only in repo. |
| Fluxer OpenAPI 3.1.0 | `https://fluxer.com/api/v1/openapi.json` | `X-Fluxer-Version: 2026.1212.230836`, SHA-256 `2b553951720ec30b23056e71f77a739e5ebfa82710321ecdd7d1d8e9e00dd8a6` | **AGPL-3.0** | **Do NOT commit or generate redistributed code from this file.** Reference for protocol inventory only; hand-author GoFlux types/routes independently. |
| Fluxer Server Source | `https://github.com/fluxerapp/fluxer` | `c486c52f73b3b124da8f0fb2225cfbbf8554ab2d` (`fluxer-gateway@2026.1213.3448`) | **AGPL-3.0-or-later** | **Never copy server code into GoFlux.** Protocol behavioral clarification only. |

## 2. Port & Architectural Reference SDKs

| Project | URL | Pinned Commit SHA | Tag / Date | License | Reuse Policy |
| --- | --- | --- | --- | --- | --- |
| DiscordGo (Primary port reference) | `https://github.com/bwmarrin/discordgo` | `f43dd94faaacd5b163e9e783f14b5bd8be639fc9` | `v0.29.0` (HEAD `2026-02-14`) | `BSD-3-Clause` | Primary ergonomic & design reference. Any adapted code must preserve BSD-3-Clause text in `licenses/` and attribution in `THIRD_PARTY_NOTICES.md`. No code copied in Phase 0. |
| DisGo (Architectural inspiration) | `https://github.com/disgoorg/disgo` | `84243699e5ef22c6a2018ecc8f4001eb8de9f377` | `v0.20.0` (HEAD `2026-12-10`) | `Apache-2.0` | Architectural inspiration only (acyclic packages, narrow interfaces, functional options). Not a runtime dependency. Preserve Apache-2.0 & modification notices if anything is adapted. |
| FluxerGo (Historical reference) | `https://github.com/fluxergo/fluxergo` | `9338f5000983a9934ed167ffda0aef3be6a39ae6` | No tags (`2026-03-16`) | `Apache-2.0` | Historical DisGo-port reference only; incomplete conversions noted in `disgo-fluxergo.md`. Not a correctness oracle. |

## 3. Fluxer SDK Ecosystem References (Comparison Only)

| Project | URL | Pinned Commit SHA | Tag / Date | License | Notes |
| --- | --- | --- | --- | --- | --- |
| Fluxer.js (`@fluxerjs/core`) | `https://github.com/fluxerjs/core` | `4401b835223f57c4c87232d059dba2d7927bb6d5` | `v3.5.0` (`2026-12-06`) | `Apache-2.0` | Most protocol-current SDK reference; cross-checked against official docs. |
| Fluxer.py | `https://github.com/Fluxer-py/fluxer.py` | `300d48e45deb88cbc1130b8749a5ad31cbc45d8b` | `0.4.2` (`2026-03-30`) | `MIT` | Comparison reference; older protocol assumptions (`intents`). |
| Fluxer.ts | `https://github.com/zeroxs/fluxer.ts` | `368fb99c5e66374c9d841331142524ea3c47115a` | `0.4.0` (`2026-08-17`) | `MIT` (`package.json`, no root `LICENSE`) | Do not copy code (missing root LICENSE file; older `intents` assumptions). |
| Gofluxer | `https://github.com/go-fluxer/gofluxer` | `15bc74538714a2161fd5fcf18c343f7a5f973664` | `v0.6.2` (`2026-11-20`) | `Apache-2.0` | Go ecosystem comparison only. |
| Flo | `https://github.com/fluxer-flo/flo` | `02f4cb6bee78ea06c47d3d601719dea9cb31ea58` | `2026-11-20` | `MIT` | Go ecosystem comparison only. |
| fluxer-go | `https://github.com/invaliduser231/fluxer-go` | `952c6f5e19728230b23056e71f77a739e5ebfa82` *(HEAD `952c6f5e19728230b23056e71f77a739e5ebfa82` / `952c6f5e`)* | `v0.2.0` (`2026-10-25`) | `MIT` | Go ecosystem comparison only; confirms GoFlux is not the only Go SDK. |
| awesome-fluxer | `https://github.com/awesome-fluxer/awesome-fluxer` | `4c1d40da3ecdcf58dd1d40da3ecdcf58dd1d40da` *(see `ecosystem.md`)* | `2026-12-11` | `CC-BY-SA-3.0` | Community index reference only. |

## 4. Key Contradictions Reconciled (R4 vs R3)

1. **Intents vs `ignored_events`:** Resolved via official docs — Fluxer has **no Discord-style intents**. Identify ignores `intents` and supports `ignored_events` (max 256 names), `flags`, and `Lazy Request` (`op: 14`).
2. **Close codes `4013`/`4014`:** Official docs define `4000`–`4012` (no Discord intent close codes). `4013` observed in Fluxer.js as recoverable `AckBackpressure` is tracked as an implementation nuance; GoFlux will treat unknown 4xxx close codes carefully per ADR 0005.
3. **Discovery path & hosted default:** Canonical discovery is unversioned `GET /.well-known/fluxer` (NOT `/v1/.well-known/fluxer` and NOT `/v1/instance`, which returns 404). Hosted default is `https://fluxer.com` (`endpoints.api_public = https://fluxer.com/api`, REST base `https://fluxer.com/api/v1`, Gateway `wss://gateway.fluxer.com`).
4. **Slash commands / Interactions / Components:** Zero routes or events exist in Fluxer's OpenAPI or Gateway. GoFlux will **not** implement fake Discord interaction APIs.

## 5. Phase 0 Code Import Status

No third-party source code has been copied or imported into GoFlux in Phase 0. All Phase 0 Go code (`tools/covercheck/`, `model/`) is original GoFlux work using the Go standard library only.
