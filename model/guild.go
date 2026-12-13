package model

// Guild represents a Fluxer guild object (OpenAPI 3.1.0 GuildResponse and
// Gateway GUILD_CREATE/GUILD_UPDATE metadata).
type Guild struct {
	ID                          Snowflake    `json:"id"`
	Name                        string       `json:"name,omitempty"`
	Icon                        *string      `json:"icon,omitempty"`
	Banner                      *string      `json:"banner,omitempty"`
	Splash                      *string      `json:"splash,omitempty"`
	VanityURLCode               *string      `json:"vanity_url_code,omitempty"`
	OwnerID                     Snowflake    `json:"owner_id,omitempty"`
	SystemChannelID             *Snowflake   `json:"system_channel_id,omitempty"`
	SystemChannelFlags          int32        `json:"system_channel_flags,omitempty"`
	RulesChannelID              *Snowflake   `json:"rules_channel_id,omitempty"`
	AFKChannelID                *Snowflake   `json:"afk_channel_id,omitempty"`
	AFKTimeout                  int32        `json:"afk_timeout,omitempty"`
	Features                    []string     `json:"features,omitempty"`
	VerificationLevel           int32        `json:"verification_level,omitempty"`
	MFALevel                    int32        `json:"mfa_level,omitempty"`
	NSFWLevel                   int32        `json:"nsfw_level,omitempty"`
	NSFW                        bool         `json:"nsfw,omitempty"`
	ContentWarningLevel         int32        `json:"content_warning_level,omitempty"`
	ContentWarningText          *string      `json:"content_warning_text,omitempty"`
	ExplicitContentFilter       int32        `json:"explicit_content_filter,omitempty"`
	DefaultMessageNotifications int32        `json:"default_message_notifications,omitempty"`
	Permissions                 *Permissions `json:"permissions,omitempty"`
	Unavailable                 bool         `json:"unavailable,omitempty"`
	Roles                       []Role       `json:"roles,omitempty"`
	Channels                    []Channel    `json:"channels,omitempty"`
	MemberCount                 *int32       `json:"member_count,omitempty"`
	OnlineCount                 *int32       `json:"online_count,omitempty"`
	ApproximateMemberCount      *int32       `json:"approximate_member_count,omitempty"`
	ApproximatePresenceCount    *int32       `json:"approximate_presence_count,omitempty"`
}

// ModifyGuildParams is the JSON body for PATCH /v1/guilds/{guild_id}
// (OpenAPI 3.1.0 GuildUpdateRequest). Unset Optional/Nullable fields are
// omitted; explicitly null Nullable fields clear the server property.
type ModifyGuildParams struct {
	Name                        Optional[string]    `json:"name,omitzero"`
	Icon                        Nullable[string]    `json:"icon,omitzero"`
	SystemChannelID             Nullable[Snowflake] `json:"system_channel_id,omitzero"`
	SystemChannelFlags          Optional[int32]     `json:"system_channel_flags,omitzero"`
	AFKChannelID                Nullable[Snowflake] `json:"afk_channel_id,omitzero"`
	AFKTimeout                  Optional[int32]     `json:"afk_timeout,omitzero"`
	DefaultMessageNotifications Optional[int32]     `json:"default_message_notifications,omitzero"`
	VerificationLevel           Optional[int32]     `json:"verification_level,omitzero"`
	MFALevel                    Optional[int32]     `json:"mfa_level,omitzero"`
	NSFWLevel                   Optional[int32]     `json:"nsfw_level,omitzero"`
	NSFW                        Optional[bool]      `json:"nsfw,omitzero"`
	ContentWarningLevel         Optional[int32]     `json:"content_warning_level,omitzero"`
	ContentWarningText          Nullable[string]    `json:"content_warning_text,omitzero"`
	ExplicitContentFilter       Optional[int32]     `json:"explicit_content_filter,omitzero"`
	Banner                      Nullable[string]    `json:"banner,omitzero"`
	Splash                      Nullable[string]    `json:"splash,omitzero"`
	EmbedSplash                 Nullable[string]    `json:"embed_splash,omitzero"`
	SplashCardAlignment         Optional[int32]     `json:"splash_card_alignment,omitzero"`
	Features                    Optional[[]string]  `json:"features,omitzero"`
}

// ListGuildsParams configures query parameters for GET /v1/users/@me/guilds.
type ListGuildsParams struct {
	Before     Snowflake
	After      Snowflake
	Limit      int
	WithCounts bool
}
