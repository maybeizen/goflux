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

// Permissions is a 64-bit Fluxer permission bitfield serialized as a decimal
// string on the wire (OpenAPI 3.1.0 Permissions).
type Permissions uint64

// Common documented Fluxer permission bitflags.
const (
	PermissionCreateInstantInvite Permissions = 1 << 0
	PermissionKickMembers         Permissions = 1 << 1
	PermissionBanMembers          Permissions = 1 << 2
	PermissionAdministrator       Permissions = 1 << 3
	PermissionManageChannels      Permissions = 1 << 4
	PermissionManageGuild         Permissions = 1 << 5
	PermissionAddReactions        Permissions = 1 << 6
	PermissionViewChannel         Permissions = 1 << 10
	PermissionSendMessages        Permissions = 1 << 11
	PermissionManageMessages      Permissions = 1 << 13
	PermissionEmbedLinks          Permissions = 1 << 14
	PermissionAttachFiles         Permissions = 1 << 15
	PermissionReadMessageHistory  Permissions = 1 << 16
	PermissionMentionEveryone     Permissions = 1 << 17
	PermissionUseExternalEmojis   Permissions = 1 << 18
)

// Has reports whether all bits in perm are set on p.
func (p Permissions) Has(perm Permissions) bool {
	return p&perm == perm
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
