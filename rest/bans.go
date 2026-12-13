package rest

import (
	"context"
	"fmt"
	"net/http"

	"github.com/maybeizen/goflux/model"
)

// GuildBans retrieves all bans for guildID via GET /v1/guilds/{guild_id}/bans.
func (c *Client) GuildBans(ctx context.Context, guildID model.Snowflake) ([]model.Ban, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out []model.Ban
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/bans",
		"/guilds/"+guildID.String()+"/bans",
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GuildBan retrieves a single ban record via
// GET /v1/guilds/{guild_id}/bans/{user_id}.
func (c *Client) GuildBan(ctx context.Context, guildID, userID model.Snowflake) (*model.Ban, error) {
	if guildID == 0 || userID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Ban
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/bans/{user_id}",
		"/guilds/"+guildID.String()+"/bans/"+userID.String(),
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildBanCreate bans userID from guildID via
// PUT /v1/guilds/{guild_id}/bans/{user_id}.
func (c *Client) GuildBanCreate(ctx context.Context, guildID, userID model.Snowflake, params model.CreateBanParams) error {
	if guildID == 0 || userID == 0 {
		return ErrInvalidID
	}
	if days, ok := params.DeleteMessageDays.Value(); ok && (days < 0 || days > 7) {
		return fmt.Errorf("rest: delete_message_days %d out of range [0, 7]", days)
	}
	if secs, ok := params.DeleteMessageSeconds.Value(); ok && (secs < 0 || secs > 604800) {
		return fmt.Errorf("rest: delete_message_seconds %d out of range [0, 604800]", secs)
	}
	return c.doJSON(
		ctx,
		http.MethodPut,
		"/guilds/{guild_id}/bans/{user_id}",
		"/guilds/"+guildID.String()+"/bans/"+userID.String(),
		guildID.String(),
		params,
		nil,
	)
}

// GuildBanDelete unbans userID from guildID via
// DELETE /v1/guilds/{guild_id}/bans/{user_id}.
func (c *Client) GuildBanDelete(ctx context.Context, guildID, userID model.Snowflake) error {
	if guildID == 0 || userID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/guilds/{guild_id}/bans/{user_id}",
		"/guilds/"+guildID.String()+"/bans/"+userID.String(),
		guildID.String(),
		nil,
		nil,
	)
}
