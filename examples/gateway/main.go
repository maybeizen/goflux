// Command gateway demonstrates connecting a standalone Fluxer Gateway v1
// client using REST discovery (GET /v1/gateway/bot), receiving raw dispatch
// payloads, inspecting heartbeat/session snapshots, and shutting down cleanly
// on OS interrupt.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/maybeizen/goflux/discovery"
	"github.com/maybeizen/goflux/gateway"
	"github.com/maybeizen/goflux/rest"
)

func main() {
	compress := flag.Bool("compress", false, "enable Fluxer zstd-stream Gateway compression")
	allowInsecure := flag.Bool("allow-insecure", false, "allow plaintext http:// and ws:// for local development only")
	flag.Parse()

	token := os.Getenv("FLUXER_BOT_TOKEN")
	if token == "" {
		log.Fatal("FLUXER_BOT_TOKEN must be set")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	gwURL := os.Getenv("FLUXER_GATEWAY_URL")
	if gwURL == "" {
		discCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		restClient, _, err := rest.Discover(discCtx, discovery.Config{
			InstanceURL:        os.Getenv("FLUXER_INSTANCE_URL"),
			APIBaseURLOverride: os.Getenv("FLUXER_API_BASE_URL"),
			AllowInsecureHTTP:  *allowInsecure,
		}, rest.Config{Token: token})
		if err != nil {
			cancel()
			log.Fatalf("discover REST API: %v", err)
		}
		gwInfo, err := restClient.GatewayBot(discCtx)
		cancel()
		if err != nil {
			log.Fatalf("GET /v1/gateway/bot: %v", err)
		}
		gwURL = gwInfo.URL
		fmt.Printf("Discovered Gateway URL: %s (recommended shards=%d)\n", gwURL, gwInfo.Shards)
	}

	client, err := gateway.New(
		gateway.WithToken(token),
		gateway.WithGatewayURL(gwURL),
		gateway.WithCompression(*compress),
		gateway.WithAllowInsecureWS(*allowInsecure),
		gateway.WithIgnoredEvents([]string{"TYPING_START"}),
		gateway.WithDispatchHandler(func(_ context.Context, ev gateway.DispatchEvent) {
			var seq int64
			if ev.Seq != nil {
				seq = *ev.Seq
			}
			fmt.Printf("dispatch t=%s seq=%d bytes=%d\n", ev.Type, seq, len(ev.Data))
		}),
		gateway.WithErrorHandler(func(err error) {
			log.Printf("gateway async error: %v", err)
		}),
	)
	if err != nil {
		log.Fatalf("gateway.New: %v", err)
	}
	defer func() { _ = client.Close() }()

	openCtx, cancelOpen := context.WithTimeout(ctx, 30*time.Second)
	if err := client.Open(openCtx); err != nil {
		cancelOpen()
		log.Fatalf("gateway.Open: %v", err)
	}
	cancelOpen()

	snap := client.Snapshot()
	fmt.Printf("Gateway READY: session=%s state=%s latency=%s\n", snap.SessionID, snap.State, snap.HeartbeatLatency)

	<-ctx.Done()
	fmt.Println("Interrupt received, shutting down Gateway cleanly...")
}
