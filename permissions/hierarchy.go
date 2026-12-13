package permissions

import "github.com/maybeizen/goflux/model"

// CompareRoles compares two guild roles in hierarchy order.
// It returns >0 if a outranks b, <0 if b outranks a, and 0 if they are equal.
//
// Higher Position outranks lower Position. On equal Position, the smaller
// Snowflake ID (older role) outranks the larger ID.
func CompareRoles(a, b model.Role) int {
	if a.Position != b.Position {
		if a.Position > b.Position {
			return 1
		}
		return -1
	}
	if a.ID < b.ID {
		return 1
	}
	if a.ID > b.ID {
		return -1
	}
	return 0
}

// HighestRole returns the highest-ranking role in roles whose ID is present in
// memberRoleIDs. Returns (zero, false) if the member holds no matching roles.
func HighestRole(roles []model.Role, memberRoleIDs []model.Snowflake) (model.Role, bool) {
	if len(roles) == 0 || len(memberRoleIDs) == 0 {
		return model.Role{}, false
	}
	held := make(map[model.Snowflake]struct{}, len(memberRoleIDs))
	for _, id := range memberRoleIDs {
		held[id] = struct{}{}
	}
	var best model.Role
	found := false
	for _, r := range roles {
		if _, ok := held[r.ID]; !ok {
			continue
		}
		if !found || CompareRoles(r, best) > 0 {
			best = r
			found = true
		}
	}
	return best, found
}

// CanManageRole reports whether actor satisfies local permission and role
// hierarchy prerequisites to modify or assign target in guild.
//
// Note: Fluxer's server remains authoritative and enforces additional checks
// (such as managed or integration roles).
func CanManageRole(guild model.Guild, roles []model.Role, actor model.Member, target model.Role) bool {
	if target.ID == guild.ID {
		return false
	}
	if isOwner(guild, actor) {
		return true
	}
	if !Base(guild, roles, actor).Has(model.PermissionManageRoles) {
		return false
	}
	highest, ok := highestNonEveryoneRole(guild.ID, roles, actor.Roles)
	if !ok {
		return false
	}
	return CompareRoles(highest, target) > 0
}

// CanManageMember reports whether actor outranks target in guild's role
// hierarchy (a prerequisite for kick, ban, timeout, or nickname/role edits).
//
// Guild owners outrank all non-owner members, and no member can outrank the
// guild owner or themselves.
func CanManageMember(guild model.Guild, roles []model.Role, actor, target model.Member) bool {
	if isOwner(guild, target) {
		return false
	}
	if actor.User != nil && target.User != nil && actor.User.ID != 0 && actor.User.ID == target.User.ID {
		return false
	}
	if isOwner(guild, actor) {
		return true
	}
	actorTop, actorHas := highestNonEveryoneRole(guild.ID, roles, actor.Roles)
	if !actorHas {
		return false
	}
	targetTop, targetHas := highestNonEveryoneRole(guild.ID, roles, target.Roles)
	if !targetHas {
		return true
	}
	return CompareRoles(actorTop, targetTop) > 0
}

func highestNonEveryoneRole(guildID model.Snowflake, roles []model.Role, memberRoleIDs []model.Snowflake) (model.Role, bool) {
	if len(memberRoleIDs) == 0 {
		return model.Role{}, false
	}
	filtered := make([]model.Snowflake, 0, len(memberRoleIDs))
	for _, id := range memberRoleIDs {
		if id != guildID {
			filtered = append(filtered, id)
		}
	}
	return HighestRole(roles, filtered)
}
