// Command reactions demonstrates listening to Fluxer reaction events and adding
// reactions via goflux.Client.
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
	"github.com/maybeizen/goflux/model"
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

	if _, err := client.AddHandler(func(ctx context.Context, c *goflux.Client, e *events.MessageCreate) {
		if e.Content == "!wave" {
			if err := c.MessageReactionAdd(ctx, e.ChannelID, e.ID, model.ReactionEmoji{Name: "👋"}); err != nil {
				log.Printf("add reaction: %v", err)
			}
		}
	}); err != nil {
		log.Fatalf("register message handler: %v", err)
	}

	goflux.AddHandler(client, func(_ *goflux.Client, e *events.MessageReactionAdd) {
		fmt.Printf("User %s reacted %s on message %s\n", e.UserID, e.Emoji.Name, e.MessageID)
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := client.Open(ctx); err != nil {
		log.Fatalf("open client: %v", err)
	}
	defer func() { _ = client.Close() }()

	<-ctx.Done()
}
