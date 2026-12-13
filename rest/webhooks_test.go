package rest_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func TestParseWebhookURL(t *testing.T) {
	const tok = "secret-webhook-tok-123"
	parsed, err := rest.ParseWebhookURL("https://fluxer.com/api/v1/webhooks/123456789/"+tok, false)
	if err != nil {
		t.Fatalf("ParseWebhookURL hosted: %v", err)
	}
	if parsed.APIBaseURL != "https://fluxer.com/api/v1" || parsed.WebhookID != 123456789 || parsed.Token != tok {
		t.Fatalf("unexpected parsed webhook: %+v", parsed)
	}
	if strings.Contains(parsed.String(), tok) || !strings.Contains(parsed.String(), "[REDACTED]") || strings.Contains(parsed.GoString(), tok) {
		t.Fatalf("ParsedWebhookURL formatting leaked token: %s / %#v", parsed.String(), parsed)
	}

	// Self-hosted prefix with http:// allowed explicitly, and root-level /webhooks/ path.
	selfHosted, err := rest.ParseWebhookURL("http://localhost:8080/fluxer/api/webhooks/987/"+tok+"/", true)
	if err != nil {
		t.Fatalf("ParseWebhookURL self-hosted: %v", err)
	}
	if selfHosted.APIBaseURL != "http://localhost:8080/fluxer/api/v1" || selfHosted.WebhookID != 987 {
		t.Fatalf("unexpected self-hosted parsed webhook: %+v", selfHosted)
	}
	rootWH, err := rest.ParseWebhookURL("https://fluxer.com/webhooks/987/"+tok, false)
	if err != nil || rootWH.APIBaseURL != "https://fluxer.com/v1" {
		t.Fatalf("ParseWebhookURL root path = %+v, %v", rootWH, err)
	}

	invalid := []string{
		"",
		"://bad",
		"https://user:pass@fluxer.com/api/v1/webhooks/1/tok",
		"https://fluxer.com/api/v1/webhooks/1/tok#frag",
		"http://fluxer.com/api/v1/webhooks/1/tok",
		"https://fluxer.com/short",
		"https://fluxer.com/api/v1/channels/1/tok",
		"https://fluxer.com/api/v1/webhooks/not-a-snowflake/tok",
		"https://fluxer.com/api/v1/webhooks/0/tok",
		"https://fluxer.com/api/v1/webhooks/1/..",
		"https://fluxer.com/api/v1/../../evil/webhooks/1/tok",
		"https://fluxer.com/api%3Ffoo=bar/webhooks/1/tok",
		"https://fluxer.com/api/v1/webhooks/%ZZ/tok",
		"https://fluxer.com/api/v1/webhooks/1/%ZZ",
	}
	for _, raw := range invalid {
		if _, err := rest.ParseWebhookURL(raw, false); !errors.Is(err, rest.ErrInvalidWebhookURL) {
			t.Fatalf("ParseWebhookURL(%q) = %v, want ErrInvalidWebhookURL", raw, err)
		}
	}
}

