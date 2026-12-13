// Command webhook-send executes a Fluxer webhook using a parsed webhook URL
// without requiring a bot token or Gateway connection.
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

	allowInsecure := os.Getenv("FLUXER_ALLOW_INSECURE") == "1"
	parsed, err := rest.ParseWebhookURL(rawURL, allowInsecure)
	if err != nil {
		log.Fatalf("parse webhook URL: %v", err)
	}

	client, err := rest.NewWebhookClient(rest.WebhookClientConfig{
		APIBaseURL:        parsed.APIBaseURL,
		AllowInsecureHTTP: allowInsecure,
	})
	if err != nil {
		log.Fatalf("create webhook client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	msg, err := client.WebhookExecute(ctx, parsed.WebhookID, parsed.Token, model.ExecuteWebhookParams{
		Wait:     true,
		Content:  "Deployment completed successfully.",
		Username: model.NullableValue("GoFlux Deployer"),
	})
	if err != nil {
		log.Fatalf("execute webhook: %v", err)
	}
	fmt.Printf("Sent webhook message %s via %s\n", msg.ID, parsed)
}
