package rest_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func TestChannelMessageSend(t *testing.T) {
	var gotBody map[string]any
	var gotContentType string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/prefix/v1/channels/200000000000000002/messages" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"UNKNOWN_CHANNEL","message":"Unknown Channel"}`))
			return
		}
		if r.Header.Get("Authorization") != "Bot msg-token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":"INVALID_AUTH_TOKEN","message":"Invalid token"}`))
			return
		}
		gotContentType = r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		// Fluxer returns HTTP 200 for POST /channels/{channel_id}/messages.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"id": "555000000000000001",
			"channel_id": "200000000000000002",
			"author": {
				"id": "100000000000000001",
				"username": "goflux",
				"discriminator": "0001",
				"global_name": null,
				"avatar": null,
				"bot": true,
				"flags": 0
			},
			"type": 0,
			"flags": 4096,
			"content": "Hello from GoFlux!",
			"timestamp": "2026-12-12T21:00:00Z",
			"pinned": false,
			"mention_everyone": false,
			"tts": false,
			"mentions": [],
			"mention_roles": [],
			"nonce": "n-1"
		}`))
	}))
	defer srv.Close()

	c, err := rest.New(rest.Config{
		Token:             "msg-token",
		APIBaseURL:        srv.URL + "/prefix",
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		t.Fatalf("rest.New: %v", err)
	}

	chID, _ := model.ParseSnowflake("200000000000000002")

	// Validation errors (zero ID and empty content) do not hit the network.
	if _, err := c.ChannelMessageSend(context.Background(), 0, model.CreateMessageParams{Content: "hi"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("zero channelID err = %v, want ErrInvalidID", err)
	}
	if _, err := c.ChannelMessageSend(context.Background(), chID, model.CreateMessageParams{}); !errors.Is(err, model.ErrEmptyMessageContent) {
		t.Fatalf("empty content err = %v, want ErrEmptyMessageContent", err)
	}

	// Success with path prefix preserved and optional fields encoded.
	msg, err := c.ChannelMessageSend(context.Background(), chID, model.CreateMessageParams{
		Content: "Hello from GoFlux!",
		Flags:   model.Some(model.MessageFlagSuppressNotifications),
		Nonce:   model.Some("n-1"),
	})
	if err != nil {
		t.Fatalf("ChannelMessageSend error: %v", err)
	}
	if gotContentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", gotContentType)
	}
	if gotBody["content"] != "Hello from GoFlux!" || gotBody["nonce"] != "n-1" {
		t.Fatalf("unexpected request JSON: %v", gotBody)
	}
	if _, hasTTS := gotBody["tts"]; hasTTS {
		t.Fatalf("unset TTS must be omitted from JSON, got: %v", gotBody)
	}
	if msg.ID.String() != "555000000000000001" || msg.ChannelID != chID || msg.Content != "Hello from GoFlux!" {
		t.Fatalf("unexpected message response: %+v", msg)
	}

	// Error propagation (404).
	missingID, _ := model.ParseSnowflake("404")
	if _, err := c.ChannelMessageSend(context.Background(), missingID, model.CreateMessageParams{Content: "hi"}); !errors.Is(err, &model.APIError{StatusCode: 404, Code: "UNKNOWN_CHANNEL"}) {
		t.Fatalf("missing channel err = %v, want 404 UNKNOWN_CHANNEL", err)
	}

	// Context cancellation propagation.
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.ChannelMessageSend(cctx, chID, model.CreateMessageParams{Content: "hi"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled err = %v, want context.Canceled", err)
	}
}