func TestWebhookManagementExecutionAndCredentialIsolation(t *testing.T) {
	const whTok = "wh-secret-token-999"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		isTokenRoute := strings.Contains(r.URL.Path, "/"+whTok)
		if isTokenRoute && r.Header.Get("Authorization") != "" {
			t.Errorf("webhook-token route %s leaked Authorization header!", r.URL.Path)
		}
		if !isTokenRoute && r.Header.Get("Authorization") != "Bot test-bot-token" {
			t.Errorf("bot route %s missing Bot Authorization header", r.URL.Path)
		}

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/10/webhooks":
			_, _ = w.Write([]byte(`[{"id":"50","type":1,"guild_id":"1","channel_id":"10","name":"Hook"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/999/webhooks":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/10/webhooks":
			_, _ = w.Write([]byte(`{"id":"50","type":1,"guild_id":"1","channel_id":"10","name":"Hook","token":"` + whTok + `"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/999/webhooks":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/1/webhooks":
			_, _ = w.Write([]byte(`[{"id":"50","type":1,"guild_id":"1","channel_id":"10","name":"Hook"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/999/webhooks":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/webhooks/50":
			_, _ = w.Write([]byte(`{"id":"50","type":1,"guild_id":"1","channel_id":"10","name":"Hook"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/webhooks/999":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/webhooks/50":
			_, _ = w.Write([]byte(`{"id":"50","type":1,"guild_id":"1","channel_id":"11","name":"Renamed"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/webhooks/999":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/webhooks/50":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/webhooks/50/"+whTok:
			_, _ = w.Write([]byte(`{"id":"50","type":1,"guild_id":"1","channel_id":"10","name":"Hook","token":"` + whTok + `"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/webhooks/999/"+whTok:
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/webhooks/50/"+whTok:
			_, _ = w.Write([]byte(`{"id":"50","type":1,"guild_id":"1","channel_id":"10","name":"TokRenamed","token":"` + whTok + `"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/webhooks/999/"+whTok:
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/webhooks/50/"+whTok:
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/webhooks/50/"+whTok:
			if r.URL.Query().Get("wait") == "true" {
				_, _ = w.Write([]byte(`{"id":"700","channel_id":"10","content":"hello webhook"}`))
				return
			}
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/webhooks/999/"+whTok:
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/webhooks/50/"+whTok+"/messages/700":
			_, _ = w.Write([]byte(`{"id":"700","channel_id":"10","content":"hello webhook"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/webhooks/50/"+whTok+"/messages/999":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/webhooks/50/"+whTok+"/messages/700":
			_, _ = w.Write([]byte(`{"id":"700","channel_id":"10","content":"edited webhook"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/webhooks/50/"+whTok+"/messages/999":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/webhooks/50/"+whTok+"/messages/700":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	botClient := newAdminTestClient(t, srv)
	ctx := context.Background()

	// Bot-authenticated webhook management.
	if _, err := botClient.ChannelWebhooks(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ChannelWebhooks(0) = %v", err)
	}
	if _, err := botClient.ChannelWebhooks(ctx, 999); err == nil {
		t.Fatal("expected error for forbidden ChannelWebhooks")
	}
	if ws, err := botClient.ChannelWebhooks(ctx, 10); err != nil || len(ws) != 1 {
		t.Fatalf("ChannelWebhooks = %+v, %v", ws, err)
	}

	if _, err := botClient.WebhookCreate(ctx, 0, model.CreateWebhookParams{Name: "x"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("WebhookCreate(0) = %v", err)
	}
	if _, err := botClient.WebhookCreate(ctx, 10, model.CreateWebhookParams{}); err == nil {
		t.Fatal("expected error for empty webhook name")
	}
	if _, err := botClient.WebhookCreate(ctx, 999, model.CreateWebhookParams{Name: "x"}); err == nil {
		t.Fatal("expected error for forbidden WebhookCreate")
	}
	if wh, err := botClient.WebhookCreate(ctx, 10, model.CreateWebhookParams{Name: "Hook"}); err != nil || wh.Token != whTok {
		t.Fatalf("WebhookCreate = %+v, %v", wh, err)
	}

	if _, err := botClient.GuildWebhooks(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildWebhooks(0) = %v", err)
	}
	if _, err := botClient.GuildWebhooks(ctx, 999); err == nil {
		t.Fatal("expected error for forbidden GuildWebhooks")
	}
	if ws, err := botClient.GuildWebhooks(ctx, 1); err != nil || len(ws) != 1 {
		t.Fatalf("GuildWebhooks = %+v, %v", ws, err)
	}

	if _, err := botClient.Webhook(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Webhook(0) = %v", err)
	}
	if _, err := botClient.Webhook(ctx, 999); err == nil {
		t.Fatal("expected error for unknown Webhook")
	}
	if wh, err := botClient.Webhook(ctx, 50); err != nil || wh.ID != 50 {
		t.Fatalf("Webhook = %+v, %v", wh, err)
	}

	if _, err := botClient.WebhookEdit(ctx, 0, model.ModifyWebhookParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("WebhookEdit(0) = %v", err)
	}
	if _, err := botClient.WebhookEdit(ctx, 999, model.ModifyWebhookParams{}); err == nil {
		t.Fatal("expected error for forbidden WebhookEdit")
	}
	if wh, err := botClient.WebhookEdit(ctx, 50, model.ModifyWebhookParams{Name: model.Some("Renamed")}); err != nil || wh.Name != "Renamed" {
		t.Fatalf("WebhookEdit = %+v, %v", wh, err)
	}

	if err := botClient.WebhookDelete(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("WebhookDelete(0) = %v", err)
	}
	if err := botClient.WebhookDelete(ctx, 50); err != nil {
		t.Fatalf("WebhookDelete = %v", err)
	}

	// Standalone webhook-only client (no bot token!) rejects bot-auth methods.
	defaultWH, err := rest.NewWebhookClient(rest.WebhookClientConfig{})
	if err != nil || defaultWH.APIBaseURL() != "https://fluxer.com/api/v1" {
		t.Fatalf("NewWebhookClient default = %v, %v", defaultWH, err)
	}
	if _, err := defaultWH.CurrentUser(ctx); !errors.Is(err, rest.ErrEmptyToken) {
		t.Fatalf("bot method on webhook-only client = %v, want ErrEmptyToken", err)
	}
	if _, err := defaultWH.ChannelMessageSendWithFiles(ctx, 1, model.CreateMessageParams{}, []rest.File{
		{Name: "a.txt", Reader: strings.NewReader("hi")},
	}); !errors.Is(err, rest.ErrEmptyToken) {
		t.Fatalf("bot multipart on webhook-only client = %v, want ErrEmptyToken", err)
	}

	whClient, err := rest.NewWebhookClient(rest.WebhookClientConfig{
		APIBaseURL:        srv.URL + "/v1",
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		t.Fatalf("NewWebhookClient: %v", err)
	}

	// Token-authenticated webhook endpoints (on standalone client AND bot client — zero Bot header leaked!).
	if _, err := whClient.WebhookWithToken(ctx, 0, whTok); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("WebhookWithToken(0) = %v", err)
	}
	if _, err := whClient.WebhookWithToken(ctx, 50, "bad/tok"); !errors.Is(err, rest.ErrInvalidWebhookToken) {
		t.Fatalf("WebhookWithToken(bad) = %v", err)
	}
	if _, err := whClient.WebhookWithToken(ctx, 999, whTok); err == nil {
		t.Fatal("expected error for unknown WebhookWithToken")
	}
	if wh, err := whClient.WebhookWithToken(ctx, 50, whTok); err != nil || wh.ID != 50 {
		t.Fatalf("WebhookWithToken = %+v, %v", wh, err)
	}

	if _, err := whClient.WebhookEditWithToken(ctx, 0, whTok, model.ModifyWebhookTokenParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("WebhookEditWithToken(0) = %v", err)
	}
	if _, err := whClient.WebhookEditWithToken(ctx, 50, "", model.ModifyWebhookTokenParams{}); !errors.Is(err, rest.ErrInvalidWebhookToken) {
		t.Fatalf("WebhookEditWithToken(empty) = %v", err)
	}
	if _, err := whClient.WebhookEditWithToken(ctx, 999, whTok, model.ModifyWebhookTokenParams{}); err == nil {
		t.Fatal("expected error for forbidden WebhookEditWithToken")
	}
	if wh, err := whClient.WebhookEditWithToken(ctx, 50, whTok, model.ModifyWebhookTokenParams{Name: model.Some("TokRenamed")}); err != nil || wh.Name != "TokRenamed" {
		t.Fatalf("WebhookEditWithToken = %+v, %v", wh, err)
	}

	if err := whClient.WebhookDeleteWithToken(ctx, 0, whTok); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("WebhookDeleteWithToken(0) = %v", err)
	}
	if err := whClient.WebhookDeleteWithToken(ctx, 50, ".."); !errors.Is(err, rest.ErrInvalidWebhookToken) {
		t.Fatalf("WebhookDeleteWithToken(..) = %v", err)
	}
	if err := whClient.WebhookDeleteWithToken(ctx, 50, whTok); err != nil {
		t.Fatalf("WebhookDeleteWithToken = %v", err)
	}

	// Execute (wait=false -> nil message; wait=true -> *model.Message; multipart with files).
	if _, err := botClient.WebhookExecute(ctx, 0, whTok, model.ExecuteWebhookParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("WebhookExecute(0) = %v", err)
	}
	if _, err := botClient.WebhookExecute(ctx, 50, "", model.ExecuteWebhookParams{}); !errors.Is(err, rest.ErrInvalidWebhookToken) {
		t.Fatalf("WebhookExecute(empty) = %v", err)
	}
	if _, err := botClient.WebhookExecute(ctx, 999, whTok, model.ExecuteWebhookParams{Wait: true}); err == nil {
		t.Fatal("expected error for 404 WebhookExecute")
	}
	if msg, err := botClient.WebhookExecute(ctx, 50, whTok, model.ExecuteWebhookParams{Content: "fire and forget", ThreadID: 88}); err != nil || msg != nil {
		t.Fatalf("WebhookExecute(wait=false) = %+v, %v", msg, err)
	}
	if msg, err := whClient.WebhookExecute(ctx, 50, whTok, model.ExecuteWebhookParams{Wait: true, Content: "hello webhook"}); err != nil || msg == nil || msg.ID != 700 {
		t.Fatalf("WebhookExecute(wait=true) = %+v, %v", msg, err)
	}

	// ExecuteWithFiles (empty files delegates; wait=false & wait=true multipart).
	if msg, err := whClient.WebhookExecuteWithFiles(ctx, 50, whTok, model.ExecuteWebhookParams{Wait: true, Content: "no files"}, nil); err != nil || msg == nil {
		t.Fatalf("WebhookExecuteWithFiles(nil) = %+v, %v", msg, err)
	}
	if _, err := whClient.WebhookExecuteWithFiles(ctx, 0, whTok, model.ExecuteWebhookParams{}, []rest.File{{Name: "a.txt", Reader: strings.NewReader("x")}}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("WebhookExecuteWithFiles(0) = %v", err)
	}
	if _, err := whClient.WebhookExecuteWithFiles(ctx, 50, "", model.ExecuteWebhookParams{}, []rest.File{{Name: "a.txt", Reader: strings.NewReader("x")}}); !errors.Is(err, rest.ErrInvalidWebhookToken) {
		t.Fatalf("WebhookExecuteWithFiles(empty tok) = %v", err)
	}
	if _, err := whClient.WebhookExecuteWithFiles(ctx, 999, whTok, model.ExecuteWebhookParams{Wait: true}, []rest.File{{Name: "a.txt", Reader: strings.NewReader("x")}}); err == nil {
		t.Fatal("expected error for 404 multipart webhook")
	}
	if msg, err := whClient.WebhookExecuteWithFiles(ctx, 50, whTok, model.ExecuteWebhookParams{Wait: false}, []rest.File{{Name: "a.txt", Reader: strings.NewReader("x")}}); err != nil || msg != nil {
		t.Fatalf("WebhookExecuteWithFiles(wait=false) = %+v, %v", msg, err)
	}
	if msg, err := whClient.WebhookExecuteWithFiles(ctx, 50, whTok, model.ExecuteWebhookParams{Wait: true}, []rest.File{{Name: "a.txt", Reader: strings.NewReader("x")}}); err != nil || msg == nil || msg.ID != 700 {
		t.Fatalf("WebhookExecuteWithFiles(wait=true) = %+v, %v", msg, err)
	}

	// Webhook message get / edit / delete.
	if _, err := whClient.WebhookMessage(ctx, 0, whTok, 700, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("WebhookMessage(0) = %v", err)
	}
	if _, err := whClient.WebhookMessage(ctx, 50, "", 700, 0); !errors.Is(err, rest.ErrInvalidWebhookToken) {
		t.Fatalf("WebhookMessage(empty) = %v", err)
	}
	if _, err := whClient.WebhookMessage(ctx, 50, whTok, 999, 0); err == nil {
		t.Fatal("expected error for 404 WebhookMessage")
	}
	if msg, err := whClient.WebhookMessage(ctx, 50, whTok, 700, 88); err != nil || msg.ID != 700 {
		t.Fatalf("WebhookMessage = %+v, %v", msg, err)
	}

	if _, err := whClient.WebhookMessageEdit(ctx, 0, whTok, 700, model.EditWebhookMessageParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("WebhookMessageEdit(0) = %v", err)
	}
	if _, err := whClient.WebhookMessageEdit(ctx, 50, "", 700, model.EditWebhookMessageParams{}); !errors.Is(err, rest.ErrInvalidWebhookToken) {
		t.Fatalf("WebhookMessageEdit(empty) = %v", err)
	}
	if _, err := whClient.WebhookMessageEdit(ctx, 50, whTok, 999, model.EditWebhookMessageParams{}); err == nil {
		t.Fatal("expected error for 404 WebhookMessageEdit")
	}
	if msg, err := whClient.WebhookMessageEdit(ctx, 50, whTok, 700, model.EditWebhookMessageParams{ThreadID: 88, Content: model.NullableValue("edited webhook")}); err != nil || msg.Content != "edited webhook" {
		t.Fatalf("WebhookMessageEdit = %+v, %v", msg, err)
	}

	if err := whClient.WebhookMessageDelete(ctx, 0, whTok, 700, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("WebhookMessageDelete(0) = %v", err)
	}
	if err := whClient.WebhookMessageDelete(ctx, 50, "", 700, 0); !errors.Is(err, rest.ErrInvalidWebhookToken) {
		t.Fatalf("WebhookMessageDelete(empty) = %v", err)
	}
	if err := whClient.WebhookMessageDelete(ctx, 50, whTok, 700, 88); err != nil {
		t.Fatalf("WebhookMessageDelete = %v", err)
	}

	// Transport error AND cancelled-context *url.Error MUST redact webhook token (including percent-encoded form).
	const specialTok = "wh-secret[999]"
	closedSrv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closedURL := closedSrv.URL
	closedSrv.Close()
	failWH, err := rest.NewWebhookClient(rest.WebhookClientConfig{
		APIBaseURL:        closedURL + "/v1",
		AllowInsecureHTTP: true,
	})
	if err != nil {
		t.Fatalf("NewWebhookClient: %v", err)
	}
	_, execErr := failWH.WebhookExecute(ctx, 50, specialTok, model.ExecuteWebhookParams{Content: "fail"})
	if execErr == nil {
		t.Fatal("expected transport error against closed server")
	}
	if strings.Contains(execErr.Error(), specialTok) || strings.Contains(execErr.Error(), "wh-secret%5B999%5D") {
		t.Fatalf("transport error leaked webhook token: %s", execErr.Error())
	}

	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	_, cancelErr := whClient.WebhookExecute(cancelCtx, 50, specialTok, model.ExecuteWebhookParams{Content: "canceled"})
	if !errors.Is(cancelErr, context.Canceled) {
		t.Fatalf("cancelled webhook error = %v, want context.Canceled", cancelErr)
	}
	if strings.Contains(cancelErr.Error(), specialTok) || strings.Contains(cancelErr.Error(), "wh-secret%5B999%5D") {
		t.Fatalf("cancelled *url.Error leaked webhook token: %s", cancelErr.Error())
	}
}

func FuzzParseWebhookURL(f *testing.F) {
	f.Add("https://fluxer.com/api/v1/webhooks/123456789/abc_def-123", false)
	f.Add("http://localhost:8080/webhooks/1/tok", true)
	f.Add("not-a-url", false)
	f.Fuzz(func(t *testing.T, raw string, allowInsecure bool) {
		_, _ = rest.ParseWebhookURL(raw, allowInsecure)
	})
}
