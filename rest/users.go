package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/maybeizen/goflux/model"
)

// CurrentUser retrieves the authenticated bot's own user object via
// GET /v1/users/@me.
func (c *Client) CurrentUser(ctx context.Context) (*model.User, error) {
	var user model.User
	if err := c.doJSON(ctx, http.MethodGet, "/users/@me", "/users/@me", "", nil, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// User retrieves a user by ID via GET /v1/users/{user_id}.
func (c *Client) User(ctx context.Context, userID model.Snowflake) (*model.User, error) {
	if userID == 0 {
		return nil, ErrInvalidID
	}
	var out model.User
	err := c.doJSON(ctx, http.MethodGet, "/users/{user_id}", "/users/"+userID.String(), "", nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UserProfile retrieves a user's profile via GET /v1/users/{target_id}/profile.
// If guildID is non-zero, guild-scoped profile data is requested.
func (c *Client) UserProfile(ctx context.Context, targetID, guildID model.Snowflake) (*model.UserProfile, error) {
	if targetID == 0 {
		return nil, ErrInvalidID
	}
	path := "/users/" + targetID.String() + "/profile"
	if guildID != 0 {
		q := url.Values{}
		q.Set("guild_id", guildID.String())
		path += "?" + q.Encode()
	}
	var out model.UserProfile
	err := c.doJSON(ctx, http.MethodGet, "/users/{target_id}/profile", path, "", nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UserChannels lists the authenticated bot's open DM channels via
// GET /v1/users/@me/channels.
func (c *Client) UserChannels(ctx context.Context) ([]model.Channel, error) {
	var out []model.Channel
	err := c.doJSON(ctx, http.MethodGet, "/users/@me/channels", "/users/@me/channels", "", nil, &out)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// UserChannelCreate opens or retrieves a DM channel with recipientID via
// POST /v1/users/@me/channels.
func (c *Client) UserChannelCreate(ctx context.Context, recipientID model.Snowflake) (*model.Channel, error) {
	if recipientID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Channel
	err := c.doJSON(
		ctx,
		http.MethodPost,
		"/users/@me/channels",
		"/users/@me/channels",
		"",
		model.CreatePrivateChannelParams{RecipientID: recipientID},
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CurrentApplication retrieves the authenticated bot's application metadata via
// GET /v1/applications/@me.
func (c *Client) CurrentApplication(ctx context.Context) (*model.Application, error) {
	var out model.Application
	err := c.doJSON(ctx, http.MethodGet, "/applications/@me", "/applications/@me", "", nil, &out)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// CurrentOAuth2Applications retrieves application metadata via
// GET /v1/oauth2/applications/@me (normalizing Fluxer's single-object or array
// union response into a slice).
func (c *Client) CurrentOAuth2Applications(ctx context.Context) ([]model.Application, error) {
	var raw json.RawMessage
	err := c.doJSON(ctx, http.MethodGet, "/oauth2/applications/@me", "/oauth2/applications/@me", "", nil, &raw)
	if err != nil {
		return nil, err
	}
	if len(raw) > 0 && raw[0] == '[' {
		var list []model.Application
		if err := json.Unmarshal(raw, &list); err != nil {
			return nil, err
		}
		return list, nil
	}
	var single model.Application
	if err := json.Unmarshal(raw, &single); err != nil {
		return nil, err
	}
	return []model.Application{single}, nil
}
