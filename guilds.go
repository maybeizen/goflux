package goflux

import (
	"context"
	"time"

	"github.com/maybeizen/goflux/model"
)

// Guild retrieves a guild by ID.
func (c *Client) Guild(ctx context.Context, guildID model.Snowflake) (*model.Guild, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.Guild(ctx, guildID)
}

// GuildEdit modifies a guild's settings.
func (c *Client) GuildEdit(ctx context.Context, guildID model.Snowflake, params model.ModifyGuildParams) (*model.Guild, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildEdit(ctx, guildID, params)
}

// UserGuilds retrieves guilds the authenticated bot belongs to.
func (c *Client) UserGuilds(ctx context.Context, params model.ListGuildsParams) ([]model.Guild, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.UserGuilds(ctx, params)
}

// GuildLeave leaves a guild.
func (c *Client) GuildLeave(ctx context.Context, guildID model.Snowflake) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.GuildLeave(ctx, guildID)
}

// GuildMember retrieves a single guild member.
func (c *Client) GuildMember(ctx context.Context, guildID, userID model.Snowflake) (*model.Member, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildMember(ctx, guildID, userID)
}

// GuildMembers retrieves a single page of guild members.
func (c *Client) GuildMembers(ctx context.Context, guildID model.Snowflake, params model.ListMembersParams) ([]model.Member, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildMembers(ctx, guildID, params)
}

// GuildMembersAll streams all members of guildID page-by-page.
func (c *Client) GuildMembersAll(ctx context.Context, guildID model.Snowflake, pageSize int, fn func(model.Member) error) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.GuildMembersAll(ctx, guildID, pageSize, fn)
}

// GuildMemberEdit modifies a guild member's properties.
func (c *Client) GuildMemberEdit(ctx context.Context, guildID, userID model.Snowflake, params model.ModifyMemberParams) (*model.Member, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildMemberEdit(ctx, guildID, userID, params)
}

// GuildMemberTimeout applies or clears a communication restriction on a member.
func (c *Client) GuildMemberTimeout(ctx context.Context, guildID, userID model.Snowflake, until *time.Time, reason string) (*model.Member, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildMemberTimeout(ctx, guildID, userID, until, reason)
}

// GuildMemberDelete kicks (removes) a member from guildID.
func (c *Client) GuildMemberDelete(ctx context.Context, guildID, userID model.Snowflake) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.GuildMemberDelete(ctx, guildID, userID)
}

// GuildMemberRoleAdd assigns roleID to userID in guildID.
func (c *Client) GuildMemberRoleAdd(ctx context.Context, guildID, userID, roleID model.Snowflake) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.GuildMemberRoleAdd(ctx, guildID, userID, roleID)
}

// GuildMemberRoleRemove removes roleID from userID in guildID.
func (c *Client) GuildMemberRoleRemove(ctx context.Context, guildID, userID, roleID model.Snowflake) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.GuildMemberRoleRemove(ctx, guildID, userID, roleID)
}

// GuildRoles retrieves all roles for guildID.
func (c *Client) GuildRoles(ctx context.Context, guildID model.Snowflake) ([]model.Role, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildRoles(ctx, guildID)
}

// GuildRoleCreate creates a new role in guildID.
func (c *Client) GuildRoleCreate(ctx context.Context, guildID model.Snowflake, params model.CreateRoleParams) (*model.Role, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildRoleCreate(ctx, guildID, params)
}

// GuildRoleEdit modifies an existing role in guildID.
func (c *Client) GuildRoleEdit(ctx context.Context, guildID, roleID model.Snowflake, params model.ModifyRoleParams) (*model.Role, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildRoleEdit(ctx, guildID, roleID, params)
}

// GuildRoleDelete deletes a role from guildID.
func (c *Client) GuildRoleDelete(ctx context.Context, guildID, roleID model.Snowflake) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.GuildRoleDelete(ctx, guildID, roleID)
}

// GuildBans retrieves all bans for guildID.
func (c *Client) GuildBans(ctx context.Context, guildID model.Snowflake) ([]model.Ban, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildBans(ctx, guildID)
}

// GuildBan retrieves a single ban record for userID in guildID.
func (c *Client) GuildBan(ctx context.Context, guildID, userID model.Snowflake) (*model.Ban, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildBan(ctx, guildID, userID)
}

// GuildBanCreate bans userID from guildID.
func (c *Client) GuildBanCreate(ctx context.Context, guildID, userID model.Snowflake, params model.CreateBanParams) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.GuildBanCreate(ctx, guildID, userID, params)
}

// GuildBanDelete unbans userID from guildID.
func (c *Client) GuildBanDelete(ctx context.Context, guildID, userID model.Snowflake) error {
	rc, err := c.restClient()
	if err != nil {
		return err
	}
	return rc.GuildBanDelete(ctx, guildID, userID)
}

// GuildAuditLogs retrieves guild audit log entries.
func (c *Client) GuildAuditLogs(ctx context.Context, guildID model.Snowflake, params model.ListAuditLogsParams) (*model.AuditLog, error) {
	rc, err := c.restClient()
	if err != nil {
		return nil, err
	}
	return rc.GuildAuditLogs(ctx, guildID, params)
}
