// Command attachments demonstrates streaming a local file upload to a Fluxer
// channel using rest.Client.ChannelMessageSendWithFiles without loading the
// entire file into memory.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/maybeizen/goflux/discovery"
	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func main() {
	filePath := flag.String("file", "", "path to a local file to upload (required)")
	caption := flag.String("caption", "Uploaded via GoFlux", "optional message caption")
	spoiler := flag.Bool("spoiler", false, "mark attachment as spoiler")
	flag.Parse()

	token := os.Getenv("FLUXER_BOT_TOKEN")
	rawChannelID := os.Getenv("FLUXER_CHANNEL_ID")
	if token == "" || rawChannelID == "" || *filePath == "" {
		log.Fatal("FLUXER_BOT_TOKEN, FLUXER_CHANNEL_ID, and -file must be set")
	}
	channelID, err := model.ParseSnowflake(rawChannelID)
	if err != nil {
		log.Fatalf("parse FLUXER_CHANNEL_ID: %v", err)
	}

	f, err := os.Open(*filePath)
	if err != nil {
		log.Fatalf("open file: %v", err)
	}
	defer func() { _ = f.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	client, _, err := rest.Discover(ctx, discovery.Config{
		InstanceURL:        os.Getenv("FLUXER_INSTANCE_URL"),
		APIBaseURLOverride: os.Getenv("FLUXER_API_BASE_URL"),
	}, rest.Config{Token: token})
	if err != nil {
		log.Fatalf("init REST client: %v", err)
	}

	msg, err := client.ChannelMessageSendWithFiles(ctx, channelID, model.CreateMessageParams{
		Content: *caption,
	}, []rest.File{
		{
			Name:    filepath.Base(*filePath),
			Spoiler: *spoiler,
			Reader:  f,
		},
	})
	if err != nil {
		log.Fatalf("ChannelMessageSendWithFiles: %v", err)
	}
	fmt.Printf("Uploaded %d attachment(s) in message %s\n", len(msg.Attachments), msg.ID)
}
