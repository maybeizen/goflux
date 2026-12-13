// Command webhook-management demonstrates listing and optionally creating
// webhooks in an explicitly configured test channel using bot authentication.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/maybeizen/goflux"
	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func main() {
	token := os.Getenv("FLUXER_BOT_TOKEN")
	channelIDRaw := os.Getenv("FLUXER_CHANNEL_ID")
	if token == "" || channelIDRaw == "" {
		log.Fatal("FLUXER_BOT_TOKEN and FLUXER_CHANNEL_ID are required")
	}
	channelID, err := model.ParseSnowflake(channelIDRaw)
	if err != nil {
		log.Fatalf("invalid FLUXER_CHANNEL_ID: %v", err)
	}

	client, err := goflux.New(token)
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	hooks, err := client.ChannelWebhooks(ctx, channelID)
	if err != nil {
		log.Fatalf("list webhooks: %v", err)
	}
	for _, h := range hooks {
		fmt.Println(h) // Webhook.String() automatically redacts Token.
	}

	if os.Getenv("FLUXER_CONFIRM_WEBHOOK_CREATE") == "1" {
		ctx = rest.WithAuditLogReason(ctx, "GoFlux webhook-management example")
		created, err := client.WebhookCreate(ctx, channelID, model.CreateWebhookParams{Name: "GoFlux Hook"})
		if err != nil {
			log.Fatalf("create webhook: %v", err)
		}
		fmt.Printf("Created %s\n", created)
	}
}
