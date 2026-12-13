package model

import "time"

// InviteChannel is the minimal channel object embedded in invite responses.
type InviteChannel struct {
	ID   Snowflake   `json:"id"`
	Name *string     `json:"name,omitempty"`
	Type ChannelType `json:"type"`
}

// InviteGuild is the minimal guild object embedded in guild invite responses.
type InviteGuild struct {
	ID   Snowflake `json:"id"`
	Name string    `json:"name"`
	Icon *string   `json:"icon,omitempty"`
}

// Invite represents a Fluxer channel invite with metadata
// (OpenAPI 3.1.0 InviteMetadataResponseSchema).
type Invite struct {
	Code          string         `json:"code"`
	Type          int32          `json:"type,omitempty"`
	Guild         *InviteGuild   `json:"guild,omitempty"`
	Channel       *InviteChannel `json:"channel,omitempty"`
	Inviter       *User          `json:"inviter,omitempty"`
	Uses          int32          `json:"uses,omitempty"`
	MaxUses       int32          `json:"max_uses,omitempty"`
	MaxAge        int32          `json:"max_age,omitempty"`
	Temporary     bool           `json:"temporary,omitempty"`
	CreatedAt     *time.Time     `json:"created_at,omitempty"`
	ExpiresAt     *time.Time     `json:"expires_at,omitempty"`
	MemberCount   *int32         `json:"member_count,omitempty"`
	PresenceCount *int32         `json:"presence_count,omitempty"`
}

// CreateInviteParams is the JSON request body for
// POST /v1/channels/{channel_id}/invites (ChannelInviteCreateRequest).
type CreateInviteParams struct {
	MaxUses   Nullable[int32] `json:"max_uses,omitzero"`
	MaxAge    Nullable[int32] `json:"max_age,omitzero"`
	Unique    Nullable[bool]  `json:"unique,omitzero"`
	Temporary Nullable[bool]  `json:"temporary,omitzero"`
}

// VanityURL represents a guild's vanity invite configuration
// (OpenAPI 3.1.0 GuildVanityURLResponse / GuildVanityURLUpdateResponse).
type VanityURL struct {
	Code *string `json:"code,omitempty"`
	Uses int32   `json:"uses,omitempty"`
}

// ModifyVanityURLParams is the JSON body for
// PATCH /v1/guilds/{guild_id}/vanity-url (OpenAPI 3.1.0 GuildVanityURLUpdateRequest).
type ModifyVanityURLParams struct {
	Code Nullable[string] `json:"code,omitzero"`
}
