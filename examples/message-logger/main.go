// Command message-logger logs Fluxer message creation, partial updates, and
// deletions using strongly typed event models.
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
	token := os.Getenv("FLUXER_BOT_TOKEN")
	if token == "" {
		log.Fatal("FLUXER_BOT_TOKEN environment variable is required")
	}

	client, err := goflux.New(token)
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	goflux.AddHandler(client, func(_ *goflux.Client, e *events.MessageCreate) {
		fmt.Printf("[CREATE] ch=%s id=%s content=%q\n", e.ChannelID, e.ID, e.Content)
	})
	goflux.AddHandler(client, func(_ *goflux.Client, e *events.MessageUpdate) {
		if content, ok := e.Content.Value(); ok {
			fmt.Printf("[UPDATE] ch=%s id=%s content=%q\n", e.ChannelID, e.ID, content)
		} else {
			fmt.Printf("[UPDATE] ch=%s id=%s (content unchanged)\n", e.ChannelID, e.ID)
		}
	})
	goflux.AddHandler(client, func(_ *goflux.Client, e *events.MessageDelete) {
		fmt.Printf("[DELETE] ch=%s id=%s\n", e.ChannelID, e.ID)
	})
	goflux.AddHandler(client, func(_ *goflux.Client, e *events.MessageDeleteBulk) {
		fmt.Printf("[BULK DELETE] ch=%s count=%d\n", e.ChannelID, len(e.IDs))
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := client.Open(ctx); err != nil {
		log.Fatalf("open client: %v", err)
	}
	defer func() { _ = client.Close() }()

	<-ctx.Done()
}
