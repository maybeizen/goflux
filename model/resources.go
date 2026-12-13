package model

import (
	"encoding/json"
	"time"
)

// UserProfile represents a Fluxer user profile returned by
// GET /v1/users/{target_id}/profile (OpenAPI 3.1.0 UserProfileFullResponse).
type UserProfile struct {
	User           User            `json:"user"`
	UserProfile    json.RawMessage `json:"user_profile,omitempty"`
	GuildMember    *Member         `json:"guild_member,omitempty"`
	PremiumType    int32           `json:"premium_type,omitempty"`
	TimezoneOffset *int32          `json:"timezone_offset,omitempty"`
	ProfileLimited bool            `json:"profile_limited,omitempty"`
}

// CreatePrivateChannelParams is the JSON body for POST /v1/users/@me/channels.
type CreatePrivateChannelParams struct {
	RecipientID Snowflake   `json:"recipient_id,omitempty"`
	Recipients  []Snowflake `json:"recipients,omitempty"`
}

// Application represents Fluxer bot/application metadata returned by
// GET /v1/applications/@me (OpenAPI 3.1.0 ApplicationsMeResponse).
type Application struct {
	ID                  Snowflake `json:"id"`
	Name                string    `json:"name"`
	Icon                *string   `json:"icon,omitempty"`
	Description         *string   `json:"description,omitempty"`
	BotPublic           bool      `json:"bot_public"`
	BotRequireCodeGrant bool      `json:"bot_require_code_grant"`
	VerifyKey           string    `json:"verify_key,omitempty"`
	Owner               *User     `json:"owner,omitempty"`
	RedirectURIs        []string  `json:"redirect_uris,omitempty"`
}

// PollAnswerVoters is the response for
// GET /v1/channels/{channel_id}/polls/{message_id}/answers/{answer_id}.
type PollAnswerVoters struct {
	Users []User `json:"users"`
}

// ListPollVotersParams configures pagination for poll answer voter queries.
type ListPollVotersParams struct {
	Limit int
	After Snowflake
}

// FollowedChannel is the response for POST /v1/channels/{channel_id}/followers.
type FollowedChannel struct {
	ChannelID Snowflake `json:"channel_id"`
	WebhookID Snowflake `json:"webhook_id"`
}

// ChannelFollowerStats is the response for
// GET /v1/channels/{channel_id}/follower-stats.
type ChannelFollowerStats struct {
	ChannelCount int32 `json:"channel_count"`
	GuildCount   int32 `json:"guild_count"`
}

// RefreshedAttachmentURL represents a refreshed signed attachment URL entry.
type RefreshedAttachmentURL struct {
	Original  string `json:"original"`
	Refreshed string `json:"refreshed"`
}

// RefreshAttachmentURLsResponse is the response for POST /v1/attachments/refresh-urls.
type RefreshAttachmentURLsResponse struct {
	RefreshedURLs []RefreshedAttachmentURL `json:"refreshed_urls"`
}

// ChannelSlowmodeState is the response for GET /v1/channels/{channel_id}/slowmode.
type ChannelSlowmodeState struct {
	RateLimitPerUser  int32      `json:"rate_limit_per_user"`
	RetryAfterMS      int32      `json:"retry_after_ms"`
	NextSendAllowedAt *time.Time `json:"next_send_allowed_at,omitempty"`
	CanBypass         bool       `json:"can_bypass"`
}

// StageInstance represents an active Fluxer stage instance
// (OpenAPI 3.1.0 StageInstanceResponse).
type StageInstance struct {
	ID                    Snowflake  `json:"id"`
	GuildID               Snowflake  `json:"guild_id"`
	ChannelID             Snowflake  `json:"channel_id"`
	Topic                 string     `json:"topic"`
	PrivacyLevel          int32      `json:"privacy_level"`
	DiscoverableDisabled  bool       `json:"discoverable_disabled,omitempty"`
	GuildScheduledEventID *Snowflake `json:"guild_scheduled_event_id,omitempty"`
}

// CreateStageInstanceParams is the JSON body for POST /v1/stage-instances.
type CreateStageInstanceParams struct {
	ChannelID             Snowflake           `json:"channel_id"`
	Topic                 string              `json:"topic"`
	PrivacyLevel          Optional[int32]     `json:"privacy_level,omitzero"`
	SendStartNotification Optional[bool]      `json:"send_start_notification,omitzero"`
	GuildScheduledEventID Nullable[Snowflake] `json:"guild_scheduled_event_id,omitzero"`
}

// ModifyStageInstanceParams is the JSON body for
// PATCH /v1/stage-instances/{channel_id}.
type ModifyStageInstanceParams struct {
	Topic        Optional[string] `json:"topic,omitzero"`
	PrivacyLevel Optional[int32]  `json:"privacy_level,omitzero"`
}

// DiscoveryCategory represents a Fluxer guild discovery category.
type DiscoveryCategory struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// SearchDiscoveryGuildsParams configures query parameters for
// GET /v1/discovery/guilds.
type SearchDiscoveryGuildsParams struct {
	Query    string
	Category int
	Language string
	Tag      string
	SortBy   string
	Limit    int
	Offset   int
}

// DiscoveryGuildsPage is the response for GET /v1/discovery/guilds.
type DiscoveryGuildsPage struct {
	Guilds []Guild `json:"guilds"`
	Total  int     `json:"total"`
}
