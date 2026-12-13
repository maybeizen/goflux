// Command messaging demonstrates Phase 1B REST operations using only public
// GoFlux packages: message history, sending embeds, replying, editing,
// reactions, channel modification, and message deletion.
//
// All mutating operations require explicit opt-in via -mutate.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/maybeizen/goflux/discovery"
	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func main() {
	mutate := flag.Bool("mutate", false, "opt in to sending, reacting, editing, and deleting test messages")
	renameTopic := flag.String("topic", "", "optional new channel topic to apply when -mutate is set")
	flag.Parse()

	token := os.Getenv("FLUXER_BOT_TOKEN")
	rawChannelID := os.Getenv("FLUXER_CHANNEL_ID")
	if token == "" || rawChannelID == "" {
		log.Fatal("FLUXER_BOT_TOKEN and FLUXER_CHANNEL_ID must be set")
	}
	channelID, err := model.ParseSnowflake(rawChannelID)
	if err != nil {
		log.Fatalf("parse FLUXER_CHANNEL_ID: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, _, err := rest.Discover(ctx, discovery.Config{
		InstanceURL:        os.Getenv("FLUXER_INSTANCE_URL"),
		APIBaseURLOverride: os.Getenv("FLUXER_API_BASE_URL"),
	}, rest.Config{Token: token})
	if err != nil {
		log.Fatalf("init REST client: %v", err)
	}

	ch, err := client.Channel(ctx, channelID)
	if err != nil {
		log.Fatalf("Channel: %v", err)
	}
	fmt.Printf("Channel %s (type=%d)\n", ch.ID, ch.Type)

	history, err := client.ChannelMessages(ctx, channelID, model.ListMessagesParams{Limit: 5})
	if err != nil {
		log.Fatalf("ChannelMessages: %v", err)
	}
	fmt.Printf("Retrieved %d recent messages\n", len(history))

	if !*mutate {
		fmt.Println("Read-only mode complete (pass -mutate to run write operations).")
		return
	}

	if *renameTopic != "" {
		updatedCh, err := client.ChannelEdit(ctx, channelID, model.ModifyChannelParams{
			Topic: model.NullableValue(*renameTopic),
		})
		if err != nil {
			log.Fatalf("ChannelEdit: %v", err)
		}
		fmt.Printf("Updated channel %s topic\n", updatedCh.ID)
	}

	title := "GoFlux Embed"
	desc := "Sent via Phase 1B REST API"
	color := int32(0x5865F2)
	sent, err := client.ChannelMessageSend(ctx, channelID, model.CreateMessageParams{
		Content: "Initial message",
		Embeds:  []model.Embed{{Title: &title, Description: &desc, Color: &color}},
	})
	if err != nil {
		log.Fatalf("ChannelMessageSend: %v", err)
	}

	reply, err := client.ChannelMessageSend(ctx, channelID, model.CreateMessageParams{
		Content:          "Replying to the embed message",
		MessageReference: &model.MessageReference{MessageID: sent.ID},
	})
	if err != nil {
		log.Fatalf("reply ChannelMessageSend: %v", err)
	}

	emoji := model.ReactionEmoji{Name: "👍"}
	if err := client.MessageReactionAdd(ctx, channelID, sent.ID, emoji); err != nil {
		log.Fatalf("MessageReactionAdd: %v", err)
	}
	if err := client.MessageReactionRemoveOwn(ctx, channelID, sent.ID, emoji); err != nil {
		log.Fatalf("MessageReactionRemoveOwn: %v", err)
	}

	if _, err := client.ChannelMessageEdit(ctx, channelID, sent.ID, model.EditMessageParams{
		Content: model.NullableValue("Edited message content"),
	}); err != nil {
		log.Fatalf("ChannelMessageEdit: %v", err)
	}

	if err := client.ChannelMessageDelete(ctx, channelID, reply.ID); err != nil {
		log.Fatalf("delete reply: %v", err)
	}
	if err := client.ChannelMessageDelete(ctx, channelID, sent.ID); err != nil {
		log.Fatalf("delete sent: %v", err)
	}
	fmt.Println("Completed send, embed, reply, reaction, edit, and delete workflow.")
}
