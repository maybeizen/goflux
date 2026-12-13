package events

import (
	"encoding/json"

	"github.com/maybeizen/goflux/model"
)

// GuildCreate represents the Fluxer Gateway GUILD_CREATE dispatch event.
//
// Fluxer's GUILD_CREATE wraps core guild metadata inside a `properties`
// sub-object alongside top-level `id`, `roles`, `channels`, and `members`
// (while flat fields may also appear on some server builds). UnmarshalJSON
// merges `properties` into the embedded model.Guild cleanly.
type GuildCreate struct {
	model.Guild
	Properties *model.Guild   `json:"properties,omitempty"`
	Members    []model.Member `json:"members,omitempty"`
}

// UnmarshalJSON decodes both Fluxer's nested `properties` shape and flat guild
// payloads into GuildCreate.
func (g *GuildCreate) UnmarshalJSON(data []byte) error {
	type alias GuildCreate
	var raw alias
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	*g = GuildCreate(raw)
	if g.Properties != nil {
		merged := *g.Properties
		if g.ID != 0 {
			merged.ID = g.ID
		}
		if len(g.Roles) > 0 {
			merged.Roles = g.Roles
		}
		if len(g.Channels) > 0 {
			merged.Channels = g.Channels
		}
		if g.MemberCount != nil {
			merged.MemberCount = g.MemberCount
		}
		merged.Unavailable = g.Unavailable || merged.Unavailable
		g.Guild = merged
	}
	return nil
}

func (*GuildCreate) EventType() string { return "GUILD_CREATE" }
func (*GuildCreate) IsLocal() bool     { return false }

// GuildUpdate represents the Fluxer Gateway GUILD_UPDATE dispatch event.
type GuildUpdate struct {
	model.Guild
}

func (*GuildUpdate) EventType() string { return "GUILD_UPDATE" }
func (*GuildUpdate) IsLocal() bool     { return false }

// GuildDelete represents the Fluxer Gateway GUILD_DELETE dispatch event.
type GuildDelete struct {
	ID          model.Snowflake `json:"id"`
	Unavailable bool            `json:"unavailable,omitempty"`
}

func (*GuildDelete) EventType() string { return "GUILD_DELETE" }
func (*GuildDelete) IsLocal() bool     { return false }
