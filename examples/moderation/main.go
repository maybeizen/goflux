// Command moderation demonstrates applying a short communication restriction
// (timeout) in an explicitly authorized test guild with safety guards.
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
	guildIDRaw := os.Getenv("FLUXER_GUILD_ID")
	userIDRaw := os.Getenv("FLUXER_TARGET_USER_ID")
	if token == "" || guildIDRaw == "" || userIDRaw == "" {
		log.Fatal("FLUXER_BOT_TOKEN, FLUXER_GUILD_ID, and FLUXER_TARGET_USER_ID are required")
	}
	if os.Getenv("FLUXER_CONFIRM_MODERATION") != "1" {
		log.Fatal("set FLUXER_CONFIRM_MODERATION=1 to explicitly authorize moderation in your test guild")
	}

	guildID, err := model.ParseSnowflake(guildIDRaw)
	if err != nil {
		log.Fatalf("invalid FLUXER_GUILD_ID: %v", err)
	}
	userID, err := model.ParseSnowflake(userIDRaw)
	if err != nil {
		log.Fatalf("invalid FLUXER_TARGET_USER_ID: %v", err)
	}

	client, err := goflux.New(token)
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = rest.WithAuditLogReason(ctx, "GoFlux moderation example")

	until := time.Now().UTC().Add(5 * time.Minute)
	member, err := client.GuildMemberTimeout(ctx, guildID, userID, &until, "temporary cooldown")
	if err != nil {
		log.Fatalf("timeout member: %v", err)
	}
	fmt.Printf("Timed out user %s until %v\n", userID, member.CommunicationDisabledUntil)
}
