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

func TestGatewayBotEndpoint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/gateway/bot" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") != "Bot gw-tok" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":"INVALID_AUTH_TOKEN","message":"Invalid token"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"url": "wss://gateway.fluxer.com",
			"shards": 1,
			"session_start_limit": {
				"total": 1000,
				"remaining": 999,
				"reset_after": 14400000,
				"max_concurrency": 1
			}
		}`))
	}))
	defer srv.Close()

	c, err := rest.New(rest.Config{
		Token:             "gw-tok",
		APIBaseURL:        srv.URL,
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		t.Fatalf("rest.New: %v", err)
	}

	got, err := c.GatewayBot(context.Background())
	if err != nil {
		t.Fatalf("GatewayBot error: %v", err)
	}
	if got.URL != "wss://gateway.fluxer.com" || got.Shards != 1 || got.SessionStartLimit.Total != 1000 {
		t.Fatalf("unexpected GatewayBot response: %+v", got)
	}

	badClient, _ := rest.New(rest.Config{
		Token:             "bad",
		APIBaseURL:        srv.URL,
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if _, err := badClient.GatewayBot(context.Background()); !errors.Is(err, &model.APIError{StatusCode: 401, Code: "INVALID_AUTH_TOKEN"}) {
		t.Fatalf("GatewayBot(bad tok) err = %v", err)
	}
}
