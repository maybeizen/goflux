package rest

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/maybeizen/goflux/model"
)

// ErrInvalidMessageBatch is returned when ChannelMessagesBulkDelete receives an
// empty slice or a slice containing a zero Snowflake.
var ErrInvalidMessageBatch = errors.New("rest: bulk delete requires at least one non-zero message ID")

// ChannelMessage fetches a single message by ID via
// GET /v1/channels/{channel_id}/messages/{message_id}.
func (c *Client) ChannelMessage(ctx context.Context, channelID, messageID model.Snowflake) (*model.Message, error) {
	if channelID.IsZero() || messageID.IsZero() {
		return nil, ErrInvalidID
	}
	chStr := channelID.String()
	var msg model.Message
	if err := c.doJSON(
		ctx,
		http.MethodGet,
		"/channels/{channel_id}/messages/{message_id}",
		"/channels/"+chStr+"/messages/"+messageID.String(),
		chStr,
		nil,
		&msg,
	); err != nil {
		return nil, err
	}
	return &msg, nil
}

// ChannelMessages retrieves message history for channelID via
// GET /v1/channels/{channel_id}/messages with optional cursor pagination
// (Limit, Before, After, Around, WithSaved).
func (c *Client) ChannelMessages(
	ctx context.Context,
	channelID model.Snowflake,
	params model.ListMessagesParams,
) ([]model.Message, error) {
	if channelID.IsZero() {
		return nil, ErrInvalidID
	}
	chStr := channelID.String()
	q := url.Values{}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if !params.Before.IsZero() {
		q.Set("before", params.Before.String())
	}
	if !params.After.IsZero() {
		q.Set("after", params.After.String())
	}
	if !params.Around.IsZero() {
		q.Set("around", params.Around.String())
	}
	if v, ok := params.WithSaved.Value(); ok {
		q.Set("with_saved", strconv.FormatBool(v))
	}

	path := "/channels/" + chStr + "/messages"
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}

	var msgs []model.Message
	if err := c.doJSON(
		ctx,
		http.MethodGet,
		"/channels/{channel_id}/messages",
		path,
		chStr,
		nil,
		&msgs,
	); err != nil {
		return nil, err
	}
	return msgs, nil
}

// ChannelMessageSend creates a message in channelID via
// POST /v1/channels/{channel_id}/messages using application/json.
//
// Fluxer returns HTTP 200 (MessageResponseSchema) on success. Supports text
// content, embeds, replies (MessageReference), AllowedMentions, TTS, Flags,
// and Nonce. To upload file attachments, use ChannelMessageSendWithFiles.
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

// ChannelMessageSendWithFiles creates a message with one or more streamed file
// attachments via multipart/form-data POST /v1/channels/{channel_id}/messages.
//
// If files is empty, it delegates to ChannelMessageSend. When files are
// provided and params.Attachments is empty, attachment metadata entries
// (0..len(files)-1) are populated automatically from files.
func (c *Client) ChannelMessageSendWithFiles(
	ctx context.Context,
	channelID model.Snowflake,
	params model.CreateMessageParams,
	files []File,
) (*model.Message, error) {
	if len(files) == 0 {
		return c.ChannelMessageSend(ctx, channelID, params)
	}
	if channelID.IsZero() {
		return nil, ErrInvalidID
	}
	if err := validateFiles(files); err != nil {
		return nil, err
	}
	if len(params.Attachments) == 0 {
		params.Attachments = buildAttachmentMetadata(files)
	}
	idStr := channelID.String()
	var msg model.Message
	if err := c.doMultipart(
		ctx,
		http.MethodPost,
		"/channels/{channel_id}/messages",
		"/channels/"+idStr+"/messages",
		idStr,
		params,
		files,
		&msg,
	); err != nil {
		return nil, err
	}
	return &msg, nil
}

// ChannelMessageEdit edits an existing message via
// PATCH /v1/channels/{channel_id}/messages/{message_id}.
func (c *Client) ChannelMessageEdit(
	ctx context.Context,
	channelID, messageID model.Snowflake,
	params model.EditMessageParams,
) (*model.Message, error) {
	if channelID.IsZero() || messageID.IsZero() {
		return nil, ErrInvalidID
	}
	chStr := channelID.String()
	var msg model.Message
	if err := c.doJSON(
		ctx,
		http.MethodPatch,
		"/channels/{channel_id}/messages/{message_id}",
		"/channels/"+chStr+"/messages/"+messageID.String(),
		chStr,
		params,
		&msg,
	); err != nil {
		return nil, err
	}
	return &msg, nil
}

// ChannelMessageEditWithFiles edits a message while streaming new file
// attachments via multipart/form-data
// PATCH /v1/channels/{channel_id}/messages/{message_id}.
func (c *Client) ChannelMessageEditWithFiles(
	ctx context.Context,
	channelID, messageID model.Snowflake,
	params model.EditMessageParams,
	files []File,
) (*model.Message, error) {
	if len(files) == 0 {
		return c.ChannelMessageEdit(ctx, channelID, messageID, params)
	}
	if channelID.IsZero() || messageID.IsZero() {
		return nil, ErrInvalidID
	}
	if err := validateFiles(files); err != nil {
		return nil, err
	}
	if !params.Attachments.IsSet() {
		params.Attachments = model.Some(buildAttachmentMetadata(files))
	}
	chStr := channelID.String()
	var msg model.Message
	if err := c.doMultipart(
		ctx,
		http.MethodPatch,
		"/channels/{channel_id}/messages/{message_id}",
		"/channels/"+chStr+"/messages/"+messageID.String(),
		chStr,
		params,
		files,
		&msg,
	); err != nil {
		return nil, err
	}
	return &msg, nil
}

