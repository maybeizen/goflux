package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

// ErrInvalidPermissions is returned when a permission bitfield cannot be
// decoded as an unsigned 64-bit integer or decimal string.
var ErrInvalidPermissions = errors.New("model: invalid permissions bitfield")

// Permissions is an immutable 64-bit Fluxer permission bitfield serialized as a
// decimal string on the wire (OpenAPI 3.1.0 Permissions, `format: int64`,
// `pattern: ^\d+$`). All 64 bits are preserved across JSON round-trips,
// including unknown future permission bits.
type Permissions uint64

// Verified Fluxer permission bitflags (OpenAPI 3.1.0, server 2026.1212.230836).
const (
	PermissionCreateInstantInvite      Permissions = 1 << 0  // 1
	PermissionKickMembers              Permissions = 1 << 1  // 2
	PermissionBanMembers               Permissions = 1 << 2  // 4
	PermissionAdministrator            Permissions = 1 << 3  // 8
	PermissionManageChannels           Permissions = 1 << 4  // 16
	PermissionManageGuild              Permissions = 1 << 5  // 32
	PermissionAddReactions             Permissions = 1 << 6  // 64
	PermissionViewAuditLog             Permissions = 1 << 7  // 128
	PermissionPrioritySpeaker          Permissions = 1 << 8  // 256
	PermissionStream                   Permissions = 1 << 9  // 512
	PermissionViewChannel              Permissions = 1 << 10 // 1024
	PermissionSendMessages             Permissions = 1 << 11 // 2048
	PermissionSendTTSMessages          Permissions = 1 << 12 // 4096
	PermissionManageMessages           Permissions = 1 << 13 // 8192
	PermissionEmbedLinks               Permissions = 1 << 14 // 16384
	PermissionAttachFiles              Permissions = 1 << 15 // 32768
	PermissionReadMessageHistory       Permissions = 1 << 16 // 65536
	PermissionMentionEveryone          Permissions = 1 << 17 // 131072
	PermissionUseExternalEmojis        Permissions = 1 << 18 // 262144
	PermissionConnect                  Permissions = 1 << 20 // 1048576
	PermissionSpeak                    Permissions = 1 << 21 // 2097152
	PermissionMuteMembers              Permissions = 1 << 22 // 4194304
	PermissionDeafenMembers            Permissions = 1 << 23 // 8388608
	PermissionMoveMembers              Permissions = 1 << 24 // 16777216
	PermissionUseVAD                   Permissions = 1 << 25 // 33554432
	PermissionChangeNickname           Permissions = 1 << 26 // 67108864
	PermissionManageNicknames          Permissions = 1 << 27 // 134217728
	PermissionManageRoles              Permissions = 1 << 28 // 268435456
	PermissionManageWebhooks           Permissions = 1 << 29 // 536870912
	PermissionManageExpressions        Permissions = 1 << 30 // 1073741824
	PermissionRequestToSpeak           Permissions = 1 << 32 // 4294967296
	PermissionUseExternalStickers      Permissions = 1 << 37 // 137438953472
	PermissionModerateMembers          Permissions = 1 << 40 // 1099511627776
	PermissionCreateExpressions        Permissions = 1 << 43 // 8796093022208
	PermissionSendPolls                Permissions = 1 << 49 // 562949953421312
	PermissionPinMessages              Permissions = 1 << 51 // 2251799813685248
	PermissionBypassSlowmode           Permissions = 1 << 52 // 4503599627370496
	PermissionUpdateRTCRegion          Permissions = 1 << 53 // 9007199254740992
	PermissionViewChannelMembers       Permissions = 1 << 54 // 18014398509481984
	PermissionModerateStage            Permissions = 1 << 55 // 36028797018963968
	PermissionSeeVotesOnAnonymousPolls Permissions = 1 << 56 // 72057594037927936
)

