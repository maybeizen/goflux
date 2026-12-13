// Command guild-info retrieves and prints metadata for a Fluxer guild using
// goflux.Client without opening a Gateway connection.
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

	guild, err := client.Guild(ctx, guildID)
	if err != nil {
		log.Fatalf("fetch guild: %v", err)
	}

	fmt.Printf("Guild: %s (%s)\nOwner: %s\nFeatures: %v\n", guild.Name, guild.ID, guild.OwnerID, guild.Features)
}
