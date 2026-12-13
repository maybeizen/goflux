// Command webhook-attachments uploads an explicitly configured local file
// through a Fluxer webhook using GoFlux's shared streaming multipart pipeline.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func main() {
	rawURL := os.Getenv("FLUXER_WEBHOOK_URL")
	filePath := os.Getenv("FLUXER_FILE_PATH")
	if rawURL == "" || filePath == "" {
		log.Fatal("FLUXER_WEBHOOK_URL and FLUXER_FILE_PATH are required")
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

	f, err := os.Open(filePath)
	if err != nil {
		log.Fatalf("open file: %v", err)
	}
	defer func() { _ = f.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	msg, err := client.WebhookExecuteWithFiles(ctx, parsed.WebhookID, parsed.Token, model.ExecuteWebhookParams{
		Wait:    true,
		Content: "Attached build artifact:",
	}, []rest.File{
		{Name: filepath.Base(filePath), Reader: f},
	})
	if err != nil {
		log.Fatalf("execute webhook with file: %v", err)
	}
	fmt.Printf("Uploaded attachment in message %s\n", msg.ID)
}
