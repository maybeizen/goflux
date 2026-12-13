package rest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/maybeizen/goflux/model"
)

// ErrPaginationStalled is returned by streaming pagination helpers when the
// server returns a page whose cursor fails to advance, preventing an infinite
// loop.
var ErrPaginationStalled = errors.New("rest: pagination cursor did not advance")

// GuildMember retrieves a single guild member via
// GET /v1/guilds/{guild_id}/members/{user_id}.
func (c *Client) GuildMember(ctx context.Context, guildID, userID model.Snowflake) (*model.Member, error) {
	if guildID == 0 || userID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Member
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/members/{user_id}",
		"/guilds/"+guildID.String()+"/members/"+userID.String(),
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildMembers retrieves a single page of guild members via
// GET /v1/guilds/{guild_id}/members.
func (c *Client) GuildMembers(ctx context.Context, guildID model.Snowflake, params model.ListMembersParams) ([]model.Member, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	if params.Limit < 0 || params.Limit > 1000 {
		return nil, fmt.Errorf("rest: member list limit %d out of range [1, 1000]", params.Limit)
	}
	q := url.Values{}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.After != 0 {
		q.Set("after", params.After.String())
	}
	path := "/guilds/" + guildID.String() + "/members"
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var out []model.Member
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/members",
		path,
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GuildMembersAll streams all members of guildID page-by-page using after-cursor
// pagination, invoking fn for each member without buffering the entire guild in
// memory. If pageSize <= 0, 1000 is used. Returning a non-nil error from fn
// stops pagination immediately and returns that error.
func (c *Client) GuildMembersAll(ctx context.Context, guildID model.Snowflake, pageSize int, fn func(model.Member) error) error {
	if guildID == 0 {
		return ErrInvalidID
	}
	if fn == nil {
		return errors.New("rest: pagination callback must not be nil")
	}
	if pageSize <= 0 {
		pageSize = 1000
	}
	if pageSize > 1000 {
		return fmt.Errorf("rest: member list limit %d out of range [1, 1000]", pageSize)
	}

	var after model.Snowflake
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		page, err := c.GuildMembers(ctx, guildID, model.ListMembersParams{
			Limit: pageSize,
			After: after,
		})
		if err != nil {
			return err
		}
		if len(page) == 0 {
			return nil
		}
		var lastID model.Snowflake
		for _, m := range page {
			if m.User != nil && m.User.ID > lastID {
				lastID = m.User.ID
			}
		}
		if len(page) >= pageSize && lastID <= after {
			return ErrPaginationStalled
		}
		for _, m := range page {
			if err := fn(m); err != nil {
				return err
			}
		}
		if len(page) < pageSize {
			return nil
		}
		after = lastID
	}
}

// GuildMembersSearch searches guild members via
// POST /v1/guilds/{guild_id}/members-search.
func (c *Client) GuildMembersSearch(ctx context.Context, guildID model.Snowflake, params model.SearchMembersParams) (*model.MemberSearchResult, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	if params.Limit < 0 || params.Limit > 100 {
		return nil, fmt.Errorf("rest: member search limit %d out of range [1, 100]", params.Limit)
	}
	var out model.MemberSearchResult
	err := c.doJSON(
		ctx,
		http.MethodPost,
		"/guilds/{guild_id}/members-search",
		"/guilds/"+guildID.String()+"/members-search",
		guildID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildMemberEdit modifies a guild member via
// PATCH /v1/guilds/{guild_id}/members/{user_id}.
func (c *Client) GuildMemberEdit(ctx context.Context, guildID, userID model.Snowflake, params model.ModifyMemberParams) (*model.Member, error) {
	if guildID == 0 || userID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Member
	err := c.doJSON(
		ctx,
		http.MethodPatch,
		"/guilds/{guild_id}/members/{user_id}",
		"/guilds/"+guildID.String()+"/members/"+userID.String(),
		guildID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildMemberTimeout applies or clears a communication restriction (timeout) on
// a guild member via PATCH /v1/guilds/{guild_id}/members/{user_id}. Pass a
// non-nil until timestamp to apply a timeout, or nil to remove an active
// timeout. An optional non-empty reason is sent in Fluxer's `timeout_reason`
// field.
func (c *Client) GuildMemberTimeout(ctx context.Context, guildID, userID model.Snowflake, until *time.Time, reason string) (*model.Member, error) {
	params := model.ModifyMemberParams{
		CommunicationDisabledUntil: model.Null[time.Time](),
	}
	if until != nil {
		params.CommunicationDisabledUntil = model.NullableValue(until.UTC())
	}
	if reason != "" {
		params.TimeoutReason = model.NullableValue(reason)
	}
	return c.GuildMemberEdit(ctx, guildID, userID, params)
}

// GuildMemberCurrent retrieves the authenticated bot's member object in guildID
// via GET /v1/guilds/{guild_id}/members/@me.
func (c *Client) GuildMemberCurrent(ctx context.Context, guildID model.Snowflake) (*model.Member, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Member
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/members/@me",
		"/guilds/"+guildID.String()+"/members/@me",
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildMemberCurrentEdit modifies the authenticated bot's own member properties
// in guildID via PATCH /v1/guilds/{guild_id}/members/@me.
func (c *Client) GuildMemberCurrentEdit(ctx context.Context, guildID model.Snowflake, params model.ModifyCurrentMemberParams) (*model.Member, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Member
	err := c.doJSON(
		ctx,
		http.MethodPatch,
		"/guilds/{guild_id}/members/@me",
		"/guilds/"+guildID.String()+"/members/@me",
		guildID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildMemberDelete kicks (removes) a member from guildID via
// DELETE /v1/guilds/{guild_id}/members/{user_id}.
func (c *Client) GuildMemberDelete(ctx context.Context, guildID, userID model.Snowflake) error {
	if guildID == 0 || userID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/guilds/{guild_id}/members/{user_id}",
		"/guilds/"+guildID.String()+"/members/"+userID.String(),
		guildID.String(),
		nil,
		nil,
	)
}

// GuildMemberRoleAdd assigns roleID to userID in guildID via
// PUT /v1/guilds/{guild_id}/members/{user_id}/roles/{role_id}.
func (c *Client) GuildMemberRoleAdd(ctx context.Context, guildID, userID, roleID model.Snowflake) error {
	if guildID == 0 || userID == 0 || roleID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(
		ctx,
		http.MethodPut,
		"/guilds/{guild_id}/members/{user_id}/roles/{role_id}",
		"/guilds/"+guildID.String()+"/members/"+userID.String()+"/roles/"+roleID.String(),
		guildID.String(),
		nil,
		nil,
	)
}

// GuildMemberRoleRemove removes roleID from userID in guildID via
// DELETE /v1/guilds/{guild_id}/members/{user_id}/roles/{role_id}.
func (c *Client) GuildMemberRoleRemove(ctx context.Context, guildID, userID, roleID model.Snowflake) error {
	if guildID == 0 || userID == 0 || roleID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/guilds/{guild_id}/members/{user_id}/roles/{role_id}",
		"/guilds/"+guildID.String()+"/members/"+userID.String()+"/roles/"+roleID.String(),
		guildID.String(),
		nil,
		nil,
	)
}
