// Command member-pagination streams guild members page-by-page using
// GuildMembersAll without buffering the entire guild in memory.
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

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var total int
	err = client.GuildMembersAll(ctx, guildID, 100, func(m model.Member) error {
		total++
		if m.User != nil {
			fmt.Printf("%d. %s (%s) roles=%d\n", total, m.User.Username, m.User.ID, len(m.Roles))
		}
		return nil
	})
	if err != nil {
		log.Fatalf("paginate members: %v", err)
	}
	fmt.Printf("Total members streamed: %d\n", total)
}
