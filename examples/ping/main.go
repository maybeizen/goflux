// Command ping demonstrates a minimal Fluxer bot built with goflux.Client
// that replies "Pong!" whenever a user sends "!ping".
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

	if _, err := client.AddHandler(func(_ *goflux.Client, e *events.Ready) {
		fmt.Printf("Connected as %s (%s)\n", e.User.Username, e.User.ID)
	}); err != nil {
		log.Fatalf("register ready handler: %v", err)
	}

	if _, err := client.AddHandler(func(ctx context.Context, c *goflux.Client, e *events.MessageCreate) {
		if e.Author.Bot {
			return
		}
		if e.Content == "!ping" {
			if _, err := c.ChannelMessageSend(ctx, e.ChannelID, "Pong!"); err != nil {
				log.Printf("send pong: %v", err)
			}
		}
	}); err != nil {
		log.Fatalf("register message handler: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := client.Open(ctx); err != nil {
		log.Fatalf("open client: %v", err)
	}
	defer func() { _ = client.Close() }()

	select {
	case <-ctx.Done():
	case <-client.Done():
		if err := client.TerminalErr(); err != nil {
			log.Printf("gateway terminated: %v", err)
		}
	}
}
