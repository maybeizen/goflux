package rest

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/maybeizen/goflux/model"
)

// Guild retrieves a guild by ID via GET /v1/guilds/{guild_id}.
func (c *Client) Guild(ctx context.Context, guildID model.Snowflake) (*model.Guild, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Guild
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}",
		"/guilds/"+guildID.String(),
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildEdit modifies a guild's settings via PATCH /v1/guilds/{guild_id}.
// Attach an audit reason with WithAuditLogReason(ctx, reason) if desired.
func (c *Client) GuildEdit(ctx context.Context, guildID model.Snowflake, params model.ModifyGuildParams) (*model.Guild, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Guild
	err := c.doJSON(
		ctx,
		http.MethodPatch,
		"/guilds/{guild_id}",
		"/guilds/"+guildID.String(),
		guildID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UserGuilds retrieves guilds the authenticated bot belongs to via
// GET /v1/users/@me/guilds.
func (c *Client) UserGuilds(ctx context.Context, params model.ListGuildsParams) ([]model.Guild, error) {
	if params.Limit < 0 || params.Limit > 200 {
		return nil, fmt.Errorf("rest: guild list limit %d out of range [1, 200]", params.Limit)
	}
	q := url.Values{}
	if params.Before != 0 {
		q.Set("before", params.Before.String())
	}
	if params.After != 0 {
		q.Set("after", params.After.String())
	}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.WithCounts {
		q.Set("with_counts", "true")
	}
	path := "/users/@me/guilds"
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var out []model.Guild
	err := c.doJSON(ctx, http.MethodGet, "/users/@me/guilds", path, "", nil, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GuildLeave leaves a guild via DELETE /v1/users/@me/guilds/{guild_id}.
func (c *Client) GuildLeave(ctx context.Context, guildID model.Snowflake) error {
	if guildID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/users/@me/guilds/{guild_id}",
		"/users/@me/guilds/"+guildID.String(),
		guildID.String(),
		nil,
		nil,
	)
}
