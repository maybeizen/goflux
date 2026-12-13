package rest_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func TestCurrentUserAndChannelEndpoints(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bot test-bot-token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":"INVALID_AUTH_TOKEN","message":"Invalid token"}`))
			return
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/users/@me":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"id": "100000000000000001",
				"username": "goflux",
				"discriminator": "0001",
				"global_name": "GoFlux",
				"avatar": null,
				"bot": true,
				"flags": 16,
				"verified": true
			}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/200000000000000002":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"id": "200000000000000002",
				"type": 0,
				"guild_id": "300000000000000003",
				"name": "general",
				"topic": "Bot testing"
			}`))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"UNKNOWN_CHANNEL","message":"Unknown Channel"}`))
		}
	}))
	defer srv.Close()

	c, err := rest.New(rest.Config{
		Token:             "test-bot-token",
		APIBaseURL:        srv.URL,
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		t.Fatalf("rest.New: %v", err)
	}

	// CurrentUser success.
	u, err := c.CurrentUser(context.Background())
	if err != nil {
		t.Fatalf("CurrentUser error: %v", err)
	}
	if u.ID.String() != "100000000000000001" || u.Username != "goflux" || !u.Bot {
		t.Fatalf("unexpected user: %+v", u)
	}

	// Channel success.
	chID, _ := model.ParseSnowflake("200000000000000002")
	ch, err := c.Channel(context.Background(), chID)
	if err != nil {
		t.Fatalf("Channel error: %v", err)
	}
	if ch.ID != chID || ch.Type != model.ChannelTypeGuildText || ch.Name == nil || *ch.Name != "general" {
		t.Fatalf("unexpected channel: %+v", ch)
	}

	// Channel zero ID validation.
	if _, err := c.Channel(context.Background(), 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Channel(0) err = %v, want ErrInvalidID", err)
	}

	// Channel 404 propagation.
	missingID, _ := model.ParseSnowflake("999")
	if _, err := c.Channel(context.Background(), missingID); !errors.Is(err, &model.APIError{StatusCode: 404, Code: "UNKNOWN_CHANNEL"}) {
		t.Fatalf("Channel(missing) err = %v, want 404 UNKNOWN_CHANNEL", err)
	}

	// CurrentUser failure propagation (bad token).
	badClient, _ := rest.New(rest.Config{
		Token:             "wrong-token",
		APIBaseURL:        srv.URL,
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if _, err := badClient.CurrentUser(context.Background()); !errors.Is(err, &model.APIError{StatusCode: 401, Code: "INVALID_AUTH_TOKEN"}) {
		t.Fatalf("CurrentUser(bad token) err = %v, want 401 INVALID_AUTH_TOKEN", err)
	}
}
