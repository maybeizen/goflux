# GoFlux Permissions & Role Hierarchy

GoFlux models Fluxer's verified 64-bit permission bitfield (`model.Permissions`) and provides pure, offline effective permission and role hierarchy helpers (`permissions`).

## Wire Representation (`model.Permissions`)

Fluxer's OpenAPI 3.1.0 specification defines `Permissions` as an unsigned 64-bit decimal string (`format: int64`, `pattern: ^\d+$`). GoFlux defines all **41 verified Fluxer permission bitflags** (bits `0..56`, including Fluxer-specific bits such as `PermissionPinMessages`, `PermissionBypassSlowmode`, `PermissionUpdateRTCRegion`, `PermissionViewChannelMembers`, `PermissionModerateStage`, and `PermissionSeeVotesOnAnonymousPolls`).

- **Immutable value type:** `Add` and `Remove` return new `model.Permissions` values without mutating the receiver.
- **Unknown bits preserved:** Bits outside `model.PermissionAll` (bits `57..63`) round-trip losslessly through JSON and can be inspected via `perms.UnknownBits()`.
- **No floating point:** Serialized and parsed strictly via `strconv.FormatUint` / `strconv.ParseUint(..., 10, 64)`.

```go
perms := model.PermissionViewChannel.Add(model.PermissionSendMessages, model.PermissionPinMessages)
if perms.HasAll(model.PermissionViewChannel, model.PermissionSendMessages) {
    // ...
}
```

## Effective Permission Calculation (`permissions`)

Package `permissions` performs pure, offline calculations on caller-supplied `model.Guild`, `[]model.Role`, `model.Member`, and `[]model.PermissionOverwrite` values (zero network I/O, zero caching):

1. `permissions.Base(guild, roles, member)`:
   - Guild owner (`member.User.ID == guild.OwnerID`) -> `model.PermissionAll`.
   - Combines `@everyone` (`role.ID == guild.ID`) with all assigned member roles.
   - Any member holding `PermissionAdministrator` -> `model.PermissionAll`.
2. `permissions.Channel(guild, roles, member, overwrites)`:
   - Owners and administrators bypass channel overwrites and receive `model.PermissionAll`.
   - Applies overwrites in canonical precedence order: `@everyone` overwrite -> combined member role overwrites (role allows override role denies) -> member-specific overwrite.

## Role Hierarchy (`permissions`)

- `permissions.CompareRoles(a, b)`: higher `Position` wins; equal `Position` breaks ties by smaller `ID` (older role).
- `permissions.HighestRole(roles, memberRoleIDs)`: returns the highest-ranking role held by a member.
- `permissions.CanManageRole(guild, roles, actor, target)`: checks non-`@everyone`, ownership or `PermissionManageRoles`, and strict role outranking.
- `permissions.CanManageMember(guild, roles, actor, target)`: checks non-owner target, non-self target, and strict role outranking.

> [!IMPORTANT]
> Local calculations are advisory helpers for UX and pre-flight checks. **Fluxer's server remains the final authority** on authorization, managed roles, MFA requirements, and instance-specific restrictions.
