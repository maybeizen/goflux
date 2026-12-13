package model

import "time"

// Ban represents a Fluxer guild ban (OpenAPI 3.1.0 GuildBanResponse).
type Ban struct {
	User        User       `json:"user"`
	Reason      *string    `json:"reason,omitempty"`
	ModeratorID Snowflake  `json:"moderator_id,omitempty"`
	BannedAt    *time.Time `json:"banned_at,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// CreateBanParams is the JSON body for PUT /v1/guilds/{guild_id}/bans/{user_id}
// (OpenAPI 3.1.0 GuildBanCreateRequest).
//
// Use Optional/Nullable wrappers to distinguish omitted fields from explicit 0
// or null values.
type CreateBanParams struct {
	DeleteMessageDays    Optional[int]    `json:"delete_message_days,omitzero"`
	DeleteMessageSeconds Optional[int]    `json:"delete_message_seconds,omitzero"`
	Reason               Nullable[string] `json:"reason,omitzero"`
	BanDurationSeconds   Optional[int64]  `json:"ban_duration_seconds,omitzero"`
}
