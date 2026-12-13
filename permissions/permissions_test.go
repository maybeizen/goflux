package permissions_test

import (
	"testing"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/permissions"
)

func TestBaseAndChannelPermissions(t *testing.T) {
	guild := model.Guild{ID: 100, OwnerID: 1}
	everyone := model.Role{
		ID:          100,
		Name:        "@everyone",
		Position:    0,
		Permissions: model.PermissionViewChannel | model.PermissionSendMessages,
	}
	mod := model.Role{
		ID:          200,
		Name:        "Mod",
		Position:    2,
		Permissions: model.PermissionKickMembers | model.PermissionManageMessages | model.Permissions(1<<62),
	}
	admin := model.Role{
		ID:          300,
		Name:        "Admin",
		Position:    3,
		Permissions: model.PermissionAdministrator,
	}
	roles := []model.Role{everyone, mod, admin}

	// Owner gets PermissionAll and bypasses channel overwrites.
	owner := model.Member{User: &model.User{ID: 1}}
	denyAll := []model.PermissionOverwrite{
		{ID: 100, Type: model.PermissionOverwriteTypeRole, Deny: model.PermissionAll},
		{ID: 1, Type: model.PermissionOverwriteTypeMember, Deny: model.PermissionAll},
	}
	if got := permissions.Channel(guild, roles, owner, denyAll); !got.Equal(model.PermissionAll) {
		t.Fatalf("owner perms = %v, want PermissionAll", got)
	}

	// Admin gets PermissionAll and bypasses channel overwrites.
	adminMember := model.Member{User: &model.User{ID: 2}, Roles: []model.Snowflake{300}}
	if got := permissions.Channel(guild, roles, adminMember, denyAll); !got.Equal(model.PermissionAll) {
		t.Fatalf("admin perms = %v, want PermissionAll", got)
	}

	// Regular mod preserves unknown bits and respects overwrite precedence:
	// @everyone deny SendMessages -> role allow SendMessages (overrides role deny) -> member deny ManageMessages + allow PinMessages.
	modMember := model.Member{User: &model.User{ID: 3}, Roles: []model.Snowflake{100, 200}}
	overwrites := []model.PermissionOverwrite{
		{ID: 100, Type: model.PermissionOverwriteTypeRole, Deny: model.PermissionSendMessages},
		{ID: 200, Type: model.PermissionOverwriteTypeRole, Allow: model.PermissionSendMessages, Deny: model.PermissionSendMessages},
		{ID: 3, Type: model.PermissionOverwriteTypeMember, Deny: model.PermissionManageMessages, Allow: model.PermissionPinMessages},
	}
	got := permissions.Channel(guild, roles, modMember, overwrites)
	if !got.HasAll(model.PermissionViewChannel, model.PermissionSendMessages, model.PermissionKickMembers, model.PermissionPinMessages) {
		t.Fatalf("missing expected effective perms: %v", got)
	}
	if got.Has(model.PermissionManageMessages) {
		t.Fatalf("expected member deny ManageMessages to apply: %v", got)
	}
	if !got.UnknownBits().Equal(model.Permissions(1 << 62)) {
		t.Fatalf("unknown bit lost: %v", got.UnknownBits())
	}
}

