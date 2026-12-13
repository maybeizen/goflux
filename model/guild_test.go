package model

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestGuildRoleMemberJSON(t *testing.T) {
	rawGuild := `{
		"id":"100",
		"name":"Fluxer HQ",
		"owner_id":"200",
		"permissions":"72057594037927936",
		"features":["COMMUNITY"],
		"roles":[{"id":"300","name":"Admin","color":16711680,"position":1,"permissions":"8","hoist":true,"mentionable":false}],
		"channels":[{"id":"400","type":0,"name":"general"}],
		"member_count":42,
		"online_count":10
	}`
	var g Guild
	if err := json.Unmarshal([]byte(rawGuild), &g); err != nil {
		t.Fatalf("Unmarshal Guild: %v", err)
	}
	if g.ID != 100 || g.Name != "Fluxer HQ" || g.OwnerID != 200 || len(g.Roles) != 1 || g.Roles[0].Permissions != PermissionAdministrator {
		t.Fatalf("unexpected Guild: %+v", g)
	}
	if g.Permissions == nil || !g.Permissions.Has(PermissionSeeVotesOnAnonymousPolls) {
		t.Fatalf("expected Fluxer bit 56 permission, got %+v", g.Permissions)
	}

	rawMember := `{"user":{"id":"200","username":"alice"},"nick":"Ali","roles":["300"],"joined_at":"2026-12-12T00:00:00Z","mute":false,"deaf":false}`
	var m Member
	if err := json.Unmarshal([]byte(rawMember), &m); err != nil {
		t.Fatalf("Unmarshal Member: %v", err)
	}
	if m.User == nil || m.User.ID != 200 || m.Nick == nil || *m.Nick != "Ali" || len(m.Roles) != 1 || m.Roles[0] != 300 {
		t.Fatalf("unexpected Member: %+v", m)
	}
}

func TestPermissionsBitfieldOperations(t *testing.T) {
	var p Permissions
	p = p.Add(PermissionViewChannel, PermissionSendMessages, PermissionPinMessages)
	if !p.Has(PermissionViewChannel) {
		t.Fatal("expected PermissionViewChannel")
	}
	if !p.HasAll(PermissionViewChannel, PermissionSendMessages, PermissionPinMessages) {
		t.Fatal("expected HasAll true")
	}
	if p.HasAll(PermissionViewChannel, PermissionAdministrator) {
		t.Fatal("expected HasAll false when missing Administrator")
	}
	if !p.HasAny(PermissionAdministrator, PermissionPinMessages) {
		t.Fatal("expected HasAny true")
	}
	if p.HasAny(0, PermissionAdministrator, PermissionBanMembers) {
		t.Fatal("expected HasAny false")
	}

	p2 := p.Remove(PermissionSendMessages)
	if p2.Has(PermissionSendMessages) || !p2.Has(PermissionPinMessages) {
		t.Fatalf("Remove failed: %v", p2)
	}
	if p.Equal(p2) || !p2.Equal(PermissionViewChannel|PermissionPinMessages) {
		t.Fatalf("Equal failed: p=%v p2=%v", p, p2)
	}

	// Preserve unknown high bits (e.g. bit 60 and bit 63) across JSON round-trip.
	unknown := Permissions(1<<60 | 1<<63)
	combined := PermissionManageGuild.Add(unknown)
	if !combined.UnknownBits().Equal(unknown) {
		t.Fatalf("UnknownBits() = %v, want %v", combined.UnknownBits(), unknown)
	}
	data, err := json.Marshal(combined)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var decoded Permissions
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if !decoded.Equal(combined) {
		t.Fatalf("round-trip lost bits: got %v, want %v", decoded, combined)
	}
}

func TestAdminParamsOptionalAndNullableSerialization(t *testing.T) {
	// ModifyGuildParams: unset fields omitted, explicit null clears icon, zero bool preserved.
	gp := ModifyGuildParams{
		Name: Some("Renamed"),
		Icon: Null[string](),
		NSFW: Some(false),
	}
	gb, err := json.Marshal(gp)
	if err != nil {
		t.Fatalf("Marshal ModifyGuildParams: %v", err)
	}
	gs := string(gb)
	if !strings.Contains(gs, `"name":"Renamed"`) || !strings.Contains(gs, `"icon":null`) || !strings.Contains(gs, `"nsfw":false`) || strings.Contains(gs, `"afk_timeout"`) {
		t.Fatalf("unexpected ModifyGuildParams JSON: %s", gs)
	}

	// ModifyMemberParams: clear timeout via explicit null, set roles to empty slice.
	mp := ModifyMemberParams{
		Roles:                      Some([]Snowflake{}),
		CommunicationDisabledUntil: Null[time.Time](),
		TimeoutReason:              NullableValue("resolved"),
	}
	mb, err := json.Marshal(mp)
	if err != nil {
		t.Fatalf("Marshal ModifyMemberParams: %v", err)
	}
	ms := string(mb)
	if !strings.Contains(ms, `"roles":[]`) || !strings.Contains(ms, `"communication_disabled_until":null`) || !strings.Contains(ms, `"timeout_reason":"resolved"`) || strings.Contains(ms, `"nick"`) {
		t.Fatalf("unexpected ModifyMemberParams JSON: %s", ms)
	}

	// CreateBanParams: distinguish omitted delete_message_days from explicit 0 delete_message_seconds.
	bp := CreateBanParams{
		DeleteMessageSeconds: Some(0),
		BanDurationSeconds:   Some(int64(3600)),
		Reason:               NullableValue("spam"),
	}
	bb, err := json.Marshal(bp)
	if err != nil {
		t.Fatalf("Marshal CreateBanParams: %v", err)
	}
	bs := string(bb)
	if !strings.Contains(bs, `"delete_message_seconds":0`) || !strings.Contains(bs, `"ban_duration_seconds":3600`) || strings.Contains(bs, `"delete_message_days"`) {
		t.Fatalf("unexpected CreateBanParams JSON: %s", bs)
	}

	// AuditLog decoding with polymorphic changes and unknown action type.
	rawAudit := `{
		"audit_log_entries":[
			{"id":"900","action_type":999,"user_id":"200","target_id":"300","reason":"test","options":{"count":2},"changes":[{"key":"name","old_value":"a","new_value":"b"},{"key":"roles","new_value":[{"id":"1"}]}]}
		],
		"users":[{"id":"200","username":"mod"}],
		"webhooks":[],
		"threads":[]
	}`
	var al AuditLog
	if err := json.Unmarshal([]byte(rawAudit), &al); err != nil {
		t.Fatalf("Unmarshal AuditLog: %v", err)
	}
	if len(al.Entries) != 1 || al.Entries[0].ActionType != 999 || len(al.Entries[0].Changes) != 2 || al.Entries[0].Options == nil || *al.Entries[0].Options.Count != 2 {
		t.Fatalf("unexpected AuditLog: %+v", al)
	}
}

func FuzzAuditLogDecode(f *testing.F) {
	f.Add([]byte(`{"audit_log_entries":[{"id":"1","action_type":22,"changes":[{"key":"k","new_value":123}]}],"users":[]}`))
	f.Add([]byte(`{"audit_log_entries":[]}`))
	f.Add([]byte(`{bad`))
	f.Fuzz(func(t *testing.T, data []byte) {
		var al AuditLog
		_ = json.Unmarshal(data, &al)
	})
}
