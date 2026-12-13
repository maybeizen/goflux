package rest

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/maybeizen/goflux/model"
)

func encodeEmojiSegment(emoji model.ReactionEmoji) (string, error) {
	apiName, err := emoji.APIName()
	if err != nil {
		return "", err
	}
	return url.PathEscape(apiName), nil
}

// MessageReactionAdd adds the bot's reaction to a message via
// PUT /v1/channels/{channel_id}/messages/{message_id}/reactions/{emoji}/@me.
func (c *Client) MessageReactionAdd(
	ctx context.Context,
	channelID, messageID model.Snowflake,
	emoji model.ReactionEmoji,
) error {
	if channelID.IsZero() || messageID.IsZero() {
		return ErrInvalidID
	}
	seg, err := encodeEmojiSegment(emoji)
	if err != nil {
		return err
	}
	chStr := channelID.String()
	return c.doJSON(
		ctx,
		http.MethodPut,
		"/channels/{channel_id}/messages/{message_id}/reactions/{emoji}/@me",
		"/channels/"+chStr+"/messages/"+messageID.String()+"/reactions/"+seg+"/@me",
		chStr,
		nil,
		nil,
	)
}

// MessageReactionRemoveOwn removes the bot's own reaction from a message via
// DELETE /v1/channels/{channel_id}/messages/{message_id}/reactions/{emoji}/@me.
func (c *Client) MessageReactionRemoveOwn(
	ctx context.Context,
	channelID, messageID model.Snowflake,
	emoji model.ReactionEmoji,
) error {
	if channelID.IsZero() || messageID.IsZero() {
		return ErrInvalidID
	}
	seg, err := encodeEmojiSegment(emoji)
	if err != nil {
		return err
	}
	chStr := channelID.String()
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/channels/{channel_id}/messages/{message_id}/reactions/{emoji}/@me",
		"/channels/"+chStr+"/messages/"+messageID.String()+"/reactions/"+seg+"/@me",
		chStr,
		nil,
		nil,
	)
}

// MessageReactionRemoveUser removes another user's reaction from a message via
// DELETE /v1/channels/{channel_id}/messages/{message_id}/reactions/{emoji}/{target_id}.
func (c *Client) MessageReactionRemoveUser(
	ctx context.Context,
	channelID, messageID model.Snowflake,
	emoji model.ReactionEmoji,
	userID model.Snowflake,
) error {
	if channelID.IsZero() || messageID.IsZero() || userID.IsZero() {
		return ErrInvalidID
	}
	seg, err := encodeEmojiSegment(emoji)
	if err != nil {
		return err
	}
	chStr := channelID.String()
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/channels/{channel_id}/messages/{message_id}/reactions/{emoji}/{target_id}",
		"/channels/"+chStr+"/messages/"+messageID.String()+"/reactions/"+seg+"/"+userID.String(),
		chStr,
		nil,
		nil,
	)
}

// MessageReactions lists users who reacted with emoji on a message via
// GET /v1/channels/{channel_id}/messages/{message_id}/reactions/{emoji}.
func (c *Client) MessageReactions(
	ctx context.Context,
	channelID, messageID model.Snowflake,
	emoji model.ReactionEmoji,
	params model.ListReactionUsersParams,
) ([]model.User, error) {
	if channelID.IsZero() || messageID.IsZero() {
		return nil, ErrInvalidID
	}
	seg, err := encodeEmojiSegment(emoji)
	if err != nil {
		return nil, err
	}
	chStr := channelID.String()
	q := url.Values{}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if !params.After.IsZero() {
		q.Set("after", params.After.String())
	}
	path := "/channels/" + chStr + "/messages/" + messageID.String() + "/reactions/" + seg
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var users []model.User
	if err := c.doJSON(
		ctx,
		http.MethodGet,
		"/channels/{channel_id}/messages/{message_id}/reactions/{emoji}",
		path,
		chStr,
		nil,
		&users,
	); err != nil {
		return nil, err
	}
	return users, nil
}

// MessageReactionsRemoveAll removes all reactions from a message via
// DELETE /v1/channels/{channel_id}/messages/{message_id}/reactions.
func (c *Client) MessageReactionsRemoveAll(ctx context.Context, channelID, messageID model.Snowflake) error {
	if channelID.IsZero() || messageID.IsZero() {
		return ErrInvalidID
	}
	chStr := channelID.String()
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/channels/{channel_id}/messages/{message_id}/reactions",
		"/channels/"+chStr+"/messages/"+messageID.String()+"/reactions",
		chStr,
		nil,
		nil,
	)
}

// MessageReactionsRemoveEmoji removes all reactions for a specific emoji via
// DELETE /v1/channels/{channel_id}/messages/{message_id}/reactions/{emoji}.
func (c *Client) MessageReactionsRemoveEmoji(
	ctx context.Context,
	channelID, messageID model.Snowflake,
	emoji model.ReactionEmoji,
) error {
	if channelID.IsZero() || messageID.IsZero() {
		return ErrInvalidID
	}
	seg, err := encodeEmojiSegment(emoji)
	if err != nil {
		return err
	}
	chStr := channelID.String()
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/channels/{channel_id}/messages/{message_id}/reactions/{emoji}",
		"/channels/"+chStr+"/messages/"+messageID.String()+"/reactions/"+seg,
		chStr,
		nil,
		nil,
	)
}
