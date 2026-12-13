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
