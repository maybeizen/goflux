# GoFlux

Unofficial, modular Go SDK for building [Fluxer](https://fluxer.app/) bots on the hosted Fluxer service (`https://fluxer.com`) or self-hosted Fluxer instances.

**Status:** Pre-alpha (Phases 0–3C complete on `dev`). Requires **Go 1.27.5+**.

## Features Available Today

- **High-level `goflux.Client`** (`goflux.New(token, opts...)`) composing instance discovery, REST, Gateway, typed events, and bounded event dispatching with zero global mutable state.
- **Standalone REST API (`rest`)**: **111 / 153** verified bot-accessible Fluxer REST endpoints + **7** webhook-token-authenticated endpoints (messages, channels, reactions, streaming multipart attachments, guilds, members & streaming pagination, roles, bans, timeouts, audit logs & `X-Audit-Log-Reason`, webhooks, invites, vanity URLs, emojis, stickers, threads, forum tags, polls, stage instances, discovery, users, and application metadata).
- **Standalone Webhooks (`rest.NewWebhookClient`, `rest.ParseWebhookURL`)**: Execute webhooks (JSON + streaming attachments) without a bot token or Gateway, with strict credential isolation and redaction.
- **Fluxer Gateway v1 (`gateway`)**: Handshake, identification, heartbeats, sequence tracking, automatic reconnect/resume, and continuous `zstd-stream` compression.
- **Typed Events & Bounded Dispatcher (`events`)**: 39 strongly typed Fluxer Gateway dispatch events + 6 local lifecycle notifications + forward-compatible `*events.RawEvent`, panic recovery, backpressure, and concurrent/one-time handlers.
- **Permissions & Assets (`permissions`, `assets`)**: All 41 verified 64-bit Fluxer permission flags, offline effective permission & role hierarchy calculations, instance-aware CDN asset URL builders, and bounded base64 data URI image encoding.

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

See [`examples/`](examples/) for 30 runnable examples covering bots, standalone REST, standalone webhooks, threads, permissions, moderation, assets, and self-hosted instances.

## Development & Quality Gate

```sh
make check
make lint
make vuln
```

`make check` enforces `gofmt`, `go mod verify`, `go build ./...`, `go vet ./...`, exact **100% unit statement coverage** across every production package (`tools/covercheck`), `go test -race -count=1 ./...`, and 10 fuzz targets.

## Documentation

- [`GOAL.md`](GOAL.md) — Mission, package layout, and roadmap
- [`docs/adr/`](docs/adr/) — Architecture Decision Records (ADRs 0001–0007)
- [`docs/api/coverage.md`](docs/api/coverage.md) — Authoritative Fluxer REST & Gateway coverage report
- [`docs/events/overview.md`](docs/events/overview.md) — `goflux.Client` and typed event system guide
- [`docs/gateway/overview.md`](docs/gateway/overview.md) — Fluxer Gateway v1 protocol guide
- [`docs/permissions/overview.md`](docs/permissions/overview.md) — Permissions and role hierarchy guide
- [`docs/webhooks/overview.md`](docs/webhooks/overview.md) — Webhooks and credential isolation guide
- [`docs/development/tasks.md`](docs/development/tasks.md) — Canonical task ledger
- [`CONTRIBUTING.md`](CONTRIBUTING.md) & [`SECURITY.md`](SECURITY.md)

## Known Limitations

- State caching, multi-shard orchestration, voice/LiveKit, and OAuth2 frameworks are planned for Phase 4+.
- All default tests run offline against deterministic local HTTP/WebSocket mocks; live-instance tests require owner authorization.

## License

Proposed license: [Apache-2.0](LICENSE) (subject to project owner approval before publication).