func TestRoleHierarchyAndManagementHelpers(t *testing.T) {
	guild := model.Guild{ID: 100, OwnerID: 1}
	everyone := model.Role{ID: 100, Position: 0}
	rLow := model.Role{ID: 200, Position: 1, Permissions: model.PermissionManageRoles}
	rTieOlder := model.Role{ID: 250, Position: 2, Permissions: model.PermissionManageRoles}
	rTieNewer := model.Role{ID: 260, Position: 2, Permissions: model.PermissionManageRoles}
	rHigh := model.Role{ID: 300, Position: 5, Permissions: model.PermissionManageRoles}
	roles := []model.Role{everyone, rLow, rTieOlder, rTieNewer, rHigh}

	// CompareRoles: position first, then lower ID tie-breaker, then equal.
	if permissions.CompareRoles(rHigh, rLow) <= 0 || permissions.CompareRoles(rLow, rHigh) >= 0 {
		t.Fatal("position comparison failed")
	}
	if permissions.CompareRoles(rTieOlder, rTieNewer) <= 0 || permissions.CompareRoles(rTieNewer, rTieOlder) >= 0 {
		t.Fatal("tie-breaker ID comparison failed")
	}
	if permissions.CompareRoles(rLow, rLow) != 0 {
		t.Fatal("equal role comparison should be 0")
	}

	// HighestRole edge cases.
	if _, ok := permissions.HighestRole(nil, []model.Snowflake{200}); ok {
		t.Fatal("expected false for empty roles")
	}
	if _, ok := permissions.HighestRole(roles, []model.Snowflake{999}); ok {
		t.Fatal("expected false when no role matches")
	}
	top, ok := permissions.HighestRole(roles, []model.Snowflake{200, 260, 250})
	if !ok || top.ID != 250 {
		t.Fatalf("HighestRole = %+v, %v; want ID 250", top, ok)
	}

	// CanManageRole.
	owner := model.Member{User: &model.User{ID: 1}}
	if permissions.CanManageRole(guild, roles, owner, everyone) {
		t.Fatal("cannot manage @everyone role")
	}
	if !permissions.CanManageRole(guild, roles, owner, rHigh) {
		t.Fatal("owner should manage any non-@everyone role")
	}

	noPerm := model.Member{User: &model.User{ID: 2}, Roles: []model.Snowflake{100}}
	if permissions.CanManageRole(guild, roles, noPerm, rLow) {
		t.Fatal("member without ManageRoles cannot manage role")
	}

	// Member with ManageRoles via @everyone but no other matching roles.
	everyoneWithPerm := []model.Role{{ID: 100, Position: 0, Permissions: model.PermissionManageRoles}, rLow}
	noAssignedRoles := model.Member{User: &model.User{ID: 3}}
	if permissions.CanManageRole(guild, everyoneWithPerm, noAssignedRoles, rLow) {
		t.Fatal("member with no assigned roles cannot outrank rLow")
	}

	mod := model.Member{User: &model.User{ID: 4}, Roles: []model.Snowflake{250}}
	if !permissions.CanManageRole(guild, roles, mod, rLow) {
		t.Fatal("higher role should manage lower role")
	}
	if permissions.CanManageRole(guild, roles, mod, rHigh) {
		t.Fatal("lower role should not manage higher role")
	}

	// CanManageMember.
	targetOwner := model.Member{User: &model.User{ID: 1}}
	targetHigh := model.Member{User: &model.User{ID: 5}, Roles: []model.Snowflake{300}}
	targetLow := model.Member{User: &model.User{ID: 6}, Roles: []model.Snowflake{200}}
	targetNoRoles := model.Member{User: &model.User{ID: 7}}

	if permissions.CanManageMember(guild, roles, mod, targetOwner) {
		t.Fatal("no member can manage guild owner")
	}
	if permissions.CanManageMember(guild, roles, mod, mod) {
		t.Fatal("member cannot manage themselves")
	}
	if !permissions.CanManageMember(guild, roles, owner, targetHigh) {
		t.Fatal("owner can manage any other member")
	}
	if permissions.CanManageMember(guild, roles, noAssignedRoles, targetLow) {
		t.Fatal("actor without roles cannot manage member")
	}
	onlyEveryone := model.Member{User: &model.User{ID: 8}, Roles: []model.Snowflake{100}}
	if permissions.CanManageMember(guild, roles, onlyEveryone, targetNoRoles) {
		t.Fatal("@everyone role must not outrank a roleless target")
	}
	if !permissions.CanManageMember(guild, roles, mod, targetNoRoles) {
		t.Fatal("actor with role outranks member with no roles")
	}
	if !permissions.CanManageMember(guild, roles, mod, targetLow) {
		t.Fatal("mod should outrank targetLow")
	}
	if permissions.CanManageMember(guild, roles, mod, targetHigh) {
		t.Fatal("mod should not outrank targetHigh")
	}
}
