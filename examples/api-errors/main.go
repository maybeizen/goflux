// Command api-errors demonstrates inspecting typed Fluxer REST API errors
// using errors.As and model.APIError.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/maybeizen/goflux"
	"github.com/maybeizen/goflux/model"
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

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_, err = client.Guild(ctx, model.Snowflake(1))
	if err == nil {
		fmt.Println("Guild 1 was accessible")
		return
	}

	var apiErr *model.APIError
	if errors.As(err, &apiErr) {
		fmt.Printf("Fluxer API error: HTTP %d code=%s message=%q\n", apiErr.StatusCode, apiErr.Code, apiErr.Message)
		return
	}
	log.Fatalf("non-API error: %v", err)
}
