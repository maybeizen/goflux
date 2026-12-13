// Command event-handlers demonstrates persistent, one-time, compile-time
// generic, and removable event handlers on goflux.Client.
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

	// One-time DiscordGo-style handler.
	if _, err := client.AddHandlerOnce(func(_ *goflux.Client, e *events.Ready) {
		fmt.Printf("Initial READY received for session %s\n", e.SessionID)
	}); err != nil {
		log.Fatalf("add ready once handler: %v", err)
	}

	// Compile-time generic handler with self-removal.
	var remove func()
	remove = goflux.AddHandler(client, func(_ *goflux.Client, e *events.MessageCreate) {
		fmt.Printf("Received message: %s\n", e.Content)
		if e.Content == "!unsubscribe" {
			remove()
			fmt.Println("Handler unsubscribed")
		}
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := client.Open(ctx); err != nil {
		log.Fatalf("open client: %v", err)
	}
	defer func() { _ = client.Close() }()

	<-ctx.Done()
}
