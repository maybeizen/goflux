// Command effective-permissions demonstrates pure, offline channel permission
// calculation and role hierarchy checks without network I/O.
package main

import (
	"fmt"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/permissions"
)

func main() {
	guild := model.Guild{ID: 100, OwnerID: 1}
	roles := []model.Role{
		{ID: 100, Name: "@everyone", Position: 0, Permissions: model.PermissionViewChannel | model.PermissionSendMessages},
		{ID: 200, Name: "Moderator", Position: 2, Permissions: model.PermissionManageMessages | model.PermissionManageRoles},
		{ID: 300, Name: "Helper", Position: 1, Permissions: model.PermissionPinMessages},
	}
	mod := model.Member{User: &model.User{ID: 42}, Roles: []model.Snowflake{200}}
	overwrites := []model.PermissionOverwrite{
		{ID: 100, Type: model.PermissionOverwriteTypeRole, Deny: model.PermissionSendMessages},
		{ID: 200, Type: model.PermissionOverwriteTypeRole, Allow: model.PermissionSendMessages},
	}

	effective := permissions.Channel(guild, roles, mod, overwrites)
	fmt.Printf("Can send in channel: %v\n", effective.Has(model.PermissionSendMessages))
	fmt.Printf("Can manage Helper role: %v\n", permissions.CanManageRole(guild, roles, mod, roles[2]))
}
