package rest

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/maybeizen/goflux/model"
)

// ErrInvalidInviteCode is returned when an invite code is empty or contains
// path-breaking or control characters.
var ErrInvalidInviteCode = errors.New("rest: invalid invite code")

func validateInviteCode(code string) error {
	if code == "" || code == "." || code == ".." || strings.ContainsAny(code, "/\\?#") || hasDisallowedTokenChar(code) {
		return ErrInvalidInviteCode
	}
	return nil
}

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

// GuildInvites lists all active invites for guildID via
// GET /v1/guilds/{guild_id}/invites.
func (c *Client) GuildInvites(ctx context.Context, guildID model.Snowflake) ([]model.Invite, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out []model.Invite
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/invites",
		"/guilds/"+guildID.String()+"/invites",
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Invite retrieves public information about an invite code via
// GET /v1/invites/{invite_code} (unauthenticated; no Bot header is sent).
func (c *Client) Invite(ctx context.Context, code string) (*model.Invite, error) {
	if err := validateInviteCode(code); err != nil {
		return nil, err
	}
	var out model.Invite
	err := c.doJSONWithAuth(
		ctx,
		http.MethodGet,
		"/invites/{invite_code}",
		"/invites/"+url.PathEscape(code),
		"",
		nil,
		&out,
		requestAuth{mode: authNone},
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// InviteDelete revokes an invite by code via DELETE /v1/invites/{invite_code}.
func (c *Client) InviteDelete(ctx context.Context, code string) error {
	if err := validateInviteCode(code); err != nil {
		return err
	}
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/invites/{invite_code}",
		"/invites/"+url.PathEscape(code),
		"",
		nil,
		nil,
	)
}

// GuildVanityURL retrieves a guild's vanity invite URL via
// GET /v1/guilds/{guild_id}/vanity-url.
func (c *Client) GuildVanityURL(ctx context.Context, guildID model.Snowflake) (*model.VanityURL, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out model.VanityURL
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/vanity-url",
		"/guilds/"+guildID.String()+"/vanity-url",
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildVanityURLEdit updates or clears a guild's vanity invite URL via
// PATCH /v1/guilds/{guild_id}/vanity-url.
func (c *Client) GuildVanityURLEdit(ctx context.Context, guildID model.Snowflake, params model.ModifyVanityURLParams) (*model.VanityURL, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out model.VanityURL
	err := c.doJSON(
		ctx,
		http.MethodPatch,
		"/guilds/{guild_id}/vanity-url",
		"/guilds/"+guildID.String()+"/vanity-url",
		guildID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
