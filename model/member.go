package model

import "time"

// Member represents a Fluxer guild member (OpenAPI 3.1.0 GuildMemberResponse).
type Member struct {
	User                       *User       `json:"user,omitempty"`
	Nick                       *string     `json:"nick,omitempty"`
	Avatar                     *string     `json:"avatar,omitempty"`
	Banner                     *string     `json:"banner,omitempty"`
	Bio                        *string     `json:"bio,omitempty"`
	Pronouns                   *string     `json:"pronouns,omitempty"`
	AccentColor                *int32      `json:"accent_color,omitempty"`
	ProfileFlags               *int32      `json:"profile_flags,omitempty"`
	Roles                      []Snowflake `json:"roles,omitempty"`
	JoinedAt                   *time.Time  `json:"joined_at,omitempty"`
	Mute                       bool        `json:"mute,omitempty"`
	Deaf                       bool        `json:"deaf,omitempty"`
	CommunicationDisabledUntil *time.Time  `json:"communication_disabled_until,omitempty"`
}

// ListMembersParams configures query parameters for
// GET /v1/guilds/{guild_id}/members.
type ListMembersParams struct {
	Limit int
	After Snowflake
}

// SearchMembersParams is the JSON body for
// POST /v1/guilds/{guild_id}/members-search (OpenAPI 3.1.0 GuildMemberSearchRequest).
type SearchMembersParams struct {
	Query     string           `json:"query,omitempty"`
	Limit     int              `json:"limit,omitempty"`
	Offset    int              `json:"offset,omitempty"`
	RoleIDs   []Snowflake      `json:"role_ids,omitempty"`
	IsBot     Optional[bool]   `json:"is_bot,omitzero"`
	SortBy    Optional[string] `json:"sort_by,omitzero"`
	SortOrder Optional[string] `json:"sort_order,omitzero"`
}

// MemberSearchResult is the response for
// POST /v1/guilds/{guild_id}/members-search (OpenAPI 3.1.0 GuildMemberSearchResponse).
type MemberSearchResult struct {
	GuildID          Snowflake `json:"guild_id"`
	Members          []Member  `json:"members"`
	PageResultCount  int       `json:"page_result_count"`
	TotalResultCount int       `json:"total_result_count"`
	Indexing         bool      `json:"indexing"`
}

// ModifyMemberParams is the JSON body for
// PATCH /v1/guilds/{guild_id}/members/{user_id} (OpenAPI 3.1.0 GuildMemberUpdateRequest).
type ModifyMemberParams struct {
	Nick                       Nullable[string]      `json:"nick,omitzero"`
	Roles                      Optional[[]Snowflake] `json:"roles,omitzero"`
	Avatar                     Nullable[string]      `json:"avatar,omitzero"`
	Banner                     Nullable[string]      `json:"banner,omitzero"`
	Bio                        Nullable[string]      `json:"bio,omitzero"`
	Pronouns                   Nullable[string]      `json:"pronouns,omitzero"`
	AccentColor                Nullable[int32]       `json:"accent_color,omitzero"`
	Mute                       Optional[bool]        `json:"mute,omitzero"`
	Deaf                       Optional[bool]        `json:"deaf,omitzero"`
	CommunicationDisabledUntil Nullable[time.Time]   `json:"communication_disabled_until,omitzero"`
	TimeoutReason              Nullable[string]      `json:"timeout_reason,omitzero"`
	ChannelID                  Nullable[Snowflake]   `json:"channel_id,omitzero"`
}

// ModifyCurrentMemberParams is the JSON body for
// PATCH /v1/guilds/{guild_id}/members/@me (OpenAPI 3.1.0 MyGuildMemberUpdateRequest).
type ModifyCurrentMemberParams struct {
	Nick        Nullable[string] `json:"nick,omitzero"`
	Avatar      Nullable[string] `json:"avatar,omitzero"`
	Banner      Nullable[string] `json:"banner,omitzero"`
	Bio         Nullable[string] `json:"bio,omitzero"`
	Pronouns    Nullable[string] `json:"pronouns,omitzero"`
	AccentColor Nullable[int32]  `json:"accent_color,omitzero"`
	Mute        Optional[bool]   `json:"mute,omitzero"`
	Deaf        Optional[bool]   `json:"deaf,omitzero"`
}
