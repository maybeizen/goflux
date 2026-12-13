// Command custom-instance demonstrates connecting goflux.Client to a
// self-hosted Fluxer instance using automatic instance discovery.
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
	instanceURL := os.Getenv("FLUXER_INSTANCE_URL")
	if token == "" || instanceURL == "" {
		log.Fatal("FLUXER_BOT_TOKEN and FLUXER_INSTANCE_URL are required")
	}

	opts := []goflux.Option{
		goflux.WithInstanceURL(instanceURL),
		goflux.WithCompression(true),
	}
	if os.Getenv("FLUXER_ALLOW_INSECURE") == "1" {
		opts = append(opts, goflux.WithAllowInsecure(true))
	}

	client, err := goflux.New(token, opts...)
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	goflux.AddHandler(client, func(_ *goflux.Client, e *events.Connected) {
		fmt.Printf("Connected to %s (session=%s resumed=%v)\n", instanceURL, e.SessionID, e.Resumed)
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := client.Open(ctx); err != nil {
		log.Fatalf("open client: %v", err)
	}
	defer func() { _ = client.Close() }()

	<-ctx.Done()
}
