// Command raw-events demonstrates inspecting raw and unknown Fluxer Gateway
// dispatch payloads without losing forward compatibility.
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

	goflux.AddHandler(client, func(_ *goflux.Client, e *events.RawEvent) {
		if e.Unknown {
			fmt.Printf("[UNKNOWN EVENT] t=%s bytes=%d\n", e.Type, len(e.Data))
			return
		}
		fmt.Printf("[RAW EVENT] t=%s bytes=%d\n", e.Type, len(e.Data))
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := client.Open(ctx); err != nil {
		log.Fatalf("open client: %v", err)
	}
	defer func() { _ = client.Close() }()

	<-ctx.Done()
}
