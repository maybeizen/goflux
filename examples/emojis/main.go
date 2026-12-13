// Command emojis demonstrates listing custom guild emojis and optionally
// creating a new emoji from a local image file using assets.EncodeDataURI.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/maybeizen/goflux"
	"github.com/maybeizen/goflux/assets"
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

	emojis, err := client.GuildEmojis(ctx, guildID)
	if err != nil {
		log.Fatalf("list emojis: %v", err)
	}
	for _, e := range emojis {
		fmt.Printf("%s -> %s\n", e.Name, e.Mention())
	}

	if imgPath := os.Getenv("FLUXER_EMOJI_IMAGE"); imgPath != "" && os.Getenv("FLUXER_CONFIRM_EMOJI_CREATE") == "1" {
		f, err := os.Open(imgPath)
		if err != nil {
			log.Fatalf("open image: %v", err)
		}
		defer func() { _ = f.Close() }()

		dataURI, err := assets.EncodeDataURI(f, 0)
		if err != nil {
			log.Fatalf("encode image: %v", err)
		}
		created, err := client.GuildEmojiCreate(ctx, guildID, model.CreateGuildEmojiParams{
			Name:  "goflux_emoji",
			Image: dataURI,
		})
		if err != nil {
			log.Fatalf("create emoji: %v", err)
		}
		fmt.Printf("Created emoji %s\n", created.Mention())
	}
}
