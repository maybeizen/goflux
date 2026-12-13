package rest

import (
	"context"
	"net/http"

	"github.com/maybeizen/goflux/model"
)

// ChannelMessageSend creates a text message in channelID via
// POST /v1/channels/{channel_id}/messages.
//
// Fluxer returns HTTP 200 (MessageResponseSchema) on success. Phase 1A supports
// JSON text creation with Content, TTS, Flags, and Nonce; embeds, attachments,
// polls, stickers, and replies are deferred to Phase 1B.
func (c *Client) ChannelMessageSend(
	ctx context.Context,
	channelID model.Snowflake,
	params model.CreateMessageParams,
) (*model.Message, error) {
	if channelID.IsZero() {
		return nil, ErrInvalidID
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	idStr := channelID.String()
	var msg model.Message
	if err := c.doJSON(
		ctx,
		http.MethodPost,
		"/channels/{channel_id}/messages",
		"/channels/"+idStr+"/messages",
		idStr,
		params,
		&msg,
	); err != nil {
		return nil, err
	}
	return &msg, nil
}
