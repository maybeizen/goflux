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
