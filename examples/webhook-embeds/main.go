// Command webhook-embeds sends a structured embed notification through a Fluxer
// webhook without requiring a bot token.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func main() {
	rawURL := os.Getenv("FLUXER_WEBHOOK_URL")
	if rawURL == "" {
		log.Fatal("FLUXER_WEBHOOK_URL environment variable is required")
	}
	parsed, err := rest.ParseWebhookURL(rawURL, os.Getenv("FLUXER_ALLOW_INSECURE") == "1")
	if err != nil {
		log.Fatalf("parse webhook URL: %v", err)
	}

	client, err := rest.NewWebhookClient(rest.WebhookClientConfig{
		APIBaseURL:        parsed.APIBaseURL,
		AllowInsecureHTTP: os.Getenv("FLUXER_ALLOW_INSECURE") == "1",
	})
	if err != nil {
		log.Fatalf("create webhook client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	title := "Build Passed"
	desc := "All quality gates and 100% statement coverage checks succeeded."
	color := int32(0x2ecc71)
	msg, err := client.WebhookExecute(ctx, parsed.WebhookID, parsed.Token, model.ExecuteWebhookParams{
		Wait: true,
		Embeds: []model.Embed{
			{
				Title:       &title,
				Description: &desc,
				Color:       &color,
			},
		},
	})
	if err != nil {
		log.Fatalf("execute webhook: %v", err)
	}
	fmt.Printf("Sent embed message %s\n", msg.ID)
}
