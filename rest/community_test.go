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

func TestInvitesVanityEmojisAndStickers(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && r.URL.Path == "/v1/invites/flux123" && r.Header.Get("Authorization") != "" {
			t.Errorf("unauthenticated GET /invites leaked Authorization header")
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/invites":
			_, _ = w.Write([]byte(`[{"code":"flux123"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/999/invites":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/invites/flux123":
			_, _ = w.Write([]byte(`{"code":"flux123"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/invites/missing":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/invites/flux123":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/vanity-url":
			_, _ = w.Write([]byte(`{"code":"fluxer","uses":12}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/999/vanity-url":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/vanity-url":
			_, _ = w.Write([]byte(`{"code":"newcode"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/999/vanity-url":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/emojis":
			_, _ = w.Write([]byte(`[{"id":"500","name":"flux","animated":false}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/999/emojis":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/guilds/100/emojis":
			_, _ = w.Write([]byte(`{"id":"501","name":"party","animated":false}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/guilds/999/emojis":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/emojis/501":
			_, _ = w.Write([]byte(`{"id":"501","name":"party2","animated":false}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/emojis/999":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/emojis/501":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/emojis/501/metadata":
			_, _ = w.Write([]byte(`{"id":"501","guild_id":"100","name":"party2","animated":false,"allow_cloning":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/emojis/999/metadata":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/stickers":
			_, _ = w.Write([]byte(`[{"id":"600","name":"wave","description":"hi","tags":["wave"]}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/999/stickers":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/guilds/100/stickers":
			_, _ = w.Write([]byte(`{"id":"601","name":"cheer","description":"yay","tags":["cheer"]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/guilds/999/stickers":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/stickers/601":
			_, _ = w.Write([]byte(`{"id":"601","name":"cheer2","description":"yay","tags":["cheer"]}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/stickers/999":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/stickers/601":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/stickers/601/metadata":
			_, _ = w.Write([]byte(`{"id":"601","guild_id":"100","name":"cheer2","animated":false,"allow_cloning":false}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/stickers/999/metadata":
			w.WriteHeader(http.StatusNotFound)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := newAdminTestClient(t, srv)
	ctx := context.Background()

	// Invites & Vanity
	if _, err := c.GuildInvites(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildInvites(0) = %v", err)
	}
	if _, err := c.GuildInvites(ctx, 999); err == nil {
		t.Fatal("expected error for forbidden GuildInvites")
	}
	if invs, err := c.GuildInvites(ctx, 100); err != nil || len(invs) != 1 {
		t.Fatalf("GuildInvites = %+v, %v", invs, err)
	}
	if _, err := c.Invite(ctx, "../bad"); !errors.Is(err, rest.ErrInvalidInviteCode) {
		t.Fatalf("Invite(bad) = %v", err)
	}
	if _, err := c.Invite(ctx, "missing"); err == nil {
		t.Fatal("expected error for missing invite")
	}
	if inv, err := c.Invite(ctx, "flux123"); err != nil || inv.Code != "flux123" {
		t.Fatalf("Invite = %+v, %v", inv, err)
	}
	if err := c.InviteDelete(ctx, ""); !errors.Is(err, rest.ErrInvalidInviteCode) {
		t.Fatalf("InviteDelete(empty) = %v", err)
	}
	if err := c.InviteDelete(ctx, "flux123"); err != nil {
		t.Fatalf("InviteDelete = %v", err)
	}
	if _, err := c.GuildVanityURL(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildVanityURL(0) = %v", err)
	}
	if _, err := c.GuildVanityURL(ctx, 999); err == nil {
		t.Fatal("expected error for forbidden VanityURL")
	}
	if v, err := c.GuildVanityURL(ctx, 100); err != nil || v.Uses != 12 {
		t.Fatalf("GuildVanityURL = %+v, %v", v, err)
	}
	if _, err := c.GuildVanityURLEdit(ctx, 0, model.ModifyVanityURLParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildVanityURLEdit(0) = %v", err)
	}
	if _, err := c.GuildVanityURLEdit(ctx, 999, model.ModifyVanityURLParams{}); err == nil {
		t.Fatal("expected error for forbidden VanityURLEdit")
	}
	if v, err := c.GuildVanityURLEdit(ctx, 100, model.ModifyVanityURLParams{Code: model.NullableValue("newcode")}); err != nil || *v.Code != "newcode" {
		t.Fatalf("GuildVanityURLEdit = %+v, %v", v, err)
	}

	// Emojis
	if _, err := c.GuildEmojis(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildEmojis(0) = %v", err)
	}
	if _, err := c.GuildEmojis(ctx, 999); err == nil {
		t.Fatal("expected error for forbidden GuildEmojis")
	}
	if es, err := c.GuildEmojis(ctx, 100); err != nil || len(es) != 1 {
		t.Fatalf("GuildEmojis = %+v, %v", es, err)
	}
	if _, err := c.GuildEmojiCreate(ctx, 0, model.CreateGuildEmojiParams{Name: "a", Image: "b"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildEmojiCreate(0) = %v", err)
	}
	if _, err := c.GuildEmojiCreate(ctx, 100, model.CreateGuildEmojiParams{Name: "a"}); err == nil {
		t.Fatal("expected error for missing emoji image")
	}
	if _, err := c.GuildEmojiCreate(ctx, 999, model.CreateGuildEmojiParams{Name: "a", Image: "data:image/png;base64,AA=="}); err == nil {
		t.Fatal("expected error for forbidden emoji create")
	}
	if e, err := c.GuildEmojiCreate(ctx, 100, model.CreateGuildEmojiParams{Name: "party", Image: "data:image/png;base64,AA=="}); err != nil || e.ID != 501 {
		t.Fatalf("GuildEmojiCreate = %+v, %v", e, err)
	}
	if _, err := c.GuildEmojiEdit(ctx, 0, 501, model.ModifyGuildEmojiParams{Name: "x"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildEmojiEdit(0) = %v", err)
	}
	if _, err := c.GuildEmojiEdit(ctx, 100, 501, model.ModifyGuildEmojiParams{}); err == nil {
		t.Fatal("expected error for empty emoji rename")
	}
	if _, err := c.GuildEmojiEdit(ctx, 100, 999, model.ModifyGuildEmojiParams{Name: "x"}); err == nil {
		t.Fatal("expected error for 404 emoji edit")
	}
	if e, err := c.GuildEmojiEdit(ctx, 100, 501, model.ModifyGuildEmojiParams{Name: "party2"}); err != nil || e.Name != "party2" {
		t.Fatalf("GuildEmojiEdit = %+v, %v", e, err)
	}
	if err := c.GuildEmojiDelete(ctx, 0, 501, false); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildEmojiDelete(0) = %v", err)
	}
	if err := c.GuildEmojiDelete(ctx, 100, 501, true); err != nil {
		t.Fatalf("GuildEmojiDelete = %v", err)
	}
	if _, err := c.EmojiMetadata(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("EmojiMetadata(0) = %v", err)
	}
	if _, err := c.EmojiMetadata(ctx, 999); err == nil {
		t.Fatal("expected error for 404 EmojiMetadata")
	}
	if em, err := c.EmojiMetadata(ctx, 501); err != nil || !em.AllowCloning {
		t.Fatalf("EmojiMetadata = %+v, %v", em, err)
	}

	// Stickers
	if _, err := c.GuildStickers(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildStickers(0) = %v", err)
	}
	if _, err := c.GuildStickers(ctx, 999); err == nil {
		t.Fatal("expected error for forbidden GuildStickers")
	}
	if ss, err := c.GuildStickers(ctx, 100); err != nil || len(ss) != 1 {
		t.Fatalf("GuildStickers = %+v, %v", ss, err)
	}
	if _, err := c.GuildStickerCreate(ctx, 0, model.CreateGuildStickerParams{Name: "a", Image: "b"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildStickerCreate(0) = %v", err)
	}
	if _, err := c.GuildStickerCreate(ctx, 100, model.CreateGuildStickerParams{Name: "a"}); err == nil {
		t.Fatal("expected error for missing sticker image")
	}
	if _, err := c.GuildStickerCreate(ctx, 999, model.CreateGuildStickerParams{Name: "a", Image: "data:image/png;base64,AA=="}); err == nil {
		t.Fatal("expected error for forbidden sticker create")
	}
	if s, err := c.GuildStickerCreate(ctx, 100, model.CreateGuildStickerParams{Name: "cheer", Image: "data:image/png;base64,AA=="}); err != nil || s.ID != 601 {
		t.Fatalf("GuildStickerCreate = %+v, %v", s, err)
	}
	if _, err := c.GuildStickerEdit(ctx, 0, 601, model.ModifyGuildStickerParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildStickerEdit(0) = %v", err)
	}
	if _, err := c.GuildStickerEdit(ctx, 100, 999, model.ModifyGuildStickerParams{}); err == nil {
		t.Fatal("expected error for 404 sticker edit")
	}
	if s, err := c.GuildStickerEdit(ctx, 100, 601, model.ModifyGuildStickerParams{Name: model.Some("cheer2")}); err != nil || s.Name != "cheer2" {
		t.Fatalf("GuildStickerEdit = %+v, %v", s, err)
	}
	if err := c.GuildStickerDelete(ctx, 0, 601, false); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildStickerDelete(0) = %v", err)
	}
	if err := c.GuildStickerDelete(ctx, 100, 601, true); err != nil {
		t.Fatalf("GuildStickerDelete = %v", err)
	}
	if _, err := c.StickerMetadata(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("StickerMetadata(0) = %v", err)
	}
	if _, err := c.StickerMetadata(ctx, 999); err == nil {
		t.Fatal("expected error for 404 StickerMetadata")
	}
	if sm, err := c.StickerMetadata(ctx, 601); err != nil || sm.GuildID != 100 {
		t.Fatalf("StickerMetadata = %+v, %v", sm, err)
	}
}
