package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestWebhookModelAndRedaction(t *testing.T) {
	const secret = "wh-super-secret-token-xyz"
	w := Webhook{
		ID:        100,
		Type:      WebhookTypeIncoming,
		GuildID:   200,
		ChannelID: 300,
		Name:      "Deployments",
		Token:     secret,
	}
	if strings.Contains(w.String(), secret) || !strings.Contains(w.String(), "[REDACTED]") {
		t.Fatalf("Webhook.String() leaked or failed to redact token: %s", w.String())
	}
	if strings.Contains(fmt.Sprintf("%#v", w), secret) {
		t.Fatalf("Webhook.GoString() leaked token: %#v", w)
	}

	// Tokenless webhook formats cleanly without [REDACTED].
	wNoTok := Webhook{ID: 101, Type: WebhookTypeChannelFollower, Name: "Follower"}
	if strings.Contains(wNoTok.String(), "[REDACTED]") {
		t.Fatalf("unexpected [REDACTED] for empty token: %s", wNoTok.String())
	}

	// ExecuteWebhookParams excludes Wait and ThreadID from JSON body.
	exec := ExecuteWebhookParams{
		Wait:       true,
		ThreadID:   999,
		Content:    "Deployed!",
		Username:   NullableValue("CI Bot"),
		StickerIDs: []Snowflake{500},
	}
	raw, err := json.Marshal(exec)
	if err != nil {
		t.Fatalf("Marshal ExecuteWebhookParams: %v", err)
	}
	s := string(raw)
	if strings.Contains(s, "Wait") || strings.Contains(s, "ThreadID") || !strings.Contains(s, `"username":"CI Bot"`) || !strings.Contains(s, `"sticker_ids":["500"]`) {
		t.Fatalf("unexpected ExecuteWebhookParams JSON: %s", s)
	}
}

func TestGuildEmojiAndStickerModels(t *testing.T) {
	static := GuildEmoji{ID: 500, Name: "flux"}
	if got := static.Mention(); got != "<:flux:500>" {
		t.Fatalf("static Mention() = %q", got)
	}
	re := static.ReactionEmoji()
	if re.ID == nil || *re.ID != 500 || re.Name != "flux" || re.Animated {
		t.Fatalf("unexpected ReactionEmoji: %+v", re)
	}

	anim := GuildEmoji{ID: 501, Name: "spin", Animated: true}
	if got := anim.Mention(); got != "<a:spin:501>" {
		t.Fatalf("animated Mention() = %q", got)
	}

	// Sticker update distinguishes omitted vs explicit null description.
	sp := ModifyGuildStickerParams{
		Name:        Some("wave"),
		Description: Null[string](),
		Tags:        Some([]string{"hello"}),
	}
	raw, err := json.Marshal(sp)
	if err != nil {
		t.Fatalf("Marshal ModifyGuildStickerParams: %v", err)
	}
	s := string(raw)
	if !strings.Contains(s, `"name":"wave"`) || !strings.Contains(s, `"description":null`) || !strings.Contains(s, `"tags":["hello"]`) {
		t.Fatalf("unexpected ModifyGuildStickerParams JSON: %s", s)
	}
}
