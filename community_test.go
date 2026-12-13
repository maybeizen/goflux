package goflux_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/maybeizen/goflux"
	"github.com/maybeizen/goflux/model"
)

func TestClientCommunityConvenienceMethods(t *testing.T) {
	ctx := context.Background()

	unopened, err := goflux.New("tok", goflux.WithInstanceURL("https://chat.example.com"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	checkNC := func(name string, err error) {
		t.Helper()
		if !errors.Is(err, goflux.ErrRESTNotConfigured) {
			t.Fatalf("%s = %v, want ErrRESTNotConfigured", name, err)
		}
	}
	_, err = unopened.ChannelWebhooks(ctx, 1)
	checkNC("ChannelWebhooks", err)
	_, err = unopened.WebhookCreate(ctx, 1, model.CreateWebhookParams{Name: "h"})
	checkNC("WebhookCreate", err)
	_, err = unopened.GuildWebhooks(ctx, 1)
	checkNC("GuildWebhooks", err)
	_, err = unopened.Webhook(ctx, 1)
	checkNC("Webhook", err)
	_, err = unopened.WebhookEdit(ctx, 1, model.ModifyWebhookParams{})
	checkNC("WebhookEdit", err)
	checkNC("WebhookDelete", unopened.WebhookDelete(ctx, 1))
	_, err = unopened.ChannelInvites(ctx, 1)
	checkNC("ChannelInvites", err)
	_, err = unopened.ChannelInviteCreate(ctx, 1, model.CreateInviteParams{})
	checkNC("ChannelInviteCreate", err)
	_, err = unopened.GuildInvites(ctx, 1)
	checkNC("GuildInvites", err)
	_, err = unopened.Invite(ctx, "abc")
	checkNC("Invite", err)
	checkNC("InviteDelete", unopened.InviteDelete(ctx, "abc"))
	_, err = unopened.GuildEmojis(ctx, 1)
	checkNC("GuildEmojis", err)
	_, err = unopened.GuildEmojiCreate(ctx, 1, model.CreateGuildEmojiParams{Name: "a", Image: "b"})
	checkNC("GuildEmojiCreate", err)
	_, err = unopened.GuildEmojiEdit(ctx, 1, 2, model.ModifyGuildEmojiParams{Name: "a"})
	checkNC("GuildEmojiEdit", err)
	checkNC("GuildEmojiDelete", unopened.GuildEmojiDelete(ctx, 1, 2, false))
	_, err = unopened.GuildStickers(ctx, 1)
	checkNC("GuildStickers", err)
	_, err = unopened.GuildStickerCreate(ctx, 1, model.CreateGuildStickerParams{Name: "a", Image: "b"})
	checkNC("GuildStickerCreate", err)
	_, err = unopened.GuildStickerEdit(ctx, 1, 2, model.ModifyGuildStickerParams{})
	checkNC("GuildStickerEdit", err)
	checkNC("GuildStickerDelete", unopened.GuildStickerDelete(ctx, 1, 2, false))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/10/webhooks":
			_, _ = w.Write([]byte(`[{"id":"50","name":"Hook"}]`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/10/webhooks":
			_, _ = w.Write([]byte(`{"id":"50","name":"Hook"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/webhooks":
			_, _ = w.Write([]byte(`[{"id":"50","name":"Hook"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/webhooks/50":
			_, _ = w.Write([]byte(`{"id":"50","name":"Hook"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/webhooks/50":
			_, _ = w.Write([]byte(`{"id":"50","name":"Hook2"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/webhooks/50":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/10/invites":
			_, _ = w.Write([]byte(`[{"code":"abc"}]`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/10/invites":
			_, _ = w.Write([]byte(`{"code":"abc"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/invites":
			_, _ = w.Write([]byte(`[{"code":"abc"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/invites/abc":
			_, _ = w.Write([]byte(`{"code":"abc"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/invites/abc":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/emojis":
			_, _ = w.Write([]byte(`[{"id":"500","name":"flux"}]`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/guilds/100/emojis":
			_, _ = w.Write([]byte(`{"id":"501","name":"party"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/emojis/501":
			_, _ = w.Write([]byte(`{"id":"501","name":"party2"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/emojis/501":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/stickers":
			_, _ = w.Write([]byte(`[{"id":"600","name":"wave"}]`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/guilds/100/stickers":
			_, _ = w.Write([]byte(`{"id":"601","name":"cheer"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/stickers/601":
			_, _ = w.Write([]byte(`{"id":"601","name":"cheer2"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/stickers/601":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := goflux.New("tok",
		goflux.WithAPIBaseURL(srv.URL+"/v1"),
		goflux.WithAllowInsecure(true),
		goflux.WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if ws, err := c.ChannelWebhooks(ctx, 10); err != nil || len(ws) != 1 {
		t.Fatalf("ChannelWebhooks: %v %+v", err, ws)
	}
	if w, err := c.WebhookCreate(ctx, 10, model.CreateWebhookParams{Name: "Hook"}); err != nil || w.ID != 50 {
		t.Fatalf("WebhookCreate: %v %+v", err, w)
	}
	if ws, err := c.GuildWebhooks(ctx, 100); err != nil || len(ws) != 1 {
		t.Fatalf("GuildWebhooks: %v %+v", err, ws)
	}
	if w, err := c.Webhook(ctx, 50); err != nil || w.ID != 50 {
		t.Fatalf("Webhook: %v %+v", err, w)
	}
	if w, err := c.WebhookEdit(ctx, 50, model.ModifyWebhookParams{Name: model.Some("Hook2")}); err != nil || w.Name != "Hook2" {
		t.Fatalf("WebhookEdit: %v %+v", err, w)
	}
	if err := c.WebhookDelete(ctx, 50); err != nil {
		t.Fatalf("WebhookDelete: %v", err)
	}
	if invs, err := c.ChannelInvites(ctx, 10); err != nil || len(invs) != 1 {
		t.Fatalf("ChannelInvites: %v %+v", err, invs)
	}
	if inv, err := c.ChannelInviteCreate(ctx, 10, model.CreateInviteParams{}); err != nil || inv.Code != "abc" {
		t.Fatalf("ChannelInviteCreate: %v %+v", err, inv)
	}
	if invs, err := c.GuildInvites(ctx, 100); err != nil || len(invs) != 1 {
		t.Fatalf("GuildInvites: %v %+v", err, invs)
	}
	if inv, err := c.Invite(ctx, "abc"); err != nil || inv.Code != "abc" {
		t.Fatalf("Invite: %v %+v", err, inv)
	}
	if err := c.InviteDelete(ctx, "abc"); err != nil {
		t.Fatalf("InviteDelete: %v", err)
	}
	if es, err := c.GuildEmojis(ctx, 100); err != nil || len(es) != 1 {
		t.Fatalf("GuildEmojis: %v %+v", err, es)
	}
	if e, err := c.GuildEmojiCreate(ctx, 100, model.CreateGuildEmojiParams{Name: "party", Image: "data:image/png;base64,AA=="}); err != nil || e.ID != 501 {
		t.Fatalf("GuildEmojiCreate: %v %+v", err, e)
	}
	if e, err := c.GuildEmojiEdit(ctx, 100, 501, model.ModifyGuildEmojiParams{Name: "party2"}); err != nil || e.Name != "party2" {
		t.Fatalf("GuildEmojiEdit: %v %+v", err, e)
	}
	if err := c.GuildEmojiDelete(ctx, 100, 501, false); err != nil {
		t.Fatalf("GuildEmojiDelete: %v", err)
	}
	if ss, err := c.GuildStickers(ctx, 100); err != nil || len(ss) != 1 {
		t.Fatalf("GuildStickers: %v %+v", err, ss)
	}
	if s, err := c.GuildStickerCreate(ctx, 100, model.CreateGuildStickerParams{Name: "cheer", Image: "data:image/png;base64,AA=="}); err != nil || s.ID != 601 {
		t.Fatalf("GuildStickerCreate: %v %+v", err, s)
	}
	if s, err := c.GuildStickerEdit(ctx, 100, 601, model.ModifyGuildStickerParams{Name: model.Some("cheer2")}); err != nil || s.Name != "cheer2" {
		t.Fatalf("GuildStickerEdit: %v %+v", err, s)
	}
	if err := c.GuildStickerDelete(ctx, 100, 601, false); err != nil {
		t.Fatalf("GuildStickerDelete: %v", err)
	}
}
