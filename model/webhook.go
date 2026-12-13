package model

import "fmt"

// WebhookType identifies the Fluxer webhook type (OpenAPI 3.1.0 WebhookType).
type WebhookType int32

const (
	// WebhookTypeIncoming is a standard incoming webhook that posts messages.
	WebhookTypeIncoming WebhookType = 1
	// WebhookTypeChannelFollower is a channel follower webhook.
	WebhookTypeChannelFollower WebhookType = 2
)

// WebhookSourceGuild is the minimal guild reference on channel-follower webhooks.
type WebhookSourceGuild struct {
	ID   Snowflake `json:"id"`
	Name string    `json:"name"`
	Icon *string   `json:"icon,omitempty"`
}

// WebhookSourceChannel is the minimal channel reference on channel-follower webhooks.
type WebhookSourceChannel struct {
	ID   Snowflake `json:"id"`
	Name string    `json:"name"`
}

// Webhook represents a Fluxer webhook (OpenAPI 3.1.0 WebhookResponse /
// WebhookCreateResponse / WebhookTokenResponse).
//
// Token is a sensitive credential and is redacted by String and GoString.
type Webhook struct {
	ID            Snowflake             `json:"id"`
	Type          WebhookType           `json:"type"`
	GuildID       Snowflake             `json:"guild_id"`
	ChannelID     Snowflake             `json:"channel_id"`
	Name          string                `json:"name"`
	Avatar        *string               `json:"avatar,omitempty"`
	Token         string                `json:"token,omitempty"`
	User          *User                 `json:"user,omitempty"`
	SourceGuild   *WebhookSourceGuild   `json:"source_guild,omitempty"`
	SourceChannel *WebhookSourceChannel `json:"source_channel,omitempty"`
}

// String formats Webhook for diagnostics while redacting Token.
func (w Webhook) String() string {
	tok := ""
	if w.Token != "" {
		tok = "[REDACTED]"
	}
	return fmt.Sprintf("Webhook{ID:%s Type:%d GuildID:%s ChannelID:%s Name:%q Token:%s}",
		w.ID, w.Type, w.GuildID, w.ChannelID, w.Name, tok)
}

// GoString formats Webhook for %#v diagnostics while redacting Token.
func (w Webhook) GoString() string {
	return w.String()
}

// CreateWebhookParams is the JSON body for POST /v1/channels/{channel_id}/webhooks.
type CreateWebhookParams struct {
	Name   string           `json:"name"`
	Avatar Nullable[string] `json:"avatar,omitzero"`
}

// ModifyWebhookParams is the JSON body for PATCH /v1/webhooks/{webhook_id}
// (bot-authenticated; supports moving the webhook to another channel).
type ModifyWebhookParams struct {
	Name      Optional[string]    `json:"name,omitzero"`
	Avatar    Nullable[string]    `json:"avatar,omitzero"`
	ChannelID Optional[Snowflake] `json:"channel_id,omitzero"`
}

// ModifyWebhookTokenParams is the JSON body for PATCH /v1/webhooks/{webhook_id}/{token}
// (webhook-token-authenticated; cannot change channel_id).
type ModifyWebhookTokenParams struct {
	Name   Optional[string] `json:"name,omitzero"`
	Avatar Nullable[string] `json:"avatar,omitzero"`
}

// ExecuteWebhookParams is the payload for POST /v1/webhooks/{webhook_id}/{token}.
// Query-level options (Wait, ThreadID) are excluded from JSON via `json:"-"`.
type ExecuteWebhookParams struct {
	// Wait instructs Fluxer to return the created *Message (200) instead of an
	// empty response (204).
	Wait bool `json:"-"`

	// ThreadID optionally targets a thread within the webhook's channel.
	ThreadID Snowflake `json:"-"`

	Content          string               `json:"content,omitempty"`
	Username         Nullable[string]     `json:"username,omitzero"`
	AvatarURL        Nullable[string]     `json:"avatar_url,omitzero"`
	TTS              bool                 `json:"tts,omitempty"`
	Embeds           []Embed              `json:"embeds,omitempty"`
	AllowedMentions  *AllowedMentions     `json:"allowed_mentions,omitempty"`
	Flags            MessageFlags         `json:"flags,omitempty"`
	Nonce            string               `json:"nonce,omitempty"`
	StickerIDs       []Snowflake          `json:"sticker_ids,omitempty"`
	MessageReference *MessageReference    `json:"message_reference,omitempty"`
	Attachments      []AttachmentMetadata `json:"attachments,omitempty"`
	ThreadName       string               `json:"thread_name,omitempty"`
	AppliedTags      []Snowflake          `json:"applied_tags,omitempty"`
}

// EditWebhookMessageParams is the JSON body for
// PATCH /v1/webhooks/{webhook_id}/{token}/messages/{message_id}.
type EditWebhookMessageParams struct {
	ThreadID        Snowflake                 `json:"-"`
	Content         Nullable[string]          `json:"content,omitzero"`
	Embeds          Optional[[]Embed]         `json:"embeds,omitzero"`
	Flags           Optional[MessageFlags]    `json:"flags,omitzero"`
	AllowedMentions Nullable[AllowedMentions] `json:"allowed_mentions,omitzero"`
}
