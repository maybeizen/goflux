package rest

import (
	"context"
	"net/http"

	"github.com/maybeizen/goflux/model"
)

// GatewayBot retrieves the recommended Gateway WebSocket URL and shard count
// for the authenticated bot via GET /v1/gateway/bot.
func (c *Client) GatewayBot(ctx context.Context) (*model.GatewayBot, error) {
	var resp model.GatewayBot
	if err := c.doJSON(ctx, http.MethodGet, "/gateway/bot", "/gateway/bot", "", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
