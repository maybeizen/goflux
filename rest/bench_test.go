package rest_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func BenchmarkRESTCurrentUser(b *testing.B) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"100","username":"fluxbot","bot":true}`))
	}))
	defer srv.Close()

	c, err := rest.New(rest.Config{
		Token:             "bench-token",
		APIBaseURL:        srv.URL + "/v1",
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		b.Fatal(err)
	}
	ctx := context.Background()

	b.ReportAllocs()
	for b.Loop() {
		if _, err := c.CurrentUser(ctx); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRESTChannelMessageSend(b *testing.B) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"200","channel_id":"10","content":"hello"}`))
	}))
	defer srv.Close()

	c, err := rest.New(rest.Config{
		Token:             "bench-token",
		APIBaseURL:        srv.URL + "/v1",
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		b.Fatal(err)
	}
	ctx := context.Background()
	params := model.CreateMessageParams{Content: "hello"}

	b.ReportAllocs()
	for b.Loop() {
		if _, err := c.ChannelMessageSend(ctx, 10, params); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseWebhookURL(b *testing.B) {
	const raw = "https://fluxer.com/api/v1/webhooks/123456789012345678/abc_def-1234567890"
	b.ReportAllocs()
	for b.Loop() {
		if _, err := rest.ParseWebhookURL(raw, false); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSnowflakeAndPermissionsJSON(b *testing.B) {
	type payload struct {
		ID    model.Snowflake   `json:"id"`
		Perms model.Permissions `json:"perms"`
	}
	in := []byte(`{"id":"123456789012345678","perms":"72057594037927936"}`)
	b.ReportAllocs()
	for b.Loop() {
		var p payload
		if err := json.Unmarshal(in, &p); err != nil {
			b.Fatal(err)
		}
		if _, err := json.Marshal(p); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAPIErrorDecode(b *testing.B) {
	body := []byte(`{"code":"MISSING_PERMISSIONS","message":"Missing Permissions"}`)
	b.ReportAllocs()
	for b.Loop() {
		_ = model.DecodeAPIError(http.StatusForbidden, body)
	}
}

func BenchmarkWebhookExecuteWithFile(b *testing.B) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c, err := rest.NewWebhookClient(rest.WebhookClientConfig{
		APIBaseURL:        srv.URL + "/v1",
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		b.Fatal(err)
	}
	ctx := context.Background()

	b.ReportAllocs()
	for b.Loop() {
		_, err := c.WebhookExecuteWithFiles(ctx, 50, "bench-wh-tok", model.ExecuteWebhookParams{Content: "file"}, []rest.File{
			{Name: "note.txt", ContentType: "text/plain", Reader: strings.NewReader("hello world")},
		})
		if err != nil {
			b.Fatal(err)
		}
	}
}
