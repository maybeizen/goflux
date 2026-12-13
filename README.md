# GoFlux

Go(Lang) SDK for building [Fluxer](https://fluxer.app/) bots on the hosted Fluxer service (`https://fluxer.com`) or self-hosted Fluxer instances.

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
