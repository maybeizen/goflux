// Command invites demonstrates retrieving a public invite and listing guild
// invites via goflux.Client.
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

	invites, err := client.GuildInvites(ctx, guildID)
	if err != nil {
		log.Fatalf("list guild invites: %v", err)
	}
	fmt.Printf("Guild %s has %d active invite(s)\n", guildID, len(invites))

	if code := os.Getenv("FLUXER_INVITE_CODE"); code != "" {
		inv, err := client.Invite(ctx, code)
		if err != nil {
			log.Fatalf("fetch invite: %v", err)
		}
		fmt.Printf("Invite uses=%d max_uses=%d\n", inv.Uses, inv.MaxUses)
	}
}
