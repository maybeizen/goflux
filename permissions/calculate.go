// Package permissions provides pure, offline effective permission calculation
// and role hierarchy helpers for Fluxer guilds and channels.
//
// All functions operate exclusively on caller-supplied model values without
// network I/O or internal caching. Local calculations are advisory; Fluxer's
// server remains the final authority on authorization.
package permissions

import "github.com/maybeizen/goflux/model"

// Base computes a member's base guild-level permissions from guild ownership,
// the @everyone role (role.ID == guild.ID), and all roles assigned to member.
//
// Guild owners and members with PermissionAdministrator receive
// model.PermissionAll. Unknown permission bits present on roles are preserved
// for non-administrator members.
func Base(guild model.Guild, roles []model.Role, member model.Member) model.Permissions {
	if isOwner(guild, member) {
		return model.PermissionAll
	}

	roleByID := make(map[model.Snowflake]model.Role, len(roles))
	for _, r := range roles {
		roleByID[r.ID] = r
	}

	var perms model.Permissions
	if everyone, ok := roleByID[guild.ID]; ok {
		perms |= everyone.Permissions
	}
	for _, rid := range member.Roles {
		if r, ok := roleByID[rid]; ok {
			perms |= r.Permissions
		}
	}

	if perms.Has(model.PermissionAdministrator) {
		return model.PermissionAll
	}
	return perms
}

// Channel computes a member's effective permissions in a channel by combining
// Base guild permissions with channel permission overwrites in canonical
// precedence order:
//  1. @everyone overwrite (ID == guild.ID)
//  2. Combined member role overwrites (role allows override role denies)
//  3. Member-specific overwrite (ID == member.User.ID)
//
// Guild owners and administrators bypass channel overwrites and receive
// model.PermissionAll.
func Channel(
	guild model.Guild,
	roles []model.Role,
	member model.Member,
	overwrites []model.PermissionOverwrite,
) model.Permissions {
	perms := Base(guild, roles, member)
	if perms.Has(model.PermissionAdministrator) {
		return model.PermissionAll
	}

	// 1. @everyone channel overwrite.
	for _, ow := range overwrites {
		if ow.Type == model.PermissionOverwriteTypeRole && ow.ID == guild.ID {
			perms = (perms &^ ow.Deny) | ow.Allow
			break
		}
	}

	// 2. Role-specific channel overwrites (excluding @everyone).
	if len(member.Roles) > 0 {
		memberRoles := make(map[model.Snowflake]struct{}, len(member.Roles))
		for _, rid := range member.Roles {
			if rid != guild.ID {
				memberRoles[rid] = struct{}{}
			}
		}
		var roleDeny, roleAllow model.Permissions
		for _, ow := range overwrites {
			if ow.Type == model.PermissionOverwriteTypeRole {
				if _, ok := memberRoles[ow.ID]; ok {
					roleDeny |= ow.Deny
					roleAllow |= ow.Allow
				}
			}
		}
		perms = (perms &^ roleDeny) | roleAllow
	}

	// 3. Member-specific channel overwrite.
	if member.User != nil && member.User.ID != 0 {
		for _, ow := range overwrites {
			if ow.Type == model.PermissionOverwriteTypeMember && ow.ID == member.User.ID {
				perms = (perms &^ ow.Deny) | ow.Allow
				break
			}
		}
	}

	return perms
}

func isOwner(guild model.Guild, member model.Member) bool {
	return guild.OwnerID != 0 && member.User != nil && member.User.ID == guild.OwnerID
}
