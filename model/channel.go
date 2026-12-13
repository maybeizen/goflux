package model

import "time"

// ChannelType identifies the kind of Fluxer channel.
// Unknown numeric values are preserved on unmarshaling for forward compatibility.
type ChannelType int32

// Documented Fluxer channel types (OpenAPI 3.1.0 ChannelType).
const (
	ChannelTypeGuildText          ChannelType = 0
	ChannelTypeDM                 ChannelType = 1
	ChannelTypeGuildVoice         ChannelType = 2
	ChannelTypeGroupDM            ChannelType = 3
	ChannelTypeGuildCategory      ChannelType = 4
	ChannelTypeGuildAnnouncement  ChannelType = 5
	ChannelTypeAnnouncementThread ChannelType = 10
	ChannelTypePublicThread       ChannelType = 11
	ChannelTypePrivateThread      ChannelType = 12
	ChannelTypeGuildStageVoice    ChannelType = 13
	ChannelTypeGuildForum         ChannelType = 15
	ChannelTypeGuildMedia         ChannelType = 16
	ChannelTypeGuildLink          ChannelType = 998
	ChannelTypeDMPersonalNotes    ChannelType = 999
)

// Channel represents a Fluxer channel returned by channel endpoints
// (OpenAPI 3.1.0 ChannelResponse).
type Channel struct {
	ID                   Snowflake             `json:"id"`
	Type                 ChannelType           `json:"type"`
	GuildID              Snowflake             `json:"guild_id,omitempty"`
	Name                 *string               `json:"name,omitempty"`
	Topic                *string               `json:"topic,omitempty"`
	URL                  *string               `json:"url,omitempty"`
	Icon                 *string               `json:"icon,omitempty"`
	OwnerID              *Snowflake            `json:"owner_id,omitempty"`
	Position             int32                 `json:"position,omitempty"`
	ParentID             *Snowflake            `json:"parent_id,omitempty"`
	Bitrate              *int32                `json:"bitrate,omitempty"`
	UserLimit            *int32                `json:"user_limit,omitempty"`
	LastMessageID        *Snowflake            `json:"last_message_id,omitempty"`
	LastPinTimestamp     *time.Time            `json:"last_pin_timestamp,omitempty"`
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites,omitempty"`
	NSFW                 bool                  `json:"nsfw,omitempty"`
	RateLimitPerUser     int32                 `json:"rate_limit_per_user,omitempty"`
	Flags                int32                 `json:"flags,omitempty"`
}

// ModifyChannelParams is the PATCH payload for PATCH /v1/channels/{channel_id}
// (OpenAPI 3.1.0 ChannelUpdateRequestBody).
type ModifyChannelParams struct {
	Name                 Optional[string]                `json:"name,omitzero"`
	Type                 Optional[ChannelType]           `json:"type,omitzero"`
	Topic                Nullable[string]                `json:"topic,omitzero"`
	URL                  Nullable[string]                `json:"url,omitzero"`
	Position             Nullable[int32]                 `json:"position,omitzero"`
	ParentID             Nullable[Snowflake]             `json:"parent_id,omitzero"`
	Bitrate              Nullable[int32]                 `json:"bitrate,omitzero"`
	UserLimit            Nullable[int32]                 `json:"user_limit,omitzero"`
	NSFW                 Optional[bool]                  `json:"nsfw,omitzero"`
	RateLimitPerUser     Optional[int32]                 `json:"rate_limit_per_user,omitzero"`
	PermissionOverwrites Optional[[]PermissionOverwrite] `json:"permission_overwrites,omitzero"`
}

// DeleteChannelParams configures optional query parameters for
// DELETE /v1/channels/{channel_id}.
type DeleteChannelParams struct {
	Silent         Optional[bool]
	DeleteMessages Optional[bool]
}

// CreateChannelParams is the POST payload for
// POST /v1/guilds/{guild_id}/channels (OpenAPI 3.1.0 ChannelCreateRequest).
type CreateChannelParams struct {
	Name                 string                `json:"name"`
	Type                 Optional[ChannelType] `json:"type,omitzero"`
	Topic                Nullable[string]      `json:"topic,omitzero"`
	URL                  Nullable[string]      `json:"url,omitzero"`
	ParentID             Nullable[Snowflake]   `json:"parent_id,omitzero"`
	Bitrate              Nullable[int32]       `json:"bitrate,omitzero"`
	UserLimit            Nullable[int32]       `json:"user_limit,omitzero"`
	NSFW                 Optional[bool]        `json:"nsfw,omitzero"`
	RateLimitPerUser     Optional[int32]       `json:"rate_limit_per_user,omitzero"`
	PermissionOverwrites []PermissionOverwrite `json:"permission_overwrites,omitempty"`
}

// ChannelPositionUpdate represents a single channel reordering entry for
// PATCH /v1/guilds/{guild_id}/channels (ChannelPositionUpdateRequest).
type ChannelPositionUpdate struct {
	ID                 Snowflake           `json:"id"`
	Position           Optional[int32]     `json:"position,omitzero"`
	ParentID           Nullable[Snowflake] `json:"parent_id,omitzero"`
	PrecedingSiblingID Nullable[Snowflake] `json:"preceding_sibling_id,omitzero"`
}
