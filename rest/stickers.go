package rest

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/maybeizen/goflux/model"
)

// GuildStickers lists all custom stickers in guildID via
// GET /v1/guilds/{guild_id}/stickers.
func (c *Client) GuildStickers(ctx context.Context, guildID model.Snowflake) ([]model.GuildSticker, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out []model.GuildSticker
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/stickers",
		"/guilds/"+guildID.String()+"/stickers",
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GuildStickerCreate creates a custom guild sticker via
// POST /v1/guilds/{guild_id}/stickers. params.Image must be a base64 data URI
// (see assets.EncodeDataURI).
func (c *Client) GuildStickerCreate(ctx context.Context, guildID model.Snowflake, params model.CreateGuildStickerParams) (*model.GuildSticker, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	if strings.TrimSpace(params.Name) == "" || strings.TrimSpace(params.Image) == "" {
		return nil, fmt.Errorf("rest: sticker name and image are required")
	}
	var out model.GuildSticker
	err := c.doJSON(
		ctx,
		http.MethodPost,
		"/guilds/{guild_id}/stickers",
		"/guilds/"+guildID.String()+"/stickers",
		guildID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildStickerEdit updates a custom guild sticker via
// PATCH /v1/guilds/{guild_id}/stickers/{sticker_id}.
func (c *Client) GuildStickerEdit(ctx context.Context, guildID, stickerID model.Snowflake, params model.ModifyGuildStickerParams) (*model.GuildSticker, error) {
	if guildID == 0 || stickerID == 0 {
		return nil, ErrInvalidID
	}
	var out model.GuildSticker
	err := c.doJSON(
		ctx,
		http.MethodPatch,
		"/guilds/{guild_id}/stickers/{sticker_id}",
		"/guilds/"+guildID.String()+"/stickers/"+stickerID.String(),
		guildID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildStickerDelete deletes a custom guild sticker via
// DELETE /v1/guilds/{guild_id}/stickers/{sticker_id}.
func (c *Client) GuildStickerDelete(ctx context.Context, guildID, stickerID model.Snowflake, purge bool) error {
	if guildID == 0 || stickerID == 0 {
		return ErrInvalidID
	}
	path := "/guilds/" + guildID.String() + "/stickers/" + stickerID.String()
	if purge {
		path += "?purge=true"
	}
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/guilds/{guild_id}/stickers/{sticker_id}",
		path,
		guildID.String(),
		nil,
		nil,
	)
}

// StickerMetadata retrieves public metadata for stickerID via
// GET /v1/stickers/{sticker_id}/metadata.
func (c *Client) StickerMetadata(ctx context.Context, stickerID model.Snowflake) (*model.GuildStickerMetadata, error) {
	if stickerID == 0 {
		return nil, ErrInvalidID
	}
	var out model.GuildStickerMetadata
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/stickers/{sticker_id}/metadata",
		"/stickers/"+stickerID.String()+"/metadata",
		stickerID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
