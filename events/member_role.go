package events

import "github.com/maybeizen/goflux/model"

// GuildMemberAdd represents the Fluxer Gateway GUILD_MEMBER_ADD dispatch event.
type GuildMemberAdd struct {
	model.Member
	GuildID model.Snowflake `json:"guild_id"`
}

func (*GuildMemberAdd) EventType() string { return "GUILD_MEMBER_ADD" }
func (*GuildMemberAdd) IsLocal() bool     { return false }

// GuildMemberUpdate represents the Fluxer Gateway GUILD_MEMBER_UPDATE dispatch event.
type GuildMemberUpdate struct {
	model.Member
	GuildID model.Snowflake `json:"guild_id"`
}

func (*GuildMemberUpdate) EventType() string { return "GUILD_MEMBER_UPDATE" }
func (*GuildMemberUpdate) IsLocal() bool     { return false }

// GuildMemberRemove represents the Fluxer Gateway GUILD_MEMBER_REMOVE dispatch event.
type GuildMemberRemove struct {
	GuildID model.Snowflake `json:"guild_id"`
	User    model.User      `json:"user"`
}

func (*GuildMemberRemove) EventType() string { return "GUILD_MEMBER_REMOVE" }
func (*GuildMemberRemove) IsLocal() bool     { return false }

// GuildRoleCreate represents the Fluxer Gateway GUILD_ROLE_CREATE dispatch event.
type GuildRoleCreate struct {
	GuildID model.Snowflake `json:"guild_id"`
	Role    model.Role      `json:"role"`
}

func (*GuildRoleCreate) EventType() string { return "GUILD_ROLE_CREATE" }
func (*GuildRoleCreate) IsLocal() bool     { return false }

// GuildRoleUpdate represents the Fluxer Gateway GUILD_ROLE_UPDATE dispatch event.
type GuildRoleUpdate struct {
	GuildID model.Snowflake `json:"guild_id"`
	Role    model.Role      `json:"role"`
}

func (*GuildRoleUpdate) EventType() string { return "GUILD_ROLE_UPDATE" }
func (*GuildRoleUpdate) IsLocal() bool     { return false }

// GuildRoleDelete represents the Fluxer Gateway GUILD_ROLE_DELETE dispatch event.
type GuildRoleDelete struct {
	GuildID model.Snowflake `json:"guild_id"`
	RoleID  model.Snowflake `json:"role_id"`
}

func (*GuildRoleDelete) EventType() string { return "GUILD_ROLE_DELETE" }
func (*GuildRoleDelete) IsLocal() bool     { return false }
