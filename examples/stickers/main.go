// Command stickers demonstrates listing custom guild stickers and optionally
// creating a new sticker from a local image file using assets.EncodeDataURI.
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

	stickers, err := client.GuildStickers(ctx, guildID)
	if err != nil {
		log.Fatalf("list stickers: %v", err)
	}
	for _, s := range stickers {
		fmt.Printf("%s (%s) tags=%v\n", s.Name, s.ID, s.Tags)
	}

	if imgPath := os.Getenv("FLUXER_STICKER_IMAGE"); imgPath != "" && os.Getenv("FLUXER_CONFIRM_STICKER_CREATE") == "1" {
		f, err := os.Open(imgPath)
		if err != nil {
			log.Fatalf("open image: %v", err)
		}
		defer func() { _ = f.Close() }()

		dataURI, err := assets.EncodeDataURI(f, 0)
		if err != nil {
			log.Fatalf("encode image: %v", err)
		}
		created, err := client.GuildStickerCreate(ctx, guildID, model.CreateGuildStickerParams{
			Name:        "goflux_sticker",
			Description: model.NullableValue("Uploaded via GoFlux"),
			Tags:        []string{"goflux"},
			Image:       dataURI,
		})
		if err != nil {
			log.Fatalf("create sticker: %v", err)
		}
		fmt.Printf("Created sticker %s (%s)\n", created.Name, created.ID)
	}
}
