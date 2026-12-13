package events

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/maybeizen/goflux/model"
)

func TestAllEventMetadata(t *testing.T) {
	gatewayEvents := []struct {
		ev   Event
		name string
	}{
		{&Ready{}, "READY"},
		{&Resumed{}, "RESUMED"},
		{&MessageCreate{}, "MESSAGE_CREATE"},
		{&MessageUpdate{}, "MESSAGE_UPDATE"},
		{&MessageDelete{}, "MESSAGE_DELETE"},
		{&MessageDeleteBulk{}, "MESSAGE_DELETE_BULK"},
		{&ChannelCreate{}, "CHANNEL_CREATE"},
		{&ChannelUpdate{}, "CHANNEL_UPDATE"},
		{&ChannelDelete{}, "CHANNEL_DELETE"},
		{&ChannelPinsUpdate{}, "CHANNEL_PINS_UPDATE"},
		{&GuildCreate{}, "GUILD_CREATE"},
		{&GuildUpdate{}, "GUILD_UPDATE"},
		{&GuildDelete{}, "GUILD_DELETE"},
		{&GuildBanAdd{}, "GUILD_BAN_ADD"},
		{&GuildBanRemove{}, "GUILD_BAN_REMOVE"},
		{&GuildMemberAdd{}, "GUILD_MEMBER_ADD"},
		{&GuildMemberUpdate{}, "GUILD_MEMBER_UPDATE"},
		{&GuildMemberRemove{}, "GUILD_MEMBER_REMOVE"},
		{&GuildRoleCreate{}, "GUILD_ROLE_CREATE"},
		{&GuildRoleUpdate{}, "GUILD_ROLE_UPDATE"},
		{&GuildRoleDelete{}, "GUILD_ROLE_DELETE"},
		{&MessageReactionAdd{}, "MESSAGE_REACTION_ADD"},
		{&MessageReactionRemove{}, "MESSAGE_REACTION_REMOVE"},
		{&MessageReactionRemoveAll{}, "MESSAGE_REACTION_REMOVE_ALL"},
		{&MessageReactionRemoveEmoji{}, "MESSAGE_REACTION_REMOVE_EMOJI"},
		{&UserUpdate{}, "USER_UPDATE"},
		{&PresenceUpdate{}, "PRESENCE_UPDATE"},
		{&TypingStart{}, "TYPING_START"},
		{&WebhooksUpdate{}, "WEBHOOKS_UPDATE"},
		{&InviteCreate{}, "INVITE_CREATE"},
		{&InviteDelete{}, "INVITE_DELETE"},
		{&GuildEmojisUpdate{}, "GUILD_EMOJIS_UPDATE"},
		{&GuildStickersUpdate{}, "GUILD_STICKERS_UPDATE"},
		{&ThreadCreate{}, "THREAD_CREATE"},
		{&ThreadUpdate{}, "THREAD_UPDATE"},
		{&ThreadDelete{}, "THREAD_DELETE"},
		{&ThreadListSync{}, "THREAD_LIST_SYNC"},
		{&ThreadMemberUpdate{}, "THREAD_MEMBER_UPDATE"},
		{&ThreadMembersUpdate{}, "THREAD_MEMBERS_UPDATE"},
		{&RawEvent{Type: "CUSTOM"}, "CUSTOM"},
	}

	for _, tc := range gatewayEvents {
		if got := tc.ev.EventType(); got != tc.name {
			t.Errorf("%T.EventType() = %q, want %q", tc.ev, got, tc.name)
		}
		if tc.ev.IsLocal() {
			t.Errorf("%T.IsLocal() = true, want false", tc.ev)
		}
	}

	localEvents := []struct {
		ev   Event
		name string
	}{
		{&Connected{}, "LOCAL_CONNECTED"},
		{&Disconnected{}, "LOCAL_DISCONNECTED"},
		{&Reconnecting{}, "LOCAL_RECONNECTING"},
		{&SessionInvalidated{}, "LOCAL_SESSION_INVALIDATED"},
		{&ClientClosed{}, "LOCAL_CLIENT_CLOSED"},
		{&TerminalError{}, "LOCAL_TERMINAL_ERROR"},
	}

	for _, tc := range localEvents {
		if got := tc.ev.EventType(); got != tc.name {
			t.Errorf("%T.EventType() = %q, want %q", tc.ev, got, tc.name)
		}
		if !tc.ev.IsLocal() {
			t.Errorf("%T.IsLocal() = false, want true", tc.ev)
		}
	}
}

