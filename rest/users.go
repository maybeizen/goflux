package rest

import (
	"context"
	"net/http"

	"github.com/maybeizen/goflux/model"
)

// CurrentUser fetches the authenticated bot's own user object via
// GET /v1/users/@me.
func (c *Client) CurrentUser(ctx context.Context) (*model.User, error) {
	var user model.User
	if err := c.doJSON(ctx, http.MethodGet, "/users/@me", "/users/@me", "", nil, &user); err != nil {
		return nil, err
	}
	return &user, nil
}