// ChannelMessageDelete deletes a single message via
// DELETE /v1/channels/{channel_id}/messages/{message_id}.
func (c *Client) ChannelMessageDelete(ctx context.Context, channelID, messageID model.Snowflake) error {
	if channelID.IsZero() || messageID.IsZero() {
		return ErrInvalidID
	}
	chStr := channelID.String()
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/channels/{channel_id}/messages/{message_id}",
		"/channels/"+chStr+"/messages/"+messageID.String(),
		chStr,
		nil,
		nil,
	)
}

// ChannelMessagesBulkDelete deletes multiple messages in one request via
// POST /v1/channels/{channel_id}/messages/bulk-delete.
func (c *Client) ChannelMessagesBulkDelete(ctx context.Context, channelID model.Snowflake, messageIDs []model.Snowflake) error {
	if channelID.IsZero() {
		return ErrInvalidID
	}
	if len(messageIDs) == 0 {
		return ErrInvalidMessageBatch
	}
	for _, id := range messageIDs {
		if id.IsZero() {
			return ErrInvalidMessageBatch
		}
	}
	chStr := channelID.String()
	return c.doJSON(
		ctx,
		http.MethodPost,
		"/channels/{channel_id}/messages/bulk-delete",
		"/channels/"+chStr+"/messages/bulk-delete",
		chStr,
		model.BulkDeleteMessagesParams{MessageIDs: messageIDs},
		nil,
	)
}

// ChannelMessageCrosspost publishes an announcement channel message to
// following channels via
// POST /v1/channels/{channel_id}/messages/{message_id}/crosspost.
func (c *Client) ChannelMessageCrosspost(ctx context.Context, channelID, messageID model.Snowflake) (*model.Message, error) {
	if channelID.IsZero() || messageID.IsZero() {
		return nil, ErrInvalidID
	}
	chStr := channelID.String()
	var msg model.Message
	if err := c.doJSON(
		ctx,
		http.MethodPost,
		"/channels/{channel_id}/messages/{message_id}/crosspost",
		"/channels/"+chStr+"/messages/"+messageID.String()+"/crosspost",
		chStr,
		nil,
		&msg,
	); err != nil {
		return nil, err
	}
	return &msg, nil
}

// ChannelMessagesPinned retrieves paginated pinned messages via Fluxer's
// GET /v1/channels/{channel_id}/messages/pins endpoint.
func (c *Client) ChannelMessagesPinned(
	ctx context.Context,
	channelID model.Snowflake,
	params model.ListPinsParams,
) (*model.ChannelPinsPage, error) {
	if channelID.IsZero() {
		return nil, ErrInvalidID
	}
	chStr := channelID.String()
	q := url.Values{}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.Before != nil {
		q.Set("before", params.Before.UTC().Format(time.RFC3339Nano))
	}
	if v, ok := params.WithSaved.Value(); ok {
		q.Set("with_saved", strconv.FormatBool(v))
	}
	path := "/channels/" + chStr + "/messages/pins"
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var page model.ChannelPinsPage
	if err := c.doJSON(
		ctx,
		http.MethodGet,
		"/channels/{channel_id}/messages/pins",
		path,
		chStr,
		nil,
		&page,
	); err != nil {
		return nil, err
	}
	return &page, nil
}

// ChannelMessagePin pins a message in channelID via
// PUT /v1/channels/{channel_id}/pins/{message_id}.
func (c *Client) ChannelMessagePin(ctx context.Context, channelID, messageID model.Snowflake) error {
	if channelID.IsZero() || messageID.IsZero() {
		return ErrInvalidID
	}
	chStr := channelID.String()
	return c.doJSON(
		ctx,
		http.MethodPut,
		"/channels/{channel_id}/pins/{message_id}",
		"/channels/"+chStr+"/pins/"+messageID.String(),
		chStr,
		nil,
		nil,
	)
}

// ChannelMessageUnpin removes a pinned message via
// DELETE /v1/channels/{channel_id}/pins/{message_id}.
func (c *Client) ChannelMessageUnpin(ctx context.Context, channelID, messageID model.Snowflake) error {
	if channelID.IsZero() || messageID.IsZero() {
		return ErrInvalidID
	}
	chStr := channelID.String()
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/channels/{channel_id}/pins/{message_id}",
		"/channels/"+chStr+"/pins/"+messageID.String(),
		chStr,
		nil,
		nil,
	)
}

// ChannelTyping triggers a typing indicator in channelID via
// POST /v1/channels/{channel_id}/typing.
func (c *Client) ChannelTyping(ctx context.Context, channelID model.Snowflake) error {
	if channelID.IsZero() {
		return ErrInvalidID
	}
	chStr := channelID.String()
	return c.doJSON(
		ctx,
		http.MethodPost,
		"/channels/{channel_id}/typing",
		"/channels/"+chStr+"/typing",
		chStr,
		nil,
		nil,
	)
}
