package rest

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/maybeizen/goflux/model"
)

// GuildEmojis lists all custom emojis in guildID via
// GET /v1/guilds/{guild_id}/emojis.
func (c *Client) GuildEmojis(ctx context.Context, guildID model.Snowflake) ([]model.GuildEmoji, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out []model.GuildEmoji
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/emojis",
		"/guilds/"+guildID.String()+"/emojis",
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GuildEmojiCreate creates a custom guild emoji via
// POST /v1/guilds/{guild_id}/emojis. params.Image must be a base64 data URI
// (see assets.EncodeDataURI).
func (c *Client) GuildEmojiCreate(ctx context.Context, guildID model.Snowflake, params model.CreateGuildEmojiParams) (*model.GuildEmoji, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	if strings.TrimSpace(params.Name) == "" || strings.TrimSpace(params.Image) == "" {
		return nil, fmt.Errorf("rest: emoji name and image are required")
	}
	var out model.GuildEmoji
	err := c.doJSON(
		ctx,
		http.MethodPost,
		"/guilds/{guild_id}/emojis",
		"/guilds/"+guildID.String()+"/emojis",
		guildID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildEmojiEdit renames a custom guild emoji via
// PATCH /v1/guilds/{guild_id}/emojis/{emoji_id}.
func (c *Client) GuildEmojiEdit(ctx context.Context, guildID, emojiID model.Snowflake, params model.ModifyGuildEmojiParams) (*model.GuildEmoji, error) {
	if guildID == 0 || emojiID == 0 {
		return nil, ErrInvalidID
	}
	if strings.TrimSpace(params.Name) == "" {
		return nil, fmt.Errorf("rest: emoji name is required")
	}
	var out model.GuildEmoji
	err := c.doJSON(
		ctx,
		http.MethodPatch,
		"/guilds/{guild_id}/emojis/{emoji_id}",
		"/guilds/"+guildID.String()+"/emojis/"+emojiID.String(),
		guildID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildEmojiDelete deletes a custom guild emoji via
// DELETE /v1/guilds/{guild_id}/emojis/{emoji_id}. When purge is true, Fluxer's
// `purge=true` query parameter is appended.
func (c *Client) GuildEmojiDelete(ctx context.Context, guildID, emojiID model.Snowflake, purge bool) error {
	if guildID == 0 || emojiID == 0 {
		return ErrInvalidID
	}
	path := "/guilds/" + guildID.String() + "/emojis/" + emojiID.String()
	if purge {
		path += "?purge=true"
	}
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/guilds/{guild_id}/emojis/{emoji_id}",
		path,
		guildID.String(),
		nil,
		nil,
	)
}

// EmojiMetadata retrieves public metadata for emojiID via
// GET /v1/emojis/{emoji_id}/metadata.
func (c *Client) EmojiMetadata(ctx context.Context, emojiID model.Snowflake) (*model.GuildEmojiMetadata, error) {
	if emojiID == 0 {
		return nil, ErrInvalidID
	}
	var out model.GuildEmojiMetadata
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/emojis/{emoji_id}/metadata",
		"/emojis/"+emojiID.String()+"/metadata",
		emojiID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
