package rest

import (
	"context"
	"fmt"
	"net/http"

	"github.com/maybeizen/goflux/model"
)

// GuildRoles retrieves all roles for guildID via GET /v1/guilds/{guild_id}/roles.
func (c *Client) GuildRoles(ctx context.Context, guildID model.Snowflake) ([]model.Role, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out []model.Role
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/roles",
		"/guilds/"+guildID.String()+"/roles",
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// GuildRoleCreate creates a new role in guildID via
// POST /v1/guilds/{guild_id}/roles.
func (c *Client) GuildRoleCreate(ctx context.Context, guildID model.Snowflake, params model.CreateRoleParams) (*model.Role, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	if params.Name == "" {
		return nil, fmt.Errorf("rest: role name is required")
	}
	var out model.Role
	err := c.doJSON(
		ctx,
		http.MethodPost,
		"/guilds/{guild_id}/roles",
		"/guilds/"+guildID.String()+"/roles",
		guildID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildRoleEdit modifies an existing role via
// PATCH /v1/guilds/{guild_id}/roles/{role_id}.
func (c *Client) GuildRoleEdit(ctx context.Context, guildID, roleID model.Snowflake, params model.ModifyRoleParams) (*model.Role, error) {
	if guildID == 0 || roleID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Role
	err := c.doJSON(
		ctx,
		http.MethodPatch,
		"/guilds/{guild_id}/roles/{role_id}",
		"/guilds/"+guildID.String()+"/roles/"+roleID.String(),
		guildID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildRoleDelete deletes a role via
// DELETE /v1/guilds/{guild_id}/roles/{role_id}.
func (c *Client) GuildRoleDelete(ctx context.Context, guildID, roleID model.Snowflake) error {
	if guildID == 0 || roleID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/guilds/{guild_id}/roles/{role_id}",
		"/guilds/"+guildID.String()+"/roles/"+roleID.String(),
		guildID.String(),
		nil,
		nil,
	)
}

// GuildRolePositionsEdit updates role positions via
// PATCH /v1/guilds/{guild_id}/roles (returns 204 No Content in Fluxer).
func (c *Client) GuildRolePositionsEdit(ctx context.Context, guildID model.Snowflake, positions []model.RolePositionUpdate) error {
	if guildID == 0 {
		return ErrInvalidID
	}
	if len(positions) == 0 {
		return fmt.Errorf("rest: role positions list must not be empty")
	}
	for _, p := range positions {
		if p.ID == 0 {
			return ErrInvalidID
		}
	}
	return c.doJSON(
		ctx,
		http.MethodPatch,
		"/guilds/{guild_id}/roles",
		"/guilds/"+guildID.String()+"/roles",
		guildID.String(),
		positions,
		nil,
	)
}

// GuildMemberCurrentRoleAdd assigns a self-assignable role to the current bot
// member via PUT /v1/guilds/{guild_id}/members/@me/roles/{role_id}.
func (c *Client) GuildMemberCurrentRoleAdd(ctx context.Context, guildID, roleID model.Snowflake) error {
	if guildID == 0 || roleID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(
		ctx,
		http.MethodPut,
		"/guilds/{guild_id}/members/@me/roles/{role_id}",
		"/guilds/"+guildID.String()+"/members/@me/roles/"+roleID.String(),
		guildID.String(),
		nil,
		nil,
	)
}

// GuildMemberCurrentRoleRemove removes a self-assignable role from the current
// bot member via DELETE /v1/guilds/{guild_id}/members/@me/roles/{role_id}.
func (c *Client) GuildMemberCurrentRoleRemove(ctx context.Context, guildID, roleID model.Snowflake) error {
	if guildID == 0 || roleID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/guilds/{guild_id}/members/@me/roles/{role_id}",
		"/guilds/"+guildID.String()+"/members/@me/roles/"+roleID.String(),
		guildID.String(),
		nil,
		nil,
	)
}
