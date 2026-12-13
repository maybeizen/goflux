# Third-Party Notices

GoFlux is an independent, original Go implementation of the Fluxer bot protocol.

## Direct Runtime Dependencies

- `github.com/coder/websocket` (`v1.8.16`, `ISC` license) — WebSocket transport behind `gateway.Dialer` / `gateway.Conn`
- `github.com/klauspost/compress` (`v1.20.5`, `BSD-3-Clause` license) — continuous `zstd-stream` Gateway compression codec

## Currently Bundled / Adapted Third-Party Source Code

None. All production Go packages are original GoFlux implementations.

## Upstream References (Consulted for Design / Protocol Research Only)

See [`docs/research/provenance.md`](docs/research/provenance.md) for pinned commit SHAs, URLs, licenses, and reuse boundaries for:
- DiscordGo (`BSD-3-Clause`) — primary ergonomic port reference
- DisGo (`Apache-2.0`) — architectural inspiration
- FluxerGo (`Apache-2.0`), Fluxer.js (`Apache-2.0`), Fluxer.py (`MIT`), Gofluxer (`Apache-2.0`), Flo (`MIT`), fluxer-go (`MIT`) — ecosystem comparison references
- Fluxer server & OpenAPI 3.1.0 (`AGPL-3.0-or-later`) — protocol reference only; no server or OpenAPI code is copied into this repository

Whenever permissively licensed code is adapted in future phases, its full license text will be placed in `licenses/` and its attribution recorded in this file.
