package model_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/maybeizen/goflux/model"
)

func TestAttachmentFlagsAndCreateMessageValidate(t *testing.T) {
	flags := model.AttachmentFlagIsSpoiler | model.AttachmentFlagIsAnimated
	if !flags.Has(model.AttachmentFlagIsSpoiler) || !flags.Has(model.AttachmentFlagIsAnimated) {
		t.Fatalf("expected spoiler and animated flags: %d", flags)
	}
	if flags.Has(model.AttachmentFlagContainsExplicitMedia) {
		t.Fatalf("did not expect explicit media flag: %d", flags)
	}

	// Embed-only and attachment-only messages pass Validate.
	title := "Hello"
	if err := (model.CreateMessageParams{Embeds: []model.Embed{{Title: &title}}}).Validate(); err != nil {
		t.Fatalf("embed-only Validate error: %v", err)
	}
	if err := (model.CreateMessageParams{Attachments: []model.AttachmentMetadata{{ID: 0, Filename: "a.txt"}}}).Validate(); err != nil {
		t.Fatalf("attachment-only Validate error: %v", err)
	}
}

func TestPermissionsJSONAndBitflags(t *testing.T) {
	p := model.PermissionSendMessages | model.PermissionAttachFiles
	if !p.Has(model.PermissionSendMessages) || p.Has(model.PermissionAdministrator) {
		t.Fatalf("unexpected Permissions.Has for %d", p)
	}

	b, err := json.Marshal(p)
	if err != nil {
		t.Fatalf("MarshalJSON error: %v", err)
	}
	if string(b) != `"`+p.String()+`"` {
		t.Fatalf("MarshalJSON = %s, want quoted %q", b, p.String())
	}

	// Decode string, integer, and null.
	var decoded model.Permissions
	if err := json.Unmarshal(b, &decoded); err != nil || decoded != p {
		t.Fatalf("Unmarshal string = %d, %v; want %d", decoded, err, p)
	}
	if err := json.Unmarshal([]byte("16"), &decoded); err != nil || decoded != model.PermissionManageChannels {
		t.Fatalf("Unmarshal int = %d, %v; want %d", decoded, err, model.PermissionManageChannels)
	}
	if err := json.Unmarshal([]byte("null"), &decoded); err != nil || decoded != 0 {
		t.Fatalf("Unmarshal null = %d, %v; want 0", decoded, err)
	}

	// Invalid inputs.
	for _, bad := range []string{`"-1"`, `-5`, `"abc"`, `{}`, `"\u0000"`} {
		var dst model.Permissions
		if err := json.Unmarshal([]byte(bad), &dst); !errors.Is(err, model.ErrInvalidPermissions) {
			t.Fatalf("Unmarshal(%s) err = %v, want ErrInvalidPermissions", bad, err)
		}
	}
	// Invalid JSON string syntax inside UnmarshalJSON.
	var dst model.Permissions
	if err := dst.UnmarshalJSON([]byte(`"unterminated`)); !errors.Is(err, model.ErrInvalidPermissions) {
		t.Fatalf("UnmarshalJSON(unterminated) err = %v, want ErrInvalidPermissions", err)
	}
}

func TestReactionEmojiAPIName(t *testing.T) {
	id := model.Snowflake(123456789)
	cases := []struct {
		name    string
		emoji   model.ReactionEmoji
		want    string
		wantErr error
	}{
		{name: "unicode", emoji: model.ReactionEmoji{Name: "👍"}, want: "👍"},
		{name: "custom name+id", emoji: model.ReactionEmoji{ID: &id, Name: "party"}, want: "party:123456789"},
		{name: "custom id only", emoji: model.ReactionEmoji{ID: &id}, want: "123456789"},
		{name: "empty", emoji: model.ReactionEmoji{}, wantErr: model.ErrInvalidEmoji},
		{name: "dot traversal", emoji: model.ReactionEmoji{Name: "."}, wantErr: model.ErrInvalidEmoji},
		{name: "dotdot traversal", emoji: model.ReactionEmoji{Name: ".."}, wantErr: model.ErrInvalidEmoji},
		{name: "slash in unicode", emoji: model.ReactionEmoji{Name: "../x"}, wantErr: model.ErrInvalidEmoji},
		{name: "space in custom", emoji: model.ReactionEmoji{ID: &id, Name: "bad name"}, wantErr: model.ErrInvalidEmoji},
		{name: "control char", emoji: model.ReactionEmoji{Name: "a\x7fb"}, wantErr: model.ErrInvalidEmoji},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.emoji.APIName()
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("APIName() = %q, %v; want %q, nil", got, err, tc.want)
			}
		})
	}
}

func FuzzPermissions(f *testing.F) {
	f.Add(`"0"`)
	f.Add(`"18446744073709551615"`)
	f.Add(`16`)
	f.Add(`null`)
	f.Add(`"-1"`)
	f.Fuzz(func(t *testing.T, input string) {
		var p model.Permissions
		if err := json.Unmarshal([]byte(input), &p); err != nil {
			return
		}
		b, err := json.Marshal(p)
		if err != nil {
			t.Fatalf("Marshal(%d): %v", p, err)
		}
		var roundTrip model.Permissions
		if err := json.Unmarshal(b, &roundTrip); err != nil || roundTrip != p {
			t.Fatalf("round-trip mismatch: got %d (%v), want %d", roundTrip, err, p)
		}
	})
}

func FuzzReactionEmoji(f *testing.F) {
	f.Add("👍")
	f.Add("party")
	f.Add("../admin")
	f.Add("a?b#c")
	f.Fuzz(func(t *testing.T, name string) {
		api, err := (model.ReactionEmoji{Name: name}).APIName()
		if err != nil {
			return
		}
		if api == "" {
			t.Fatal("APIName returned empty string without error")
		}
	})
}
