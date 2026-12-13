package model

// Role represents a Fluxer guild role (OpenAPI 3.1.0 GuildRoleResponse).
type Role struct {
	ID            Snowflake   `json:"id"`
	Name          string      `json:"name"`
	Color         int32       `json:"color"`
	Position      int32       `json:"position"`
	HoistPosition *int32      `json:"hoist_position,omitempty"`
	Permissions   Permissions `json:"permissions"`
	Hoist         bool        `json:"hoist"`
	Mentionable   bool        `json:"mentionable"`
	Icon          *string     `json:"icon,omitempty"`
	UnicodeEmoji  *string     `json:"unicode_emoji,omitempty"`
}

// CreateRoleParams is the JSON body for POST /v1/guilds/{guild_id}/roles
// (OpenAPI 3.1.0 GuildRoleCreateRequest).
type CreateRoleParams struct {
	Name             string                `json:"name"`
	Color            Optional[int32]       `json:"color,omitzero"`
	Permissions      Optional[Permissions] `json:"permissions,omitzero"`
	Icon             Nullable[string]      `json:"icon,omitzero"`
	UnicodeEmoji     Nullable[string]      `json:"unicode_emoji,omitzero"`
	IconSourceRoleID Optional[Snowflake]   `json:"icon_source_role_id,omitzero"`
}

// ModifyRoleParams is the JSON body for
// PATCH /v1/guilds/{guild_id}/roles/{role_id} (OpenAPI 3.1.0 GuildRoleUpdateRequest).
type ModifyRoleParams struct {
	Name          Optional[string]      `json:"name,omitzero"`
	Color         Optional[int32]       `json:"color,omitzero"`
	Permissions   Optional[Permissions] `json:"permissions,omitzero"`
	Hoist         Optional[bool]        `json:"hoist,omitzero"`
	HoistPosition Nullable[int32]       `json:"hoist_position,omitzero"`
	Mentionable   Optional[bool]        `json:"mentionable,omitzero"`
	Icon          Nullable[string]      `json:"icon,omitzero"`
	UnicodeEmoji  Nullable[string]      `json:"unicode_emoji,omitzero"`
}

// RolePositionUpdate describes a single role position change for
// PATCH /v1/guilds/{guild_id}/roles (OpenAPI 3.1.0 GuildRolePositionsRequest).
type RolePositionUpdate struct {
	ID       Snowflake       `json:"id"`
	Position Optional[int32] `json:"position,omitzero"`
}
