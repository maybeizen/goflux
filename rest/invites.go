package rest

import (
	"context"
	"net/http"

	"github.com/maybeizen/goflux/model"
)

// ChannelInvites lists active invites for channelID via
// GET /v1/channels/{channel_id}/invites.
func (c *Client) ChannelInvites(ctx context.Context, channelID model.Snowflake) ([]model.Invite, error) {
	if channelID.IsZero() {
		return nil, ErrInvalidID
	}
	chStr := channelID.String()
	var invites []model.Invite
	if err := c.doJSON(
		ctx,
		http.MethodGet,
		"/channels/{channel_id}/invites",
		"/channels/"+chStr+"/invites",
		chStr,
		nil,
		&invites,
	); err != nil {
		return nil, err
	}
	return invites, nil
}

// ChannelInviteCreate creates a new invite for channelID via
// POST /v1/channels/{channel_id}/invites. Fluxer returns HTTP 200 on success.
func (c *Client) ChannelInviteCreate(
	ctx context.Context,
	channelID model.Snowflake,
	params model.CreateInviteParams,
) (*model.Invite, error) {
	if channelID.IsZero() {
		return nil, ErrInvalidID
	}
	chStr := channelID.String()
	var inv model.Invite
	if err := c.doJSON(
		ctx,
		http.MethodPost,
		"/channels/{channel_id}/invites",
		"/channels/"+chStr+"/invites",
		chStr,
		params,
		&inv,
	); err != nil {
		return nil, err
	}
	return &inv, nil
}
