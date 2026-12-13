// Command bot-metadata retrieves the authenticated bot's user object,
// application metadata, and Gateway bot connection recommendation.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/maybeizen/goflux"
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

	user, err := client.CurrentUser(ctx)
	if err != nil {
		log.Fatalf("CurrentUser: %v", err)
	}
	app, err := client.REST().CurrentApplication(ctx)
	if err != nil {
		log.Fatalf("CurrentApplication: %v", err)
	}
	gw, err := client.REST().GatewayBot(ctx)
	if err != nil {
		log.Fatalf("GatewayBot: %v", err)
	}

	fmt.Printf("Bot: %s (%s)\n", user.Username, user.ID)
	fmt.Printf("App: %s (%s) public=%v\n", app.Name, app.ID, app.BotPublic)
	fmt.Printf("Gateway: %s recommended_shards=%d\n", gw.URL, gw.Shards)
}