// PermissionAll is the bitwise OR of all 41 documented Fluxer permissions.
const PermissionAll Permissions = PermissionCreateInstantInvite |
	PermissionKickMembers |
	PermissionBanMembers |
	PermissionAdministrator |
	PermissionManageChannels |
	PermissionManageGuild |
	PermissionAddReactions |
	PermissionViewAuditLog |
	PermissionPrioritySpeaker |
	PermissionStream |
	PermissionViewChannel |
	PermissionSendMessages |
	PermissionSendTTSMessages |
	PermissionManageMessages |
	PermissionEmbedLinks |
	PermissionAttachFiles |
	PermissionReadMessageHistory |
	PermissionMentionEveryone |
	PermissionUseExternalEmojis |
	PermissionConnect |
	PermissionSpeak |
	PermissionMuteMembers |
	PermissionDeafenMembers |
	PermissionMoveMembers |
	PermissionUseVAD |
	PermissionChangeNickname |
	PermissionManageNicknames |
	PermissionManageRoles |
	PermissionManageWebhooks |
	PermissionManageExpressions |
	PermissionRequestToSpeak |
	PermissionUseExternalStickers |
	PermissionModerateMembers |
	PermissionCreateExpressions |
	PermissionSendPolls |
	PermissionPinMessages |
	PermissionBypassSlowmode |
	PermissionUpdateRTCRegion |
	PermissionViewChannelMembers |
	PermissionModerateStage |
	PermissionSeeVotesOnAnonymousPolls

// Has reports whether all bits in perm are set on p.
func (p Permissions) Has(perm Permissions) bool {
	return p&perm == perm
}

// HasAll reports whether every permission in perms is set on p.
func (p Permissions) HasAll(perms ...Permissions) bool {
	for _, perm := range perms {
		if p&perm != perm {
			return false
		}
	}
	return true
}

// HasAny reports whether at least one non-zero permission in perms is set on p.
func (p Permissions) HasAny(perms ...Permissions) bool {
	for _, perm := range perms {
		if perm != 0 && p&perm == perm {
			return true
		}
	}
	return false
}

// Add returns a new Permissions value with all bits in perms set.
func (p Permissions) Add(perms ...Permissions) Permissions {
	out := p
	for _, perm := range perms {
		out |= perm
	}
	return out
}

// Remove returns a new Permissions value with all bits in perms cleared.
func (p Permissions) Remove(perms ...Permissions) Permissions {
	out := p
	for _, perm := range perms {
		out &^= perm
	}
	return out
}

// Equal reports whether p and other contain the exact same permission bits.
func (p Permissions) Equal(other Permissions) bool {
	return p == other
}

// UnknownBits returns any bits set on p that are outside PermissionAll.
func (p Permissions) UnknownBits() Permissions {
	return p &^ PermissionAll
}

// String returns the canonical decimal string representation of p.
func (p Permissions) String() string {
	return strconv.FormatUint(uint64(p), 10)
}

// MarshalJSON encodes Permissions as a JSON decimal string.
func (p Permissions) MarshalJSON() ([]byte, error) {
	return strconv.AppendQuote(nil, p.String()), nil
}

// UnmarshalJSON decodes a JSON decimal string, unsigned integer, or null (0).
func (p *Permissions) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*p = 0
		return nil
	}
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var raw string
		if err := json.Unmarshal(trimmed, &raw); err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidPermissions, err)
		}
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return fmt.Errorf("%w: %q", ErrInvalidPermissions, raw)
		}
		*p = Permissions(v)
		return nil
	}
	v, err := strconv.ParseUint(string(trimmed), 10, 64)
	if err != nil {
		return fmt.Errorf("%w: %s", ErrInvalidPermissions, string(trimmed))
	}
	*p = Permissions(v)
	return nil
}

// PermissionOverwriteType identifies whether an overwrite applies to a role or
// a guild member (OpenAPI 3.1.0 ChannelOverwriteType).
type PermissionOverwriteType int32

const (
	PermissionOverwriteTypeRole   PermissionOverwriteType = 0
	PermissionOverwriteTypeMember PermissionOverwriteType = 1
)

// PermissionOverwrite represents a channel permission overwrite
// (OpenAPI 3.1.0 ChannelOverwriteResponse).
type PermissionOverwrite struct {
	ID    Snowflake               `json:"id"`
	Type  PermissionOverwriteType `json:"type"`
	Allow Permissions             `json:"allow"`
	Deny  Permissions             `json:"deny"`
}

// SetPermissionOverwriteParams is the JSON body for
// PUT /v1/channels/{channel_id}/permissions/{overwrite_id}.
type SetPermissionOverwriteParams struct {
	Type  PermissionOverwriteType `json:"type"`
	Allow Nullable[Permissions]   `json:"allow,omitzero"`
	Deny  Nullable[Permissions]   `json:"deny,omitzero"`
}
