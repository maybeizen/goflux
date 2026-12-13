package goflux

import (
	"context"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func (c *Client) restClient() (*rest.Client, error) {
	rc := c.REST()
	if rc == nil {
		return nil, ErrRESTNotConfigured
	}
	return rc, nil
}

// CurrentUser fetches the authenticated bot's user object.
func (c *Client) CurrentUser(ctx context.Context) (*model.User, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.CurrentUser(ctx)
}

// Channel fetches a channel by ID.
func (c *Client) Channel(ctx context.Context, channelID model.Snowflake) (*model.Channel, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.Channel(ctx, channelID)
}

// ChannelEdit modifies an existing channel.
func (c *Client) ChannelEdit(ctx context.Context, channelID model.Snowflake, params model.ModifyChannelParams) (*model.Channel, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.ChannelEdit(ctx, channelID, params)
}

// ChannelDelete deletes a channel by ID.
func (c *Client) ChannelDelete(ctx context.Context, channelID model.Snowflake, params model.DeleteChannelParams) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.ChannelDelete(ctx, channelID, params)
}

// ChannelMessage fetches a single message from a channel.
func (c *Client) ChannelMessage(ctx context.Context, channelID, messageID model.Snowflake) (*model.Message, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.ChannelMessage(ctx, channelID, messageID)
}

// ChannelMessages lists messages from a channel with optional pagination.
func (c *Client) ChannelMessages(ctx context.Context, channelID model.Snowflake, params model.ListMessagesParams) ([]model.Message, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.ChannelMessages(ctx, channelID, params)
}

// ChannelMessageSend sends a plain text message to channelID.
func (c *Client) ChannelMessageSend(ctx context.Context, channelID model.Snowflake, content string) (*model.Message, error) {
	return c.ChannelMessageSendComplex(ctx, channelID, model.CreateMessageParams{Content: content})
}

// ChannelMessageSendComplex sends a message with embeds, reply references,
// allowed mentions, flags, or other structured fields.
func (c *Client) ChannelMessageSendComplex(ctx context.Context, channelID model.Snowflake, params model.CreateMessageParams) (*model.Message, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.ChannelMessageSend(ctx, channelID, params)
}

// ChannelMessageSendWithFiles sends a message with multipart file uploads.
func (c *Client) ChannelMessageSendWithFiles(ctx context.Context, channelID model.Snowflake, params model.CreateMessageParams, files []rest.File) (*model.Message, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.ChannelMessageSendWithFiles(ctx, channelID, params, files)
}

// ChannelMessageEdit edits an existing message.
func (c *Client) ChannelMessageEdit(ctx context.Context, channelID, messageID model.Snowflake, params model.EditMessageParams) (*model.Message, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.ChannelMessageEdit(ctx, channelID, messageID, params)
}

// ChannelMessageDelete deletes a single message.
func (c *Client) ChannelMessageDelete(ctx context.Context, channelID, messageID model.Snowflake) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.ChannelMessageDelete(ctx, channelID, messageID)
}

// ChannelMessagesBulkDelete deletes multiple messages in a channel.
func (c *Client) ChannelMessagesBulkDelete(ctx context.Context, channelID model.Snowflake, messageIDs []model.Snowflake) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.ChannelMessagesBulkDelete(ctx, channelID, messageIDs)
}

// ChannelTyping triggers a typing indicator in channelID.
func (c *Client) ChannelTyping(ctx context.Context, channelID model.Snowflake) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.ChannelTyping(ctx, channelID)
}

// MessageReactionAdd adds a reaction to a message.
func (c *Client) MessageReactionAdd(ctx context.Context, channelID, messageID model.Snowflake, emoji model.ReactionEmoji) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.MessageReactionAdd(ctx, channelID, messageID, emoji)
}

// MessageReactionRemoveOwn removes the bot's own reaction from a message.
func (c *Client) MessageReactionRemoveOwn(ctx context.Context, channelID, messageID model.Snowflake, emoji model.ReactionEmoji) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.MessageReactionRemoveOwn(ctx, channelID, messageID, emoji)
}

// MessageReactionRemoveUser removes another user's reaction from a message.
func (c *Client) MessageReactionRemoveUser(ctx context.Context, channelID, messageID model.Snowflake, emoji model.ReactionEmoji, userID model.Snowflake) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.MessageReactionRemoveUser(ctx, channelID, messageID, emoji, userID)
}

// MessageReactions lists users who reacted with emoji on a message.
func (c *Client) MessageReactions(ctx context.Context, channelID, messageID model.Snowflake, emoji model.ReactionEmoji, params model.ListReactionUsersParams) ([]model.User, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.MessageReactions(ctx, channelID, messageID, emoji, params)
}

// MessageReactionsRemoveAll removes all reactions from a message.
func (c *Client) MessageReactionsRemoveAll(ctx context.Context, channelID, messageID model.Snowflake) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.MessageReactionsRemoveAll(ctx, channelID, messageID)
}

// MessageReactionsRemoveEmoji removes all reactions for a single emoji.
func (c *Client) MessageReactionsRemoveEmoji(ctx context.Context, channelID, messageID model.Snowflake, emoji model.ReactionEmoji) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.MessageReactionsRemoveEmoji(ctx, channelID, messageID, emoji)
}
