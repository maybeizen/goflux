// Command permission-checks demonstrates offline bitfield manipulation using
// GoFlux's verified 64-bit Fluxer permission constants.
package main

import (
	"fmt"

	"github.com/maybeizen/goflux/model"
)

func main() {
	perms := model.PermissionViewChannel.Add(
		model.PermissionSendMessages,
		model.PermissionManageMessages,
		model.PermissionPinMessages,
	)

	fmt.Printf("Wire decimal string: %s\n", perms.String())
	fmt.Printf("Has ManageMessages: %v\n", perms.Has(model.PermissionManageMessages))
	fmt.Printf("HasAll View+Send: %v\n", perms.HasAll(model.PermissionViewChannel, model.PermissionSendMessages))
	fmt.Printf("HasAny Admin|Pin: %v\n", perms.HasAny(model.PermissionAdministrator, model.PermissionPinMessages))

	restricted := perms.Remove(model.PermissionManageMessages)
	fmt.Printf("After removing ManageMessages: %v\n", restricted.Has(model.PermissionManageMessages))
}
