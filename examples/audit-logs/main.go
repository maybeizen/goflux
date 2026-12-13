// Command audit-logs retrieves recent guild audit log entries filtered by
// action type.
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

	auditLog, err := client.GuildAuditLogs(ctx, guildID, model.ListAuditLogsParams{
		Limit:      25,
		ActionType: model.Some(model.AuditLogActionMemberBanAdd),
	})
	if err != nil {
		log.Fatalf("fetch audit logs: %v", err)
	}

	for _, entry := range auditLog.Entries {
		fmt.Printf("Entry %s: action=%d reason=%q changes=%d\n", entry.ID, entry.ActionType, entry.Reason, len(entry.Changes))
	}
}
