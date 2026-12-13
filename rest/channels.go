package rest

import (
	"context"
	"net/http"

	"github.com/maybeizen/goflux/model"
)

// Channel fetches a single channel by ID via GET /v1/channels/{channel_id}.
func (c *Client) Channel(ctx context.Context, channelID model.Snowflake) (*model.Channel, error) {
	if channelID.IsZero() {
		return nil, ErrInvalidID
	}
	idStr := channelID.String()
	var ch model.Channel
	if err := c.doJSON(ctx, http.MethodGet, "/channels/{channel_id}", "/channels/"+idStr, idStr, nil, &ch); err != nil {
		return nil, err
	}
	return &ch, nil
}
