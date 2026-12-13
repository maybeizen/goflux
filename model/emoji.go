package model

import (
	"errors"
	"strings"
)

// ErrInvalidEmoji is returned when a reaction emoji identifier is empty or
// contains path-breaking characters.
var ErrInvalidEmoji = errors.New("model: invalid emoji identifier")

// ReactionEmoji identifies an emoji returned in a Fluxer MessageReactionResponse
// or constructed by a caller for reaction endpoints.
//
// For Unicode emojis, ID is zero and Name holds the Unicode character(s)
// (e.g. "👍"). For custom emojis, ID is non-zero and Name holds the emoji name
// (e.g. "party").
type ReactionEmoji struct {
	ID       *Snowflake `json:"id,omitempty"`
	Name     string     `json:"name"`
	Animated bool       `json:"animated,omitempty"`
}

// APIName returns the unescaped Fluxer reaction path identifier:
// `<name>:<id>` for custom emojis (or `<id>` if name is empty), or `<name>`
// for Unicode emojis. It rejects empty strings, slashes, null bytes, and
// whitespace/control characters that could corrupt URL paths.
func (e ReactionEmoji) APIName() (string, error) {
	if e.ID != nil && !e.ID.IsZero() {
		name := e.Name
		if name == "" {
			return e.ID.String(), nil
		}
		if hasUnsafeEmojiChar(name) {
			return "", ErrInvalidEmoji
		}
		return name + ":" + e.ID.String(), nil
	}
	if e.Name == "" || e.Name == "." || e.Name == ".." || hasUnsafeEmojiChar(e.Name) {
		return "", ErrInvalidEmoji
	}
	return e.Name, nil
}

func hasUnsafeEmojiChar(s string) bool {
	if strings.ContainsAny(s, "/\\?#") {
		return true
	}
	for i := 0; i < len(s); i++ {
		if s[i] <= 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// Reaction represents an aggregated reaction entry on a message
// (OpenAPI 3.1.0 MessageReactionResponse).
type Reaction struct {
	Emoji ReactionEmoji `json:"emoji"`
	Count int32         `json:"count"`
	Me    bool          `json:"me"`
}

// ListReactionUsersParams configures pagination for
// GET /v1/channels/{channel_id}/messages/{message_id}/reactions/{emoji}.
type ListReactionUsersParams struct {
	Limit int
	After Snowflake
}

// GuildEmoji represents a custom Fluxer guild emoji
// (OpenAPI 3.1.0 GuildEmojiResponse / GuildEmojiWithUserResponse).
type GuildEmoji struct {
	ID       Snowflake `json:"id"`
	Name     string    `json:"name"`
	Animated bool      `json:"animated,omitempty"`
	NSFW     bool      `json:"nsfw,omitempty"`
	User     *User     `json:"user,omitempty"`
}

// Mention returns Fluxer's inline message formatting for a custom emoji:
// `<:name:id>` for static emojis or `<a:name:id>` for animated emojis.
func (e GuildEmoji) Mention() string {
	if e.Animated {
		return "<a:" + e.Name + ":" + e.ID.String() + ">"
	}
	return "<:" + e.Name + ":" + e.ID.String() + ">"
}

// ReactionEmoji converts GuildEmoji into a ReactionEmoji suitable for reaction
// endpoints.
func (e GuildEmoji) ReactionEmoji() ReactionEmoji {
	id := e.ID
	return ReactionEmoji{ID: &id, Name: e.Name, Animated: e.Animated}
}

// GuildEmojiMetadata represents public emoji metadata returned by
// GET /v1/emojis/{emoji_id}/metadata.
type GuildEmojiMetadata struct {
	ID           Snowflake `json:"id"`
	GuildID      Snowflake `json:"guild_id"`
	Name         string    `json:"name"`
	Animated     bool      `json:"animated"`
	AllowCloning bool      `json:"allow_cloning"`
}

// CreateGuildEmojiParams is the JSON body for
// POST /v1/guilds/{guild_id}/emojis (OpenAPI 3.1.0 GuildEmojiCreateRequest).
// Image must be a base64 data URI (e.g. "data:image/png;base64,...").
type CreateGuildEmojiParams struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}

// ModifyGuildEmojiParams is the JSON body for
// PATCH /v1/guilds/{guild_id}/emojis/{emoji_id} (OpenAPI 3.1.0 GuildEmojiUpdateRequest).
type ModifyGuildEmojiParams struct {
	Name string `json:"name"`
}
