// Command rest demonstrates REST-only usage of GoFlux without opening a
// Gateway connection: resolving a Fluxer instance, fetching the current bot
// identity, optionally fetching a channel, and optionally sending a text
// message when explicitly opted in via -send.
package main

import (
	"context"
	"errors"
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
	sendText := flag.String("send", "", "explicitly send this text message to FLUXER_CHANNEL_ID (opt-in)")
	allowHTTP := flag.Bool("allow-insecure-http", false, "allow plaintext http:// for local development only")
	timeout := flag.Duration("timeout", 20*time.Second, "overall request context deadline")
	flag.Parse()

	token := os.Getenv("FLUXER_BOT_TOKEN")
	if token == "" {
		log.Fatal("FLUXER_BOT_TOKEN must be set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	discCfg := discovery.Config{
		InstanceURL:        os.Getenv("FLUXER_INSTANCE_URL"),
		APIBaseURLOverride: os.Getenv("FLUXER_API_BASE_URL"),
		AllowInsecureHTTP:  *allowHTTP,
	}

	client, resolved, err := rest.Discover(ctx, discCfg, rest.Config{
		Token: token,
	})
	if err != nil {
		log.Fatalf("discover/init REST client: %v", err)
	}
	fmt.Printf("Resolved API base: %s\n", resolved.APIBaseURL)

	me, err := client.CurrentUser(ctx)
	if err != nil {
		fatalAPI("CurrentUser", err)
	}
	fmt.Printf("Authenticated as: %s#%s (id=%s, bot=%v)\n", me.Username, me.Discriminator, me.ID, me.Bot)

	rawChannelID := os.Getenv("FLUXER_CHANNEL_ID")
	if rawChannelID == "" {
		return
	}

	channelID, err := model.ParseSnowflake(rawChannelID)
	if err != nil {
		log.Fatalf("parse FLUXER_CHANNEL_ID: %v", err)
	}

	ch, err := client.Channel(ctx, channelID)
	if err != nil {
		fatalAPI("Channel", err)
	}
	name := "<unnamed>"
	if ch.Name != nil {
		name = *ch.Name
	}
	fmt.Printf("Channel: %s (id=%s, type=%d)\n", name, ch.ID, ch.Type)

	if *sendText == "" {
		fmt.Println("Skipping message send (pass -send \"hello\" to opt in).")
		return
	}

	msg, err := client.ChannelMessageSend(ctx, channelID, model.CreateMessageParams{
		Content: *sendText,
	})
	if err != nil {
		fatalAPI("ChannelMessageSend", err)
	}
	fmt.Printf("Sent message id=%s in channel=%s\n", msg.ID, msg.ChannelID)
}

func fatalAPI(op string, err error) {
	var apiErr *model.APIError
	if errors.As(err, &apiErr) {
		log.Fatalf("%s failed: status=%d code=%s message=%q field_errors=%d",
			op, apiErr.StatusCode, apiErr.Code, apiErr.Message, len(apiErr.Errors))
	}
	log.Fatalf("%s failed: %v", op, err)
}
