// Command role-management demonstrates creating a role and assigning it to a
// member in an explicitly configured test guild with an audit log reason.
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
	userIDRaw := os.Getenv("FLUXER_USER_ID")
	if token == "" || guildIDRaw == "" || userIDRaw == "" {
		log.Fatal("FLUXER_BOT_TOKEN, FLUXER_GUILD_ID, and FLUXER_USER_ID are required")
	}
	if os.Getenv("FLUXER_CONFIRM_ROLE_EDIT") != "1" {
		log.Fatal("set FLUXER_CONFIRM_ROLE_EDIT=1 to explicitly authorize role creation in your test guild")
	}

	guildID, err := model.ParseSnowflake(guildIDRaw)
	if err != nil {
		log.Fatalf("invalid FLUXER_GUILD_ID: %v", err)
	}
	userID, err := model.ParseSnowflake(userIDRaw)
	if err != nil {
		log.Fatalf("invalid FLUXER_USER_ID: %v", err)
	}

	client, err := goflux.New(token)
	if err != nil {
		log.Fatalf("create client: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	ctx = rest.WithAuditLogReason(ctx, "GoFlux role-management example")

	role, err := client.GuildRoleCreate(ctx, guildID, model.CreateRoleParams{
		Name:        "GoFlux Helper",
		Permissions: model.Some(model.PermissionViewChannel.Add(model.PermissionSendMessages)),
	})
	if err != nil {
		log.Fatalf("create role: %v", err)
	}
	fmt.Printf("Created role %s (%s)\n", role.Name, role.ID)

	if err := client.GuildMemberRoleAdd(ctx, guildID, userID, role.ID); err != nil {
		log.Fatalf("assign role: %v", err)
	}
	fmt.Printf("Assigned role %s to user %s\n", role.ID, userID)
}
