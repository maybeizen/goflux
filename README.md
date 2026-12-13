# GoFlux

Go(Lang) SDK for building [Fluxer](https://fluxer.app/) bots on the hosted Fluxer service (`https://fluxer.com`) or self-hosted Fluxer instances.

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/maybeizen/goflux"
	"github.com/maybeizen/goflux/events"
)

func main() {
	client, err := goflux.New(os.Getenv("FLUXER_BOT_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}

	_, _ = client.AddHandler(func(_ *goflux.Client, e *events.Ready) {
		fmt.Printf("Connected as %s (%s)\n", e.User.Username, e.User.ID)
	})

	_, _ = client.AddHandler(func(ctx context.Context, c *goflux.Client, e *events.MessageCreate) {
		if e.Author.Bot {
			return
		}
		if e.Content == "!ping" {
			_, _ = c.ChannelMessageSend(ctx, e.ChannelID, "Pong!")
		}
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := client.Open(ctx); err != nil {
		log.Fatal(err)
	}
	defer func() { _ = client.Close() }()

	<-ctx.Done()
}
```

See [`examples/`](examples/) for complete runnable examples covering ping-pong bots, one-time/removable handlers, message logging, reactions, self-hosted instances, raw/unknown events, graceful shutdown, standalone REST, and standalone Gateway usage.

## Development & Quality Gate

```sh
make check
make lint
make vuln
```

`make check` runs `gofmt` verification, `go mod verify`, `go build ./...`, `go vet ./...`, unit tests with exact 100% statement coverage verification (`tools/covercheck`), `go test -race -count=1 ./...`, and fuzz smoke tests.

## Documentation

- [`GOAL.md`](GOAL.md) — Mission, priorities, package layout, and roadmap
- [`docs/adr/`](docs/adr/) — Architecture Decision Records (ADRs 0001–0007)
- [`docs/events/overview.md`](docs/events/overview.md) — High-level `goflux.Client` and typed event system guide
- [`docs/gateway/overview.md`](docs/gateway/overview.md) — Fluxer Gateway v1 protocol & architecture guide
- [`docs/api/coverage.md`](docs/api/coverage.md) — Authoritative Fluxer API & Gateway coverage matrix
- [`docs/research/`](docs/research/) — Upstream audits and [`provenance.md`](docs/research/provenance.md)
- [`docs/development/tasks.md`](docs/development/tasks.md) — Canonical task ledger
- [`CONTRIBUTING.md`](CONTRIBUTING.md) & [`SECURITY.md`](SECURITY.md)

## License

Proposed license: [Apache-2.0](LICENSE) (subject to project owner approval before publication). See [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md) for upstream provenance and license boundaries.