func TestRegistryDecodeKnownEvents(t *testing.T) {
	reg := NewRegistry()
	seq := int64(42)

	cases := []struct {
		name  string
		data  string
		check func(t *testing.T, ev Event)
	}{
		{
			name: "READY",
			data: `{"v":1,"user":{"id":"100","username":"fluxbot","bot":true},"session_id":"sess-1","resume_gateway_url":"wss://gateway.fluxer.com","shard":[0,1]}`,
			check: func(t *testing.T, ev Event) {
				r, ok := ev.(*Ready)
				if !ok || r.User.ID != 100 || r.SessionID != "sess-1" || r.Shard == nil || r.Shard[1] != 1 {
					t.Fatalf("unexpected Ready: %+v", ev)
				}
			},
		},
		{
			name: "RESUMED",
			data: `{}`,
			check: func(t *testing.T, ev Event) {
				if _, ok := ev.(*Resumed); !ok {
					t.Fatalf("expected *Resumed, got %T", ev)
				}
			},
		},
		{
			name: "MESSAGE_CREATE",
			data: `{"id":"200","channel_id":"300","guild_id":"400","content":"!ping","author":{"id":"101","username":"alice"}}`,
			check: func(t *testing.T, ev Event) {
				m, ok := ev.(*MessageCreate)
				if !ok || m.ID != 200 || m.ChannelID != 300 || m.Content != "!ping" || m.GuildID == nil || *m.GuildID != 400 {
					t.Fatalf("unexpected MessageCreate: %+v", ev)
				}
			},
		},
		{
			name: "MESSAGE_UPDATE",
			data: `{"id":"200","channel_id":"300","content":"edited","edited_timestamp":null}`,
			check: func(t *testing.T, ev Event) {
				m, ok := ev.(*MessageUpdate)
				if !ok {
					t.Fatalf("unexpected type: %T", ev)
				}
				content, ok := m.Content.Value()
				if !ok || content != "edited" {
					t.Fatalf("unexpected MessageUpdate content: %+v", m.Content)
				}
				if !m.EditedTimestamp.IsSet() || !m.EditedTimestamp.IsNull() {
					t.Fatalf("expected explicit null edited_timestamp: %+v", m.EditedTimestamp)
				}
				if m.Pinned.IsSet() {
					t.Fatalf("expected omitted pinned field to have IsSet=false")
				}
			},
		},
		{
			name: "MESSAGE_DELETE",
			data: `{"id":"200","channel_id":"300"}`,
			check: func(t *testing.T, ev Event) {
				m, ok := ev.(*MessageDelete)
				if !ok || m.ID != 200 || m.ChannelID != 300 {
					t.Fatalf("unexpected MessageDelete: %+v", ev)
				}
			},
		},
		{
			name: "MESSAGE_DELETE_BULK",
			data: `{"ids":["200","201"],"channel_id":"300"}`,
			check: func(t *testing.T, ev Event) {
				m, ok := ev.(*MessageDeleteBulk)
				if !ok || len(m.IDs) != 2 || m.IDs[1] != 201 {
					t.Fatalf("unexpected MessageDeleteBulk: %+v", ev)
				}
			},
		},
		{
			name: "CHANNEL_CREATE",
			data: `{"id":"300","type":0,"name":"general"}`,
			check: func(t *testing.T, ev Event) {
				c, ok := ev.(*ChannelCreate)
				if !ok || c.ID != 300 || c.Name == nil || *c.Name != "general" {
					t.Fatalf("unexpected ChannelCreate: %+v", ev)
				}
			},
		},
		{
			name: "CHANNEL_UPDATE",
			data: `{"id":"300","type":0,"name":"renamed"}`,
			check: func(t *testing.T, ev Event) {
				c, ok := ev.(*ChannelUpdate)
				if !ok || c.ID != 300 {
					t.Fatalf("unexpected ChannelUpdate: %+v", ev)
				}
			},
		},
		{
			name: "CHANNEL_DELETE",
			data: `{"id":"300","type":0}`,
			check: func(t *testing.T, ev Event) {
				c, ok := ev.(*ChannelDelete)
				if !ok || c.ID != 300 {
					t.Fatalf("unexpected ChannelDelete: %+v", ev)
				}
			},
		},
		{
			name: "CHANNEL_PINS_UPDATE",
			data: `{"channel_id":"300","guild_id":"400"}`,
			check: func(t *testing.T, ev Event) {
				c, ok := ev.(*ChannelPinsUpdate)
				if !ok || c.ChannelID != 300 {
					t.Fatalf("unexpected ChannelPinsUpdate: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_CREATE",
			data: `{"id":"400","member_count":5,"online_count":3,"unavailable":true,"roles":[{"id":"500","name":"Admin"}],"channels":[{"id":"300","type":0}],"properties":{"id":"999","name":"Fluxer Guild","owner_id":"101"}}`,
			check: func(t *testing.T, ev Event) {
				g, ok := ev.(*GuildCreate)
				if !ok || g.ID != 400 || g.Name != "Fluxer Guild" || g.OwnerID != 101 || len(g.Roles) != 1 || len(g.Channels) != 1 || g.MemberCount == nil || *g.MemberCount != 5 || g.OnlineCount == nil || *g.OnlineCount != 3 || !g.Unavailable {
					t.Fatalf("unexpected GuildCreate: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_UPDATE",
			data: `{"id":"400","name":"Updated Guild"}`,
			check: func(t *testing.T, ev Event) {
				g, ok := ev.(*GuildUpdate)
				if !ok || g.ID != 400 || g.Name != "Updated Guild" {
					t.Fatalf("unexpected GuildUpdate: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_DELETE",
			data: `{"id":"400","unavailable":true}`,
			check: func(t *testing.T, ev Event) {
				g, ok := ev.(*GuildDelete)
				if !ok || g.ID != 400 || !g.Unavailable {
					t.Fatalf("unexpected GuildDelete: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_BAN_ADD",
			data: `{"guild_id":"400","user":{"id":"101","username":"bad"}}`,
			check: func(t *testing.T, ev Event) {
				b, ok := ev.(*GuildBanAdd)
				if !ok || b.GuildID != 400 || b.User.ID != 101 {
					t.Fatalf("unexpected GuildBanAdd: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_BAN_REMOVE",
			data: `{"guild_id":"400","user":{"id":"101","username":"bad"}}`,
			check: func(t *testing.T, ev Event) {
				b, ok := ev.(*GuildBanRemove)
				if !ok || b.GuildID != 400 || b.User.ID != 101 {
					t.Fatalf("unexpected GuildBanRemove: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_MEMBER_ADD",
			data: `{"guild_id":"400","user":{"id":"101","username":"alice"},"roles":["500"]}`,
			check: func(t *testing.T, ev Event) {
				m, ok := ev.(*GuildMemberAdd)
				if !ok || m.GuildID != 400 || m.User == nil || m.User.ID != 101 {
					t.Fatalf("unexpected GuildMemberAdd: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_MEMBER_UPDATE",
			data: `{"guild_id":"400","user":{"id":"101","username":"alice"}}`,
			check: func(t *testing.T, ev Event) {
				m, ok := ev.(*GuildMemberUpdate)
				if !ok || m.GuildID != 400 {
					t.Fatalf("unexpected GuildMemberUpdate: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_MEMBER_REMOVE",
			data: `{"guild_id":"400","user":{"id":"101","username":"alice"}}`,
			check: func(t *testing.T, ev Event) {
				m, ok := ev.(*GuildMemberRemove)
				if !ok || m.GuildID != 400 || m.User.ID != 101 {
					t.Fatalf("unexpected GuildMemberRemove: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_ROLE_CREATE",
			data: `{"guild_id":"400","role":{"id":"500","name":"Mod"}}`,
			check: func(t *testing.T, ev Event) {
				r, ok := ev.(*GuildRoleCreate)
				if !ok || r.GuildID != 400 || r.Role.ID != 500 {
					t.Fatalf("unexpected GuildRoleCreate: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_ROLE_UPDATE",
			data: `{"guild_id":"400","role":{"id":"500","name":"Mod2"}}`,
			check: func(t *testing.T, ev Event) {
				r, ok := ev.(*GuildRoleUpdate)
				if !ok || r.Role.Name != "Mod2" {
					t.Fatalf("unexpected GuildRoleUpdate: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_ROLE_DELETE",
			data: `{"guild_id":"400","role_id":"500"}`,
			check: func(t *testing.T, ev Event) {
				r, ok := ev.(*GuildRoleDelete)
				if !ok || r.RoleID != 500 {
					t.Fatalf("unexpected GuildRoleDelete: %+v", ev)
				}
			},
		},
		{
			name: "MESSAGE_REACTION_ADD",
			data: `{"user_id":"101","channel_id":"300","message_id":"200","emoji":{"name":"👍"}}`,
			check: func(t *testing.T, ev Event) {
				r, ok := ev.(*MessageReactionAdd)
				if !ok || r.UserID != 101 || r.Emoji.Name != "👍" {
					t.Fatalf("unexpected MessageReactionAdd: %+v", ev)
				}
			},
		},
		{
			name: "MESSAGE_REACTION_REMOVE",
			data: `{"user_id":"101","channel_id":"300","message_id":"200","emoji":{"name":"👍"}}`,
			check: func(t *testing.T, ev Event) {
				r, ok := ev.(*MessageReactionRemove)
				if !ok || r.MessageID != 200 {
					t.Fatalf("unexpected MessageReactionRemove: %+v", ev)
				}
			},
		},
		{
			name: "MESSAGE_REACTION_REMOVE_ALL",
			data: `{"channel_id":"300","message_id":"200"}`,
			check: func(t *testing.T, ev Event) {
				r, ok := ev.(*MessageReactionRemoveAll)
				if !ok || r.MessageID != 200 {
					t.Fatalf("unexpected MessageReactionRemoveAll: %+v", ev)
				}
			},
		},
		{
			name: "MESSAGE_REACTION_REMOVE_EMOJI",
			data: `{"channel_id":"300","message_id":"200","emoji":{"id":"600","name":"flux"}}`,
			check: func(t *testing.T, ev Event) {
				r, ok := ev.(*MessageReactionRemoveEmoji)
				if !ok || r.Emoji.ID == nil || *r.Emoji.ID != 600 {
					t.Fatalf("unexpected MessageReactionRemoveEmoji: %+v", ev)
				}
			},
		},
		{
			name: "USER_UPDATE",
			data: `{"id":"100","username":"fluxbot2"}`,
			check: func(t *testing.T, ev Event) {
				u, ok := ev.(*UserUpdate)
				if !ok || u.ID != 100 || u.Username != "fluxbot2" {
					t.Fatalf("unexpected UserUpdate: %+v", ev)
				}
			},
		},
		{
			name: "PRESENCE_UPDATE",
			data: `{"user":{"id":"101","username":"alice"},"status":"online"}`,
			check: func(t *testing.T, ev Event) {
				p, ok := ev.(*PresenceUpdate)
				if !ok || p.Status != "online" {
					t.Fatalf("unexpected PresenceUpdate: %+v", ev)
				}
			},
		},
		{
			name: "TYPING_START",
			data: `{"channel_id":"300","user_id":"101","timestamp":1700000000}`,
			check: func(t *testing.T, ev Event) {
				tp, ok := ev.(*TypingStart)
				if !ok || tp.ChannelID != 300 || tp.UserID != 101 || tp.Timestamp != 1700000000 {
					t.Fatalf("unexpected TypingStart: %+v", ev)
				}
			},
		},
		{
			name: "WEBHOOKS_UPDATE",
			data: `{"guild_id":"400","channel_id":"300"}`,
			check: func(t *testing.T, ev Event) {
				w, ok := ev.(*WebhooksUpdate)
				if !ok || w.GuildID != 400 || w.ChannelID != 300 {
					t.Fatalf("unexpected WebhooksUpdate: %+v", ev)
				}
			},
		},
		{
			name: "INVITE_CREATE",
			data: `{"channel_id":"300","guild_id":"400","code":"abc123","max_uses":5}`,
			check: func(t *testing.T, ev Event) {
				inv, ok := ev.(*InviteCreate)
				if !ok || inv.Code != "abc123" || inv.MaxUses != 5 {
					t.Fatalf("unexpected InviteCreate: %+v", ev)
				}
			},
		},
		{
			name: "INVITE_DELETE",
			data: `{"channel_id":"300","guild_id":"400","code":"abc123"}`,
			check: func(t *testing.T, ev Event) {
				inv, ok := ev.(*InviteDelete)
				if !ok || inv.Code != "abc123" {
					t.Fatalf("unexpected InviteDelete: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_EMOJIS_UPDATE",
			data: `{"guild_id":"400","emojis":[{"id":"500","name":"flux"}]}`,
			check: func(t *testing.T, ev Event) {
				eu, ok := ev.(*GuildEmojisUpdate)
				if !ok || eu.GuildID != 400 || len(eu.Emojis) != 1 {
					t.Fatalf("unexpected GuildEmojisUpdate: %+v", ev)
				}
			},
		},
		{
			name: "GUILD_STICKERS_UPDATE",
			data: `{"guild_id":"400","stickers":[{"id":"600","name":"wave"}]}`,
			check: func(t *testing.T, ev Event) {
				su, ok := ev.(*GuildStickersUpdate)
				if !ok || su.GuildID != 400 || len(su.Stickers) != 1 {
					t.Fatalf("unexpected GuildStickersUpdate: %+v", ev)
				}
			},
		},
		{
			name: "THREAD_CREATE",
			data: `{"id":"700","type":11,"name":"thread","newly_created":true}`,
			check: func(t *testing.T, ev Event) {
				tc, ok := ev.(*ThreadCreate)
				if !ok || tc.ID != 700 || !tc.NewlyCreated {
					t.Fatalf("unexpected ThreadCreate: %+v", ev)
				}
			},
		},
		{
			name: "THREAD_UPDATE",
			data: `{"id":"700","type":11,"name":"thread2"}`,
			check: func(t *testing.T, ev Event) {
				tu, ok := ev.(*ThreadUpdate)
				if !ok || tu.ID != 700 {
					t.Fatalf("unexpected ThreadUpdate: %+v", ev)
				}
			},
		},
		{
			name: "THREAD_DELETE",
			data: `{"id":"700","guild_id":"400","parent_id":"300","type":11}`,
			check: func(t *testing.T, ev Event) {
				td, ok := ev.(*ThreadDelete)
				if !ok || td.ID != 700 || td.GuildID != 400 {
					t.Fatalf("unexpected ThreadDelete: %+v", ev)
				}
			},
		},
		{
			name: "THREAD_LIST_SYNC",
			data: `{"guild_id":"400","threads":[{"id":"700","type":11}],"members":[]}`,
			check: func(t *testing.T, ev Event) {
				ts, ok := ev.(*ThreadListSync)
				if !ok || ts.GuildID != 400 || len(ts.Threads) != 1 {
					t.Fatalf("unexpected ThreadListSync: %+v", ev)
				}
			},
		},
		{
			name: "THREAD_MEMBER_UPDATE",
			data: `{"id":"700","user_id":"101","guild_id":"400","flags":0}`,
			check: func(t *testing.T, ev Event) {
				tm, ok := ev.(*ThreadMemberUpdate)
				if !ok || tm.ID != 700 || tm.GuildID != 400 {
					t.Fatalf("unexpected ThreadMemberUpdate: %+v", ev)
				}
			},
		},
		{
			name: "THREAD_MEMBERS_UPDATE",
			data: `{"id":"700","guild_id":"400","member_count":2,"removed_member_ids":["102"]}`,
			check: func(t *testing.T, ev Event) {
				tm, ok := ev.(*ThreadMembersUpdate)
				if !ok || tm.ID != 700 || tm.MemberCount != 2 {
					t.Fatalf("unexpected ThreadMembersUpdate: %+v", ev)
				}
			},
		},
	}

	if got := len(reg.KnownEvents()); got != len(cases) {
		t.Fatalf("KnownEvents() count = %d, want %d", got, len(cases))
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !reg.Has(tc.name) {
				t.Fatalf("registry missing %q", tc.name)
			}
			ev, raw, err := reg.Decode(tc.name, json.RawMessage(tc.data), &seq, "sess-1", 7)
			if err != nil {
				t.Fatalf("Decode(%q) error = %v", tc.name, err)
			}
			if raw == nil || raw.Unknown || raw.Seq == nil || *raw.Seq != 42 || raw.SessionID != "sess-1" || raw.Generation != 7 {
				t.Fatalf("unexpected raw snapshot: %+v", raw)
			}
			tc.check(t, ev)
		})
	}
}

func TestRegistryUnknownMalformedAndCustom(t *testing.T) {
	reg := NewRegistry()

	// Unknown event returns RawEvent with Unknown=true and nil error.
	ev, raw, err := reg.Decode("FUTURE_FLUXER_EVENT", json.RawMessage(`{"x":1}`), nil, "s", 1)
	if err != nil {
		t.Fatalf("unknown event returned error: %v", err)
	}
	if !raw.Unknown || ev != raw {
		t.Fatalf("expected unknown RawEvent, got ev=%T raw=%+v", ev, raw)
	}

	// Null / empty data for known event succeeds with zero-value struct.
	ev, raw, err = reg.Decode("RESUMED", json.RawMessage(`null`), nil, "s", 1)
	if err != nil || raw.Unknown {
		t.Fatalf("RESUMED null decode failed: err=%v raw=%+v", err, raw)
	}
	if _, ok := ev.(*Resumed); !ok {
		t.Fatalf("expected *Resumed, got %T", ev)
	}

	// Malformed payload returns *DecodeError matching ErrDecodeEvent while preserving raw.
	ev, raw, err = reg.Decode("MESSAGE_CREATE", json.RawMessage(`{invalid`), nil, "s", 1)
	if ev != nil {
		t.Fatalf("expected nil event on decode error, got %T", ev)
	}
	if raw == nil || string(raw.Data) != `{invalid` {
		t.Fatalf("expected raw payload preserved, got %+v", raw)
	}
	if !errors.Is(err, ErrDecodeEvent) {
		t.Fatalf("expected ErrDecodeEvent, got %v", err)
	}
	var decErr *DecodeError
	if !errors.As(err, &decErr) || decErr.Unwrap() == nil || decErr.Error() == "" {
		t.Fatalf("unexpected DecodeError: %v", err)
	}

	// Malformed GuildCreate triggers custom UnmarshalJSON error branch.
	_, _, err = reg.Decode("GUILD_CREATE", json.RawMessage(`{"id":true}`), nil, "s", 1)
	if !errors.Is(err, ErrDecodeEvent) {
		t.Fatalf("expected DecodeError for malformed GUILD_CREATE, got %v", err)
	}

	// Register ignores invalid inputs and supports custom types.
	reg.Register("", func() Event { return &Resumed{} })
	reg.Register("CUSTOM_X", nil)
	if reg.Has("CUSTOM_X") {
		t.Fatalf("nil factory should be ignored")
	}
	reg.Register("CUSTOM_X", func() Event { return &Resumed{} })
	if !reg.Has("CUSTOM_X") {
		t.Fatalf("expected CUSTOM_X to be registered")
	}

	// Verify snowflake type usage compiles cleanly.
	var _ model.Snowflake
}

func FuzzRegistryDecode(f *testing.F) {
	reg := NewRegistry()
	f.Add("MESSAGE_CREATE", []byte(`{"id":"1","channel_id":"2","content":"hi"}`))
	f.Add("GUILD_CREATE", []byte(`{"id":"1","properties":{"name":"g"}}`))
	f.Add("UNKNOWN_EVENT", []byte(`{"any":true}`))
	f.Add("MESSAGE_UPDATE", []byte(`{bad json`))

	f.Fuzz(func(t *testing.T, eventType string, data []byte) {
		_, _, _ = reg.Decode(eventType, json.RawMessage(data), nil, "sess", 1)
	})
}

func BenchmarkRegistryDecode(b *testing.B) {
	reg := NewRegistry()
	payload := json.RawMessage(`{"id":"123456789012345678","channel_id":"234567890123456789","guild_id":"345678901234567890","content":"!ping","author":{"id":"456789012345678901","username":"alice"}}`)
	seq := int64(10)
	b.ReportAllocs()
	for b.Loop() {
		_, _, err := reg.Decode("MESSAGE_CREATE", payload, &seq, "sess-1", 1)
		if err != nil {
			b.Fatal(err)
		}
	}
}
