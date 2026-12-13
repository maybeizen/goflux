package model_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/maybeizen/goflux/model"
)

func TestUserJSONAndFlags(t *testing.T) {
	raw := `{
		"id": "1234567890123456789",
		"username": "goflux_bot",
		"discriminator": "0001",
		"global_name": "GoFlux Bot",
		"avatar": null,
		"bot": true,
		"system": false,
		"flags": 17,
		"verified": true
	}`

	var u model.User
	if err := json.Unmarshal([]byte(raw), &u); err != nil {
		t.Fatalf("unmarshal user: %v", err)
	}
	if u.ID.String() != "1234567890123456789" {
		t.Fatalf("ID = %q, want 1234567890123456789", u.ID.String())
	}
	if u.Username != "goflux_bot" || u.Discriminator != "0001" || !u.Bot || !u.Verified {
		t.Fatalf("unexpected user fields: %+v", u)
	}
	if u.GlobalName == nil || *u.GlobalName != "GoFlux Bot" {
		t.Fatalf("GlobalName = %v, want GoFlux Bot", u.GlobalName)
	}
	if u.Avatar != nil {
		t.Fatalf("Avatar = %v, want nil", u.Avatar)
	}
	if !u.Flags.Has(model.UserFlagStaff) || !u.Flags.Has(model.UserFlagFriendlyBot) {
		t.Fatalf("Flags = %d, expected Staff and FriendlyBot", u.Flags)
	}
	if u.Flags.Has(model.UserFlagPartner) {
		t.Fatalf("Flags = %d, did not expect Partner", u.Flags)
	}
}

func TestChannelJSONAndUnknownType(t *testing.T) {
	raw := `{
		"id": "222222222222222222",
		"type": 9999,
		"guild_id": "333333333333333333",
		"name": "general",
		"topic": null,
		"parent_id": "444444444444444444",
		"nsfw": false,
		"rate_limit_per_user": 5
	}`

	var ch model.Channel
	if err := json.Unmarshal([]byte(raw), &ch); err != nil {
		t.Fatalf("unmarshal channel: %v", err)
	}
	if ch.ID.String() != "222222222222222222" || ch.GuildID.String() != "333333333333333333" {
		t.Fatalf("unexpected channel IDs: %+v", ch)
	}
	// Unknown enum value must be preserved verbatim.
	if ch.Type != model.ChannelType(9999) {
		t.Fatalf("Type = %d, want 9999", ch.Type)
	}
	if ch.Name == nil || *ch.Name != "general" || ch.Topic != nil {
		t.Fatalf("unexpected name/topic: name=%v topic=%v", ch.Name, ch.Topic)
	}
	if ch.ParentID == nil || ch.ParentID.String() != "444444444444444444" {
		t.Fatalf("ParentID = %v, want 444444444444444444", ch.ParentID)
	}
}

func TestMessageJSONAndCreateMessageParams(t *testing.T) {
	raw := `{
		"id": "555555555555555555",
		"channel_id": "222222222222222222",
		"author": {
			"id": "1234567890123456789",
			"username": "goflux_bot",
			"discriminator": "0001",
			"global_name": null,
			"avatar": null,
			"bot": true,
			"flags": 0
		},
		"type": 0,
		"flags": 4100,
		"content": "hello fluxer",
		"timestamp": "2026-12-12T20:00:00Z",
		"edited_timestamp": null,
		"pinned": false,
		"mention_everyone": false,
		"tts": false,
		"mentions": [],
		"mention_roles": ["777777777777777777"],
		"nonce": "req-1"
	}`

	var msg model.Message
	if err := json.Unmarshal([]byte(raw), &msg); err != nil {
		t.Fatalf("unmarshal message: %v", err)
	}
	if msg.ID.String() != "555555555555555555" || msg.ChannelID.String() != "222222222222222222" {
		t.Fatalf("unexpected message IDs: %+v", msg)
	}
	if msg.Content != "hello fluxer" || msg.Type != model.MessageTypeDefault {
		t.Fatalf("unexpected message content/type: %+v", msg)
	}
	if !msg.Flags.Has(model.MessageFlagSuppressEmbeds) || !msg.Flags.Has(model.MessageFlagSuppressNotifications) {
		t.Fatalf("Flags = %d, expected SuppressEmbeds and SuppressNotifications", msg.Flags)
	}
	if msg.Flags.Has(model.MessageFlagCrossposted) {
		t.Fatalf("Flags = %d, did not expect Crossposted", msg.Flags)
	}
	if len(msg.MentionRoles) != 1 || msg.MentionRoles[0].String() != "777777777777777777" {
		t.Fatalf("MentionRoles = %v", msg.MentionRoles)
	}
	if msg.Nonce == nil || *msg.Nonce != "req-1" {
		t.Fatalf("Nonce = %v, want req-1", msg.Nonce)
	}

	// CreateMessageParams validation and omitzero JSON encoding.
	if err := (model.CreateMessageParams{}).Validate(); !errors.Is(err, model.ErrEmptyMessageContent) {
		t.Fatalf("Validate(empty) = %v, want ErrEmptyMessageContent", err)
	}

	pMin := model.CreateMessageParams{Content: "ping"}
	if err := pMin.Validate(); err != nil {
		t.Fatalf("Validate(minimal) = %v", err)
	}
	bMin, err := json.Marshal(pMin)
	if err != nil {
		t.Fatalf("marshal minimal params: %v", err)
	}
	if string(bMin) != `{"content":"ping"}` {
		t.Fatalf("minimal JSON = %s, want {\"content\":\"ping\"}", bMin)
	}

	pFull := model.CreateMessageParams{
		Content: "quiet",
		TTS:     model.Some(false),
		Flags:   model.Some(model.MessageFlagSuppressNotifications),
		Nonce:   model.Some("abc-123"),
	}
	bFull, err := json.Marshal(pFull)
	if err != nil {
		t.Fatalf("marshal full params: %v", err)
	}
	wantFull := `{"content":"quiet","tts":false,"flags":4096,"nonce":"abc-123"}`
	if string(bFull) != wantFull {
		t.Fatalf("full JSON = %s, want %s", bFull, wantFull)
	}
}
