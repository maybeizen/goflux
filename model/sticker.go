package model

// GuildSticker represents a Fluxer custom guild sticker
// (OpenAPI 3.1.0 GuildStickerResponse / GuildStickerWithUserResponse).
type GuildSticker struct {
	ID          Snowflake `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Tags        []string  `json:"tags,omitempty"`
	Animated    bool      `json:"animated,omitempty"`
	NSFW        bool      `json:"nsfw,omitempty"`
	User        *User     `json:"user,omitempty"`
}

// GuildStickerMetadata represents public sticker metadata returned by
// GET /v1/stickers/{sticker_id}/metadata.
type GuildStickerMetadata struct {
	ID           Snowflake `json:"id"`
	GuildID      Snowflake `json:"guild_id"`
	Name         string    `json:"name"`
	Animated     bool      `json:"animated"`
	AllowCloning bool      `json:"allow_cloning"`
}

// CreateGuildStickerParams is the JSON body for
// POST /v1/guilds/{guild_id}/stickers (OpenAPI 3.1.0 GuildStickerCreateRequest).
// Image must be a base64 data URI (e.g. "data:image/png;base64,...").
type CreateGuildStickerParams struct {
	Name        string           `json:"name"`
	Description Nullable[string] `json:"description,omitzero"`
	Tags        []string         `json:"tags,omitempty"`
	Image       string           `json:"image"`
}

// ModifyGuildStickerParams is the JSON body for
// PATCH /v1/guilds/{guild_id}/stickers/{sticker_id} (OpenAPI 3.1.0 GuildStickerUpdateRequest).
type ModifyGuildStickerParams struct {
	Name        Optional[string]   `json:"name,omitzero"`
	Description Nullable[string]   `json:"description,omitzero"`
	Tags        Optional[[]string] `json:"tags,omitzero"`
}
