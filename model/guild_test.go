package model_test

import (
	"encoding/json"
	"testing"

	"github.com/maybeizen/goflux/model"
)

func TestGuildRoleAndMemberJSON(t *testing.T) {
	raw := `{
		"id": "300",
		"name": "Fluxer Dev",
		"owner_id": "100",
		"features": ["COMMUNITY"],
		"roles": [{"id":"400","name":"Mod","color":255,"position":1,"permissions":"16","hoist":true,"mentionable":false}],
		"channels": [{"id":"200","type":0,"name":"general"}],
		"member_count": 42
	}`
	var g model.Guild
	if err := json.Unmarshal([]byte(raw), &g); err != nil {
		t.Fatalf("unmarshal guild: %v", err)
	}
	if g.ID != 300 || g.Name != "Fluxer Dev" || len(g.Roles) != 1 || g.Roles[0].Permissions != model.PermissionManageChannels || len(g.Channels) != 1 {
		t.Fatalf("unexpected guild: %+v", g)
	}

	rawMember := `{"user":{"id":"100","username":"alice","discriminator":"0001"},"nick":"Al","roles":["400"],"joined_at":"2026-12-12T00:00:00Z"}`
	var m model.Member
	if err := json.Unmarshal([]byte(rawMember), &m); err != nil {
		t.Fatalf("unmarshal member: %v", err)
	}
	if m.User == nil || m.User.ID != 100 || m.Nick == nil || *m.Nick != "Al" || len(m.Roles) != 1 {
		t.Fatalf("unexpected member: %+v", m)
	}
}
