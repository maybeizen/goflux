// Command graceful-shutdown demonstrates observing local lifecycle events and
// shutting down goflux.Client cleanly on OS signals or terminal errors.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/maybeizen/goflux"
	"github.com/maybeizen/goflux/events"
)

func main() {
	token := os.Getenv("FLUXER_BOT_TOKEN")
	if token == "" {
		log.Fatal("FLUXER_BOT_TOKEN environment variable is required")
	}

	client, err := goflux.New(token,
		goflux.WithShutdownTimeout(5*time.Second),
		goflux.WithErrorHandler(func(err error) {
			log.Printf("async client error: %v", err)
		}),
	)
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	goflux.AddHandler(client, func(_ *goflux.Client, e *events.Connected) {
		fmt.Printf("Lifecycle: connected (gen=%d resumed=%v)\n", e.Generation, e.Resumed)
	})
	goflux.AddHandler(client, func(_ *goflux.Client, e *events.Reconnecting) {
		fmt.Printf("Lifecycle: reconnecting (gen=%d err=%v)\n", e.Generation, e.Err)
	})
	goflux.AddHandler(client, func(_ *goflux.Client, e *events.TerminalError) {
		fmt.Printf("Lifecycle: terminal error: %v\n", e.Err)
	})
	goflux.AddHandler(client, func(_ *goflux.Client, _ *events.ClientClosed) {
		fmt.Println("Lifecycle: client closed cleanly")
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := client.Open(ctx); err != nil {
		log.Fatalf("open client: %v", err)
	}

	select {
	case <-ctx.Done():
		fmt.Println("Signal received, shutting down...")
	case <-client.Done():
		fmt.Println("Gateway stopped")
	}

	if err := client.Close(); err != nil {
		log.Printf("close error: %v", err)
	}
}
