package rest

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/maybeizen/goflux/model"
)

var (
	// ErrEmptyChannelName is returned when GuildChannelCreate receives an empty
	// channel name.
	ErrEmptyChannelName = errors.New("rest: channel name must not be empty")

	// ErrInvalidChannelPositions is returned when GuildChannelPositionsEdit
	// receives an empty slice or an entry with a zero channel ID.
	ErrInvalidChannelPositions = errors.New("rest: channel positions must be non-empty with non-zero IDs")
)

// Channel fetches a single channel by ID via GET /v1/channels/{channel_id}.
func (c *Client) Channel(ctx context.Context, channelID model.Snowflake) (*model.Channel, error) {
	if channelID.IsZero() {
		return nil, ErrInvalidID
	}
	idStr := channelID.String()
	var ch model.Channel
	if err := c.doJSON(ctx, http.MethodGet, "/channels/{channel_id}", "/channels/"+idStr, idStr, nil, &ch); err != nil {
		return nil, err
	}
	return &ch, nil
}

// ChannelEdit modifies a channel's settings via PATCH /v1/channels/{channel_id}.
func (c *Client) ChannelEdit(
	ctx context.Context,
	channelID model.Snowflake,
	params model.ModifyChannelParams,
) (*model.Channel, error) {
	if channelID.IsZero() {
		return nil, ErrInvalidID
	}
	idStr := channelID.String()
	var ch model.Channel
	if err := c.doJSON(
		ctx,
		http.MethodPatch,
		"/channels/{channel_id}",
		"/channels/"+idStr,
		idStr,
		params,
		&ch,
	); err != nil {
		return nil, err
	}
	return &ch, nil
}

// ChannelDelete deletes a channel (or closes a DM channel) via
// DELETE /v1/channels/{channel_id}.
func (c *Client) ChannelDelete(
	ctx context.Context,
	channelID model.Snowflake,
	params model.DeleteChannelParams,
) error {
	if channelID.IsZero() {
		return ErrInvalidID
	}
	idStr := channelID.String()
	q := url.Values{}
	if v, ok := params.Silent.Value(); ok {
		q.Set("silent", strconv.FormatBool(v))
	}
	if v, ok := params.DeleteMessages.Value(); ok {
		q.Set("delete_messages", strconv.FormatBool(v))
	}
	path := "/channels/" + idStr
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return c.doJSON(ctx, http.MethodDelete, "/channels/{channel_id}", path, idStr, nil, nil)
}

// GuildChannels returns all channels in guildID via
// GET /v1/guilds/{guild_id}/channels.
func (c *Client) GuildChannels(ctx context.Context, guildID model.Snowflake) ([]model.Channel, error) {
	if guildID.IsZero() {
		return nil, ErrInvalidID
	}
	idStr := guildID.String()
	var channels []model.Channel
	if err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/channels",
		"/guilds/"+idStr+"/channels",
		idStr,
		nil,
		&channels,
	); err != nil {
		return nil, err
	}
	return channels, nil
}

// GuildChannelCreate creates a new channel in guildID via
// POST /v1/guilds/{guild_id}/channels. Fluxer returns HTTP 200 on success.
func (c *Client) GuildChannelCreate(
	ctx context.Context,
	guildID model.Snowflake,
	params model.CreateChannelParams,
) (*model.Channel, error) {
	if guildID.IsZero() {
		return nil, ErrInvalidID
	}
	if params.Name == "" {
		return nil, ErrEmptyChannelName
	}
	idStr := guildID.String()
	var ch model.Channel
	if err := c.doJSON(
		ctx,
		http.MethodPost,
		"/guilds/{guild_id}/channels",
		"/guilds/"+idStr+"/channels",
		idStr,
		params,
		&ch,
	); err != nil {
		return nil, err
	}
	return &ch, nil
}

// GuildChannelPositionsEdit updates channel ordering and parent categories in
// guildID via PATCH /v1/guilds/{guild_id}/channels.
func (c *Client) GuildChannelPositionsEdit(
	ctx context.Context,
	guildID model.Snowflake,
	positions []model.ChannelPositionUpdate,
) error {
	if guildID.IsZero() {
		return ErrInvalidID
	}
	if len(positions) == 0 {
		return ErrInvalidChannelPositions
	}
	for _, p := range positions {
		if p.ID.IsZero() {
			return ErrInvalidChannelPositions
		}
	}
	idStr := guildID.String()
	return c.doJSON(
		ctx,
		http.MethodPatch,
		"/guilds/{guild_id}/channels",
		"/guilds/"+idStr+"/channels",
		idStr,
		positions,
		nil,
	)
}

// ChannelPermissionSet creates or updates a permission overwrite for a role or
// member on channelID via
// PUT /v1/channels/{channel_id}/permissions/{overwrite_id}.
func (c *Client) ChannelPermissionSet(
	ctx context.Context,
	channelID, overwriteID model.Snowflake,
	params model.SetPermissionOverwriteParams,
) error {
	if channelID.IsZero() || overwriteID.IsZero() {
		return ErrInvalidID
	}
	chStr := channelID.String()
	return c.doJSON(
		ctx,
		http.MethodPut,
		"/channels/{channel_id}/permissions/{overwrite_id}",
		"/channels/"+chStr+"/permissions/"+overwriteID.String(),
		chStr,
		params,
		nil,
	)
}

// ChannelPermissionDelete deletes a permission overwrite on channelID via
// DELETE /v1/channels/{channel_id}/permissions/{overwrite_id}.
func (c *Client) ChannelPermissionDelete(ctx context.Context, channelID, overwriteID model.Snowflake) error {
	if channelID.IsZero() || overwriteID.IsZero() {
		return ErrInvalidID
	}
	chStr := channelID.String()
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/channels/{channel_id}/permissions/{overwrite_id}",
		"/channels/"+chStr+"/permissions/"+overwriteID.String(),
		chStr,
		nil,
		nil,
	)
}
