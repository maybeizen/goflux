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

// ThreadStartFromMessage starts a new thread from an existing message via
// POST /v1/channels/{channel_id}/messages/{message_id}/threads.
func (c *Client) ThreadStartFromMessage(ctx context.Context, channelID, messageID model.Snowflake, params model.StartThreadFromMessageParams) (*model.Channel, error) {
	if channelID == 0 || messageID == 0 {
		return nil, ErrInvalidID
	}
	if strings.TrimSpace(params.Name) == "" {
		return nil, fmt.Errorf("rest: thread name is required")
	}
	var out model.Channel
	err := c.doJSON(
		ctx,
		http.MethodPost,
		"/channels/{channel_id}/messages/{message_id}/threads",
		"/channels/"+channelID.String()+"/messages/"+messageID.String()+"/threads",
		channelID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ThreadStart creates a new standalone thread in channelID via
// POST /v1/channels/{channel_id}/threads.
func (c *Client) ThreadStart(ctx context.Context, channelID model.Snowflake, params model.StartThreadParams) (*model.Channel, error) {
	if channelID == 0 {
		return nil, ErrInvalidID
	}
	if strings.TrimSpace(params.Name) == "" {
		return nil, fmt.Errorf("rest: thread name is required")
	}
	var out model.Channel
	err := c.doJSON(
		ctx,
		http.MethodPost,
		"/channels/{channel_id}/threads",
		"/channels/"+channelID.String()+"/threads",
		channelID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildThreadsActive lists all active threads in guildID via
// GET /v1/guilds/{guild_id}/threads/active.
func (c *Client) GuildThreadsActive(ctx context.Context, guildID model.Snowflake) (*model.ActiveThreads, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out model.ActiveThreads
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/threads/active",
		"/guilds/"+guildID.String()+"/threads/active",
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) listArchivedThreads(ctx context.Context, channelID model.Snowflake, routeTemplate, suffix string, params model.ListArchivedThreadsParams) (*model.ArchivedThreads, error) {
	if channelID == 0 {
		return nil, ErrInvalidID
	}
	if params.Limit < 0 || params.Limit > 100 {
		return nil, fmt.Errorf("rest: archived threads limit %d out of range [1, 100]", params.Limit)
	}
	q := url.Values{}
	if params.Before != "" {
		q.Set("before", params.Before)
	}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	path := "/channels/" + channelID.String() + suffix
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var out model.ArchivedThreads
	err := c.doJSON(ctx, http.MethodGet, routeTemplate, path, channelID.String(), nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ChannelThreadsArchivedPublic lists public archived threads in channelID via
// GET /v1/channels/{channel_id}/threads/archived/public.
func (c *Client) ChannelThreadsArchivedPublic(ctx context.Context, channelID model.Snowflake, params model.ListArchivedThreadsParams) (*model.ArchivedThreads, error) {
	return c.listArchivedThreads(ctx, channelID, "/channels/{channel_id}/threads/archived/public", "/threads/archived/public", params)
}

// ChannelThreadsArchivedPrivate lists private archived threads in channelID via
// GET /v1/channels/{channel_id}/threads/archived/private.
func (c *Client) ChannelThreadsArchivedPrivate(ctx context.Context, channelID model.Snowflake, params model.ListArchivedThreadsParams) (*model.ArchivedThreads, error) {
	return c.listArchivedThreads(ctx, channelID, "/channels/{channel_id}/threads/archived/private", "/threads/archived/private", params)
}

// ChannelThreadsArchivedPrivateJoined lists joined private archived threads via
// GET /v1/channels/{channel_id}/users/@me/threads/archived/private.
func (c *Client) ChannelThreadsArchivedPrivateJoined(ctx context.Context, channelID model.Snowflake, params model.ListArchivedThreadsParams) (*model.ArchivedThreads, error) {
	return c.listArchivedThreads(ctx, channelID, "/channels/{channel_id}/users/@me/threads/archived/private", "/users/@me/threads/archived/private", params)
}

// ChannelThreadsSearch searches threads in channelID via
// GET /v1/channels/{channel_id}/threads/search.
func (c *Client) ChannelThreadsSearch(ctx context.Context, channelID model.Snowflake, params model.SearchThreadsParams) (*model.ThreadSearchResult, error) {
	if channelID == 0 {
		return nil, ErrInvalidID
	}
	q := url.Values{}
	if params.Name != "" {
		q.Set("name", params.Name)
	}
	if archived, ok := params.Archived.Value(); ok {
		q.Set("archived", strconv.FormatBool(archived))
	}
	if params.SortBy != "" {
		q.Set("sort_by", params.SortBy)
	}
	if params.SortOrder != "" {
		q.Set("sort_order", params.SortOrder)
	}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.Offset > 0 {
		q.Set("offset", strconv.Itoa(params.Offset))
	}
	for _, tag := range params.Tags {
		q.Add("tag", tag.String())
	}
	path := "/channels/" + channelID.String() + "/threads/search"
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var out model.ThreadSearchResult
	err := c.doJSON(ctx, http.MethodGet, "/channels/{channel_id}/threads/search", path, channelID.String(), nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ThreadMembers lists members of thread channelID via
// GET /v1/channels/{channel_id}/thread-members.
func (c *Client) ThreadMembers(ctx context.Context, channelID model.Snowflake, params model.ListThreadMembersParams) ([]model.ThreadMember, error) {
	if channelID == 0 {
		return nil, ErrInvalidID
	}
	q := url.Values{}
	if params.WithMember {
		q.Set("with_member", "true")
	}
	if params.After != 0 {
		q.Set("after", params.After.String())
	}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	path := "/channels/" + channelID.String() + "/thread-members"
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var out []model.ThreadMember
	err := c.doJSON(ctx, http.MethodGet, "/channels/{channel_id}/thread-members", path, channelID.String(), nil, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ThreadMember retrieves a single thread member via
// GET /v1/channels/{channel_id}/thread-members/{user_id}.
func (c *Client) ThreadMember(ctx context.Context, channelID, userID model.Snowflake, withMember bool) (*model.ThreadMember, error) {
	if channelID == 0 || userID == 0 {
		return nil, ErrInvalidID
	}
	path := "/channels/" + channelID.String() + "/thread-members/" + userID.String()
	if withMember {
		path += "?with_member=true"
	}
	var out model.ThreadMember
	err := c.doJSON(ctx, http.MethodGet, "/channels/{channel_id}/thread-members/{user_id}", path, channelID.String(), nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ThreadJoin joins thread channelID via PUT /v1/channels/{channel_id}/thread-members/@me.
func (c *Client) ThreadJoin(ctx context.Context, channelID model.Snowflake) error {
	if channelID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(ctx, http.MethodPut, "/channels/{channel_id}/thread-members/@me", "/channels/"+channelID.String()+"/thread-members/@me", channelID.String(), nil, nil)
}

// ThreadLeave leaves thread channelID via DELETE /v1/channels/{channel_id}/thread-members/@me.
func (c *Client) ThreadLeave(ctx context.Context, channelID model.Snowflake) error {
	if channelID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(ctx, http.MethodDelete, "/channels/{channel_id}/thread-members/@me", "/channels/"+channelID.String()+"/thread-members/@me", channelID.String(), nil, nil)
}

// ThreadMemberAdd adds userID to thread channelID via
// PUT /v1/channels/{channel_id}/thread-members/{user_id}.
func (c *Client) ThreadMemberAdd(ctx context.Context, channelID, userID model.Snowflake) error {
	if channelID == 0 || userID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(ctx, http.MethodPut, "/channels/{channel_id}/thread-members/{user_id}", "/channels/"+channelID.String()+"/thread-members/"+userID.String(), channelID.String(), nil, nil)
}

// ThreadMemberRemove removes userID from thread channelID via
// DELETE /v1/channels/{channel_id}/thread-members/{user_id}.
func (c *Client) ThreadMemberRemove(ctx context.Context, channelID, userID model.Snowflake) error {
	if channelID == 0 || userID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(ctx, http.MethodDelete, "/channels/{channel_id}/thread-members/{user_id}", "/channels/"+channelID.String()+"/thread-members/"+userID.String(), channelID.String(), nil, nil)
}

// ForumTagCreate creates a forum tag via POST /v1/channels/{channel_id}/tags.
func (c *Client) ForumTagCreate(ctx context.Context, channelID model.Snowflake, params model.ForumTagParams) (*model.Channel, error) {
	if channelID == 0 {
		return nil, ErrInvalidID
	}
	if strings.TrimSpace(params.Name) == "" {
		return nil, fmt.Errorf("rest: forum tag name is required")
	}
	var out model.Channel
	err := c.doJSON(ctx, http.MethodPost, "/channels/{channel_id}/tags", "/channels/"+channelID.String()+"/tags", channelID.String(), params, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ForumTagEdit updates a forum tag via PUT /v1/channels/{channel_id}/tags/{tag_id}.
func (c *Client) ForumTagEdit(ctx context.Context, channelID, tagID model.Snowflake, params model.ForumTagParams) (*model.Channel, error) {
	if channelID == 0 || tagID == 0 {
		return nil, ErrInvalidID
	}
	if strings.TrimSpace(params.Name) == "" {
		return nil, fmt.Errorf("rest: forum tag name is required")
	}
	var out model.Channel
	err := c.doJSON(ctx, http.MethodPut, "/channels/{channel_id}/tags/{tag_id}", "/channels/"+channelID.String()+"/tags/"+tagID.String(), channelID.String(), params, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ForumTagDelete deletes a forum tag via DELETE /v1/channels/{channel_id}/tags/{tag_id}.
func (c *Client) ForumTagDelete(ctx context.Context, channelID, tagID model.Snowflake) (*model.Channel, error) {
	if channelID == 0 || tagID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Channel
	err := c.doJSON(ctx, http.MethodDelete, "/channels/{channel_id}/tags/{tag_id}", "/channels/"+channelID.String()+"/tags/"+tagID.String(), channelID.String(), nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
