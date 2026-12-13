# GoFlux

> **Unofficial** Go SDK for building [Fluxer](https://fluxer.app/) bots on the hosted Fluxer service (`https://fluxer.com`) or self-hosted Fluxer instances.

GoFlux is an independent, open-source project and is **not** affiliated with, endorsed by, or officially supported by Fluxer. Other Go libraries for Fluxer exist (such as `fluxer-go`, `Gofluxer`, `Flo`, and `FluxerGo`); GoFlux aims to provide DiscordGo-inspired developer ergonomics with modular, dependency-injected Go packages and strict Fluxer wire compliance.

## Current Status

**Phase 0 — Foundation (Pre-Alpha / Bootstrap)**

- **Module path:** `example.com/goflux` (temporary local bootstrap path; canonical remote module path pending owner confirmation before any publication).
- **Go toolchain:** `go 1.27.5` (`toolchain go1.27.5`).
- **Implemented production packages:**
  - `model/` — exact 64-bit decimal-string `Snowflake`, tri-state `Optional[T]` / `Nullable[T]` patch semantics, Fluxer string-code `APIError` / `FieldError`.
- **API Coverage:** 0 / 153 bot-applicable REST operations and 0 / 65 bot-relevant Gateway dispatch events implemented yet (Phase 1 REST core and Phase 2 Gateway are next). See [`docs/api/coverage.md`](docs/api/coverage.md) and [`docs/api/coverage.json`](docs/api/coverage.json) for the authoritative matrix.
- **Not supported on Fluxer:** Discord slash commands / interactions / message components, Discord Gateway intents bitmasks, and Discord UDP voice.

## Development & Quality Gate

```sh
make check
```

`make check` runs `gofmt` verification, `go mod verify`, `go build ./...`, `go vet ./...`, unit tests with exact 100% statement coverage verification (`tools/covercheck`), `go test -race -count=1 ./...`, and fuzz smoke tests.

## Documentation

- [`GOAL.md`](GOAL.md) — Mission, priorities, package layout, and roadmap
- [`docs/adr/`](docs/adr/) — Architecture Decision Records (ADRs 0001–0006)
- [`docs/api/coverage.md`](docs/api/coverage.md) — Authoritative Fluxer API & Gateway coverage matrix
- [`docs/research/`](docs/research/) — Upstream audits and [`provenance.md`](docs/research/provenance.md)
- [`docs/development/tasks.md`](docs/development/tasks.md) — Canonical task ledger
- [`CONTRIBUTING.md`](CONTRIBUTING.md) & [`SECURITY.md`](SECURITY.md)

## License

Proposed license: [Apache-2.0](LICENSE) (subject to project owner approval before publication). See [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) for upstream provenance and license boundaries.
