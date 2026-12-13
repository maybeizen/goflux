package model

// Guild represents a Fluxer guild object (OpenAPI 3.1.0 GuildResponse and
// Gateway GUILD_CREATE/GUILD_UPDATE metadata).
type Guild struct {
	ID                          Snowflake  `json:"id"`
	Name                        string     `json:"name,omitempty"`
	Icon                        *string    `json:"icon,omitempty"`
	Banner                      *string    `json:"banner,omitempty"`
	Splash                      *string    `json:"splash,omitempty"`
	VanityURLCode               *string    `json:"vanity_url_code,omitempty"`
	OwnerID                     Snowflake  `json:"owner_id,omitempty"`
	SystemChannelID             *Snowflake `json:"system_channel_id,omitempty"`
	RulesChannelID              *Snowflake `json:"rules_channel_id,omitempty"`
	AFKChannelID                *Snowflake `json:"afk_channel_id,omitempty"`
	AFKTimeout                  int32      `json:"afk_timeout,omitempty"`
	Features                    []string   `json:"features,omitempty"`
	VerificationLevel           int32      `json:"verification_level,omitempty"`
	MFALevel                    int32      `json:"mfa_level,omitempty"`
	NSFWLevel                   int32      `json:"nsfw_level,omitempty"`
	NSFW                        bool       `json:"nsfw,omitempty"`
	ExplicitContentFilter       int32      `json:"explicit_content_filter,omitempty"`
	DefaultMessageNotifications int32      `json:"default_message_notifications,omitempty"`
	Unavailable                 bool       `json:"unavailable,omitempty"`
	Roles                       []Role     `json:"roles,omitempty"`
	Channels                    []Channel  `json:"channels,omitempty"`
	MemberCount                 *int32     `json:"member_count,omitempty"`
}
