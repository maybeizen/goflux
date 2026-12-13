package rest

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/maybeizen/goflux/model"
)

// StageInstanceCreate creates a stage instance via POST /v1/stage-instances.
func (c *Client) StageInstanceCreate(ctx context.Context, params model.CreateStageInstanceParams) (*model.StageInstance, error) {
	if params.ChannelID == 0 {
		return nil, ErrInvalidID
	}
	if strings.TrimSpace(params.Topic) == "" {
		return nil, fmt.Errorf("rest: stage instance topic is required")
	}
	var out model.StageInstance
	err := c.doJSON(ctx, http.MethodPost, "/stage-instances", "/stage-instances", params.ChannelID.String(), params, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// StageInstance retrieves the active stage instance for channelID via
// GET /v1/stage-instances/{channel_id}.
func (c *Client) StageInstance(ctx context.Context, channelID model.Snowflake) (*model.StageInstance, error) {
	if channelID == 0 {
		return nil, ErrInvalidID
	}
	var out model.StageInstance
	err := c.doJSON(ctx, http.MethodGet, "/stage-instances/{channel_id}", "/stage-instances/"+channelID.String(), channelID.String(), nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// StageInstanceEdit updates an active stage instance via
// PATCH /v1/stage-instances/{channel_id}.
func (c *Client) StageInstanceEdit(ctx context.Context, channelID model.Snowflake, params model.ModifyStageInstanceParams) (*model.StageInstance, error) {
	if channelID == 0 {
		return nil, ErrInvalidID
	}
	var out model.StageInstance
	err := c.doJSON(ctx, http.MethodPatch, "/stage-instances/{channel_id}", "/stage-instances/"+channelID.String(), channelID.String(), params, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// StageInstanceDelete ends an active stage instance via
// DELETE /v1/stage-instances/{channel_id}.
func (c *Client) StageInstanceDelete(ctx context.Context, channelID model.Snowflake, disconnectAll bool) error {
	if channelID == 0 {
		return ErrInvalidID
	}
	path := "/stage-instances/" + channelID.String()
	if disconnectAll {
		path += "?disconnect_all=true"
	}
	return c.doJSON(ctx, http.MethodDelete, "/stage-instances/{channel_id}", path, channelID.String(), nil, nil)
}

// DiscoveryCategories lists public guild discovery categories via
// GET /v1/discovery/categories.
func (c *Client) DiscoveryCategories(ctx context.Context) ([]model.DiscoveryCategory, error) {
	var out []model.DiscoveryCategory
	err := c.doJSON(ctx, http.MethodGet, "/discovery/categories", "/discovery/categories", "", nil, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// DiscoveryGuildsSearch searches public discoverable guilds via
// GET /v1/discovery/guilds.
func (c *Client) DiscoveryGuildsSearch(ctx context.Context, params model.SearchDiscoveryGuildsParams) (*model.DiscoveryGuildsPage, error) {
	q := url.Values{}
	if params.Query != "" {
		q.Set("query", params.Query)
	}
	if params.Category > 0 {
		q.Set("category", strconv.Itoa(params.Category))
	}
	if params.Language != "" {
		q.Set("language", params.Language)
	}
	if params.Tag != "" {
		q.Set("tag", params.Tag)
	}
	if params.SortBy != "" {
		q.Set("sort_by", params.SortBy)
	}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.Offset > 0 {
		q.Set("offset", strconv.Itoa(params.Offset))
	}
	path := "/discovery/guilds"
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var out model.DiscoveryGuildsPage
	err := c.doJSON(ctx, http.MethodGet, "/discovery/guilds", path, "", nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
