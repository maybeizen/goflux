package rest

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/maybeizen/goflux/model"
)

// PollAnswerVoters lists users who voted for answerID on a poll message via
// GET /v1/channels/{channel_id}/polls/{message_id}/answers/{answer_id}.
func (c *Client) PollAnswerVoters(ctx context.Context, channelID, messageID model.Snowflake, answerID int, params model.ListPollVotersParams) (*model.PollAnswerVoters, error) {
	if channelID == 0 || messageID == 0 {
		return nil, ErrInvalidID
	}
	if answerID <= 0 {
		return nil, fmt.Errorf("rest: poll answer ID must be positive")
	}
	q := url.Values{}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.After != 0 {
		q.Set("after", params.After.String())
	}
	path := "/channels/" + channelID.String() + "/polls/" + messageID.String() + "/answers/" + strconv.Itoa(answerID)
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var out model.PollAnswerVoters
	err := c.doJSON(ctx, http.MethodGet, "/channels/{channel_id}/polls/{message_id}/answers/{answer_id}", path, channelID.String(), nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// PollExpire immediately ends an active poll via
// POST /v1/channels/{channel_id}/polls/{message_id}/expire.
func (c *Client) PollExpire(ctx context.Context, channelID, messageID model.Snowflake) (*model.Message, error) {
	if channelID == 0 || messageID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Message
	err := c.doJSON(
		ctx,
		http.MethodPost,
		"/channels/{channel_id}/polls/{message_id}/expire",
		"/channels/"+channelID.String()+"/polls/"+messageID.String()+"/expire",
		channelID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ChannelFollow follows an announcement channel into targetChannelID via
// POST /v1/channels/{channel_id}/followers.
func (c *Client) ChannelFollow(ctx context.Context, channelID, targetChannelID model.Snowflake) (*model.FollowedChannel, error) {
	if channelID == 0 || targetChannelID == 0 {
		return nil, ErrInvalidID
	}
	var out model.FollowedChannel
	err := c.doJSON(
		ctx,
		http.MethodPost,
		"/channels/{channel_id}/followers",
		"/channels/"+channelID.String()+"/followers",
		channelID.String(),
		struct {
			WebhookChannelID model.Snowflake `json:"webhook_channel_id"`
		}{WebhookChannelID: targetChannelID},
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ChannelFollowerStats retrieves follower statistics for an announcement
// channel via GET /v1/channels/{channel_id}/follower-stats.
func (c *Client) ChannelFollowerStats(ctx context.Context, channelID model.Snowflake) (*model.ChannelFollowerStats, error) {
	if channelID == 0 {
		return nil, ErrInvalidID
	}
	var out model.ChannelFollowerStats
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/channels/{channel_id}/follower-stats",
		"/channels/"+channelID.String()+"/follower-stats",
		channelID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ChannelMessageAttachmentDelete deletes a single attachment from a message via
// DELETE /v1/channels/{channel_id}/messages/{message_id}/attachments/{attachment_id}.
func (c *Client) ChannelMessageAttachmentDelete(ctx context.Context, channelID, messageID, attachmentID model.Snowflake) error {
	if channelID == 0 || messageID == 0 || attachmentID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/channels/{channel_id}/messages/{message_id}/attachments/{attachment_id}",
		"/channels/"+channelID.String()+"/messages/"+messageID.String()+"/attachments/"+attachmentID.String(),
		channelID.String(),
		nil,
		nil,
	)
}

// AttachmentsRefreshURLs refreshes expired signed Fluxer attachment URLs via
// POST /v1/attachments/refresh-urls.
func (c *Client) AttachmentsRefreshURLs(ctx context.Context, attachmentURLs []string) ([]model.RefreshedAttachmentURL, error) {
	if len(attachmentURLs) == 0 {
		return nil, fmt.Errorf("rest: attachment_urls must not be empty")
	}
	var out model.RefreshAttachmentURLsResponse
	err := c.doJSON(
		ctx,
		http.MethodPost,
		"/attachments/refresh-urls",
		"/attachments/refresh-urls",
		"",
		struct {
			AttachmentURLs []string `json:"attachment_urls"`
		}{AttachmentURLs: attachmentURLs},
		&out,
	)
	if err != nil {
		return nil, err
	}
	return out.RefreshedURLs, nil
}

// ChannelSlowmode retrieves slowmode cooldown state for channelID via
// GET /v1/channels/{channel_id}/slowmode.
func (c *Client) ChannelSlowmode(ctx context.Context, channelID model.Snowflake) (*model.ChannelSlowmodeState, error) {
	if channelID == 0 {
		return nil, ErrInvalidID
	}
	var out model.ChannelSlowmodeState
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/channels/{channel_id}/slowmode",
		"/channels/"+channelID.String()+"/slowmode",
		channelID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
