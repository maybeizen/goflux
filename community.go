package goflux

import (
	"context"

	"github.com/maybeizen/goflux/model"
)

// ChannelWebhooks lists webhooks in channelID.
func (c *Client) ChannelWebhooks(ctx context.Context, channelID model.Snowflake) ([]model.Webhook, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.ChannelWebhooks(ctx, channelID)
}

// WebhookCreate creates a webhook in channelID.
func (c *Client) WebhookCreate(ctx context.Context, channelID model.Snowflake, params model.CreateWebhookParams) (*model.Webhook, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.WebhookCreate(ctx, channelID, params)
}

// GuildWebhooks lists all webhooks in guildID.
func (c *Client) GuildWebhooks(ctx context.Context, guildID model.Snowflake) ([]model.Webhook, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildWebhooks(ctx, guildID)
}

// Webhook retrieves a webhook by ID using bot authentication.
func (c *Client) Webhook(ctx context.Context, webhookID model.Snowflake) (*model.Webhook, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.Webhook(ctx, webhookID)
}

// WebhookEdit modifies a webhook using bot authentication.
func (c *Client) WebhookEdit(ctx context.Context, webhookID model.Snowflake, params model.ModifyWebhookParams) (*model.Webhook, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.WebhookEdit(ctx, webhookID, params)
}

// WebhookDelete deletes a webhook using bot authentication.
func (c *Client) WebhookDelete(ctx context.Context, webhookID model.Snowflake) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.WebhookDelete(ctx, webhookID)
}

// ChannelInvites lists active invites for channelID.
func (c *Client) ChannelInvites(ctx context.Context, channelID model.Snowflake) ([]model.Invite, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.ChannelInvites(ctx, channelID)
}

// ChannelInviteCreate creates a new invite for channelID.
func (c *Client) ChannelInviteCreate(ctx context.Context, channelID model.Snowflake, params model.CreateInviteParams) (*model.Invite, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.ChannelInviteCreate(ctx, channelID, params)
}

// GuildInvites lists all active invites for guildID.
func (c *Client) GuildInvites(ctx context.Context, guildID model.Snowflake) ([]model.Invite, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildInvites(ctx, guildID)
}

// Invite retrieves public information about an invite code.
func (c *Client) Invite(ctx context.Context, code string) (*model.Invite, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.Invite(ctx, code)
}

// InviteDelete revokes an invite by code.
func (c *Client) InviteDelete(ctx context.Context, code string) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.InviteDelete(ctx, code)
}

// GuildEmojis lists all custom emojis in guildID.
func (c *Client) GuildEmojis(ctx context.Context, guildID model.Snowflake) ([]model.GuildEmoji, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildEmojis(ctx, guildID)
}

// GuildEmojiCreate creates a custom guild emoji.
func (c *Client) GuildEmojiCreate(ctx context.Context, guildID model.Snowflake, params model.CreateGuildEmojiParams) (*model.GuildEmoji, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildEmojiCreate(ctx, guildID, params)
}

// GuildEmojiEdit renames a custom guild emoji.
func (c *Client) GuildEmojiEdit(ctx context.Context, guildID, emojiID model.Snowflake, params model.ModifyGuildEmojiParams) (*model.GuildEmoji, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildEmojiEdit(ctx, guildID, emojiID, params)
}

// GuildEmojiDelete deletes a custom guild emoji.
func (c *Client) GuildEmojiDelete(ctx context.Context, guildID, emojiID model.Snowflake, purge bool) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.GuildEmojiDelete(ctx, guildID, emojiID, purge)
}

// GuildStickers lists all custom stickers in guildID.
func (c *Client) GuildStickers(ctx context.Context, guildID model.Snowflake) ([]model.GuildSticker, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildStickers(ctx, guildID)
}

// GuildStickerCreate creates a custom guild sticker.
func (c *Client) GuildStickerCreate(ctx context.Context, guildID model.Snowflake, params model.CreateGuildStickerParams) (*model.GuildSticker, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildStickerCreate(ctx, guildID, params)
}

// GuildStickerEdit updates a custom guild sticker.
func (c *Client) GuildStickerEdit(ctx context.Context, guildID, stickerID model.Snowflake, params model.ModifyGuildStickerParams) (*model.GuildSticker, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildStickerEdit(ctx, guildID, stickerID, params)
}

// GuildStickerDelete deletes a custom guild sticker.
func (c *Client) GuildStickerDelete(ctx context.Context, guildID, stickerID model.Snowflake, purge bool) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.GuildStickerDelete(ctx, guildID, stickerID, purge)
}
