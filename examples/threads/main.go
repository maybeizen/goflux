// Command threads lists active threads in a guild and optionally joins a
// specified thread using rest.Client.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/maybeizen/goflux"
	"github.com/maybeizen/goflux/model"
)

func main() {
	token := os.Getenv("FLUXER_BOT_TOKEN")
	guildIDRaw := os.Getenv("FLUXER_GUILD_ID")
	if token == "" || guildIDRaw == "" {
		log.Fatal("FLUXER_BOT_TOKEN and FLUXER_GUILD_ID are required")
	}
	guildID, err := model.ParseSnowflake(guildIDRaw)
	if err != nil {
		log.Fatalf("invalid FLUXER_GUILD_ID: %v", err)
	}

	client, err := goflux.New(token)
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	active, err := client.REST().GuildThreadsActive(ctx, guildID)
	if err != nil {
		log.Fatalf("list active threads: %v", err)
	}
	fmt.Printf("Found %d active thread(s)\n", len(active.Threads))
	for _, th := range active.Threads {
		name := ""
		if th.Name != nil {
			name = *th.Name
		}
		fmt.Printf("- %s (%s)\n", name, th.ID)
	}
}
