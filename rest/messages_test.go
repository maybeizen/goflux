package rest_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

const sampleMessageJSON = `{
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
}`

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
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(sampleMessageJSON))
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

	if _, err := c.ChannelMessageSend(context.Background(), 0, model.CreateMessageParams{Content: "hi"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("zero channelID err = %v, want ErrInvalidID", err)
	}
	if _, err := c.ChannelMessageSend(context.Background(), chID, model.CreateMessageParams{}); !errors.Is(err, model.ErrEmptyMessageContent) {
		t.Fatalf("empty content err = %v, want ErrEmptyMessageContent", err)
	}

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

	missingID, _ := model.ParseSnowflake("404")
	if _, err := c.ChannelMessageSend(context.Background(), missingID, model.CreateMessageParams{Content: "hi"}); !errors.Is(err, &model.APIError{StatusCode: 404, Code: "UNKNOWN_CHANNEL"}) {
		t.Fatalf("missing channel err = %v, want 404 UNKNOWN_CHANNEL", err)
	}

	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.ChannelMessageSend(cctx, chID, model.CreateMessageParams{Content: "hi"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled err = %v, want context.Canceled", err)
	}
}

func TestMessageEndpointsFullSuite(t *testing.T) {
	var lastQuery string
	var lastPatchBody string
	var lastBulkBody string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastQuery = r.URL.RawQuery
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/200/messages/555":
			_, _ = w.Write([]byte(sampleMessageJSON))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/200/messages":
			_, _ = w.Write([]byte("[" + sampleMessageJSON + "]"))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/200/messages":
			_, _ = io.Copy(io.Discard, r.Body)
			_, _ = w.Write([]byte(sampleMessageJSON))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/channels/200/messages/555":
			b, _ := io.ReadAll(r.Body)
			lastPatchBody = string(b)
			_, _ = w.Write([]byte(sampleMessageJSON))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/channels/200/messages/555":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/200/messages/bulk-delete":
			b, _ := io.ReadAll(r.Body)
			lastBulkBody = string(b)
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/200/messages/555/crosspost":
			_, _ = w.Write([]byte(sampleMessageJSON))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/200/messages/pins":
			_, _ = w.Write([]byte(`{"items":[{"message":` + sampleMessageJSON + `,"pinned_at":"2026-12-12T21:05:00Z"}],"has_more":true}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v1/channels/200/pins/555":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/channels/200/pins/555":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/200/typing":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NOT_FOUND","message":"Not Found"}`))
		}
	}))
	defer srv.Close()

	c, err := rest.New(rest.Config{
		Token:             "tok",
		APIBaseURL:        srv.URL,
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		t.Fatalf("rest.New: %v", err)
	}
	chID := model.Snowflake(200)
	msgID := model.Snowflake(555)
	badCh := model.Snowflake(999)

	// 1. Get single message + validation + error.
	if _, err := c.ChannelMessage(context.Background(), 0, msgID); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ChannelMessage(0) = %v", err)
	}
	if _, err := c.ChannelMessage(context.Background(), badCh, msgID); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("ChannelMessage(404) = %v", err)
	}
	if m, err := c.ChannelMessage(context.Background(), chID, msgID); err != nil || m.ID.String() != "555000000000000001" {
		t.Fatalf("ChannelMessage = %v, %v", m, err)
	}

	// 2. List messages with pagination query params + validation + error.
	if _, err := c.ChannelMessages(context.Background(), 0, model.ListMessagesParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ChannelMessages(0) = %v", err)
	}
	if _, err := c.ChannelMessages(context.Background(), badCh, model.ListMessagesParams{}); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("ChannelMessages(404) = %v", err)
	}
	msgs, err := c.ChannelMessages(context.Background(), chID, model.ListMessagesParams{
		Limit:     25,
		Before:    100,
		After:     50,
		Around:    75,
		WithSaved: model.Some(true),
	})
	if err != nil || len(msgs) != 1 {
		t.Fatalf("ChannelMessages = %d, %v", len(msgs), err)
	}
	for _, want := range []string{"limit=25", "before=100", "after=50", "around=75", "with_saved=true"} {
		if !strings.Contains(lastQuery, want) {
			t.Fatalf("query %q missing %q", lastQuery, want)
		}
	}

	// 3. Send with files (empty delegates to JSON; non-empty streams multipart; error & validation).
	if _, err := c.ChannelMessageSendWithFiles(context.Background(), chID, model.CreateMessageParams{Content: "json"}, nil); err != nil {
		t.Fatalf("SendWithFiles(empty) = %v", err)
	}
	if _, err := c.ChannelMessageSendWithFiles(context.Background(), 0, model.CreateMessageParams{Content: "x"}, []rest.File{{Name: "a.txt", Reader: strings.NewReader("hi")}}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("SendWithFiles(0) = %v", err)
	}
	if _, err := c.ChannelMessageSendWithFiles(context.Background(), chID, model.CreateMessageParams{Content: "x"}, []rest.File{{Name: "a.txt", Reader: nil}}); !errors.Is(err, rest.ErrInvalidFile) {
		t.Fatalf("SendWithFiles(nil reader) = %v", err)
	}
	if _, err := c.ChannelMessageSendWithFiles(context.Background(), badCh, model.CreateMessageParams{Content: "x"}, []rest.File{{Name: "a.txt", Reader: strings.NewReader("hi")}}); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("SendWithFiles(404) = %v", err)
	}
	if m, err := c.ChannelMessageSendWithFiles(context.Background(), chID, model.CreateMessageParams{Content: "attached"}, []rest.File{{Name: "a.txt", Reader: strings.NewReader("hi")}}); err != nil || m == nil {
		t.Fatalf("SendWithFiles = %v, %v", m, err)
	}

	// 4. Edit message (JSON + multipart + validation + error).
	if _, err := c.ChannelMessageEdit(context.Background(), 0, msgID, model.EditMessageParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Edit(0) = %v", err)
	}
	if _, err := c.ChannelMessageEdit(context.Background(), badCh, msgID, model.EditMessageParams{}); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("Edit(404) = %v", err)
	}
	if _, err := c.ChannelMessageEdit(context.Background(), chID, msgID, model.EditMessageParams{
		Content: model.Null[string](),
	}); err != nil {
		t.Fatalf("Edit(null content) = %v", err)
	}
	if lastPatchBody != `{"content":null}` {
		t.Fatalf("Edit body = %s, want {\"content\":null}", lastPatchBody)
	}

	if _, err := c.ChannelMessageEditWithFiles(context.Background(), chID, msgID, model.EditMessageParams{Content: model.NullableValue("updated")}, nil); err != nil {
		t.Fatalf("EditWithFiles(empty) = %v", err)
	}
	if _, err := c.ChannelMessageEditWithFiles(context.Background(), 0, msgID, model.EditMessageParams{}, []rest.File{{Name: "b.txt", Reader: strings.NewReader("hi")}}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("EditWithFiles(0) = %v", err)
	}
	if _, err := c.ChannelMessageEditWithFiles(context.Background(), chID, msgID, model.EditMessageParams{}, []rest.File{{Name: "b.txt", Reader: nil}}); !errors.Is(err, rest.ErrInvalidFile) {
		t.Fatalf("EditWithFiles(nil reader) = %v", err)
	}
	if _, err := c.ChannelMessageEditWithFiles(context.Background(), badCh, msgID, model.EditMessageParams{}, []rest.File{{Name: "b.txt", Reader: strings.NewReader("hi")}}); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("EditWithFiles(404) = %v", err)
	}
	if m, err := c.ChannelMessageEditWithFiles(context.Background(), chID, msgID, model.EditMessageParams{}, []rest.File{{Name: "b.txt", Reader: strings.NewReader("hi")}}); err != nil || m == nil {
		t.Fatalf("EditWithFiles = %v, %v", m, err)
	}

	// 5. Delete & bulk delete.
	if err := c.ChannelMessageDelete(context.Background(), 0, msgID); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Delete(0) = %v", err)
	}
	if err := c.ChannelMessageDelete(context.Background(), chID, msgID); err != nil {
		t.Fatalf("Delete = %v", err)
	}

	if err := c.ChannelMessagesBulkDelete(context.Background(), 0, []model.Snowflake{1}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("BulkDelete(0 ch) = %v", err)
	}
	if err := c.ChannelMessagesBulkDelete(context.Background(), chID, nil); !errors.Is(err, rest.ErrInvalidMessageBatch) {
		t.Fatalf("BulkDelete(empty) = %v", err)
	}
	if err := c.ChannelMessagesBulkDelete(context.Background(), chID, []model.Snowflake{1, 0}); !errors.Is(err, rest.ErrInvalidMessageBatch) {
		t.Fatalf("BulkDelete(zero id) = %v", err)
	}
	if err := c.ChannelMessagesBulkDelete(context.Background(), chID, []model.Snowflake{10, 20}); err != nil {
		t.Fatalf("BulkDelete = %v", err)
	}
	if lastBulkBody != `{"message_ids":["10","20"]}` {
		t.Fatalf("BulkDelete body = %s", lastBulkBody)
	}

	// 6. Crosspost.
	if _, err := c.ChannelMessageCrosspost(context.Background(), 0, msgID); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Crosspost(0) = %v", err)
	}
	if _, err := c.ChannelMessageCrosspost(context.Background(), badCh, msgID); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("Crosspost(404) = %v", err)
	}
	if m, err := c.ChannelMessageCrosspost(context.Background(), chID, msgID); err != nil || m == nil {
		t.Fatalf("Crosspost = %v, %v", m, err)
	}

	// 7. Pinned messages (Fluxer /messages/pins + pin + unpin).
	if _, err := c.ChannelMessagesPinned(context.Background(), 0, model.ListPinsParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Pinned(0) = %v", err)
	}
	if _, err := c.ChannelMessagesPinned(context.Background(), badCh, model.ListPinsParams{}); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("Pinned(404) = %v", err)
	}
	before := time.Date(2026, 12, 12, 22, 0, 0, 0, time.UTC)
	page, err := c.ChannelMessagesPinned(context.Background(), chID, model.ListPinsParams{
		Limit:     10,
		Before:    &before,
		WithSaved: model.Some(false),
	})
	if err != nil || !page.HasMore || len(page.Items) != 1 {
		t.Fatalf("Pinned = %+v, %v", page, err)
	}
	if err := c.ChannelMessagePin(context.Background(), 0, msgID); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Pin(0) = %v", err)
	}
	if err := c.ChannelMessagePin(context.Background(), chID, msgID); err != nil {
		t.Fatalf("Pin = %v", err)
	}
	if err := c.ChannelMessageUnpin(context.Background(), 0, msgID); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Unpin(0) = %v", err)
	}
	if err := c.ChannelMessageUnpin(context.Background(), chID, msgID); err != nil {
		t.Fatalf("Unpin = %v", err)
	}

	// 8. Typing indicator.
	if err := c.ChannelTyping(context.Background(), 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Typing(0) = %v", err)
	}
	if err := c.ChannelTyping(context.Background(), chID); err != nil {
		t.Fatalf("Typing = %v", err)
	}
}
