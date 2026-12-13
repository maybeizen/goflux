package model

import "encoding/json"

// AuditLogActionType identifies the action recorded in a Fluxer guild audit
// log entry (OpenAPI 3.1.0 AuditLogActionType). Unknown future values are
// preserved as raw int32 values.
type AuditLogActionType int32

// Verified Fluxer AuditLogActionType values (OpenAPI 3.1.0, server 2026.1212.230836).
const (
	AuditLogActionGuildUpdate            AuditLogActionType = 1
	AuditLogActionChannelCreate          AuditLogActionType = 10
	AuditLogActionChannelUpdate          AuditLogActionType = 11
	AuditLogActionChannelDelete          AuditLogActionType = 12
	AuditLogActionChannelOverwriteCreate AuditLogActionType = 13
	AuditLogActionChannelOverwriteUpdate AuditLogActionType = 14
	AuditLogActionChannelOverwriteDelete AuditLogActionType = 15
	AuditLogActionMemberKick             AuditLogActionType = 20
	AuditLogActionMemberPrune            AuditLogActionType = 21
	AuditLogActionMemberBanAdd           AuditLogActionType = 22
	AuditLogActionMemberBanRemove        AuditLogActionType = 23
	AuditLogActionMemberUpdate           AuditLogActionType = 24
	AuditLogActionMemberRoleUpdate       AuditLogActionType = 25
	AuditLogActionMemberMove             AuditLogActionType = 26
	AuditLogActionMemberDisconnect       AuditLogActionType = 27
	AuditLogActionBotAdd                 AuditLogActionType = 28
	AuditLogActionRoleCreate             AuditLogActionType = 30
	AuditLogActionRoleUpdate             AuditLogActionType = 31
	AuditLogActionRoleDelete             AuditLogActionType = 32
	AuditLogActionInviteCreate           AuditLogActionType = 40
	AuditLogActionInviteUpdate           AuditLogActionType = 41
	AuditLogActionInviteDelete           AuditLogActionType = 42
	AuditLogActionWebhookCreate          AuditLogActionType = 50
	AuditLogActionWebhookUpdate          AuditLogActionType = 51
	AuditLogActionWebhookDelete          AuditLogActionType = 52
	AuditLogActionEmojiCreate            AuditLogActionType = 60
	AuditLogActionEmojiUpdate            AuditLogActionType = 61
	AuditLogActionEmojiDelete            AuditLogActionType = 62
	AuditLogActionMessageDelete          AuditLogActionType = 72
	AuditLogActionMessageBulkDelete      AuditLogActionType = 73
	AuditLogActionMessagePin             AuditLogActionType = 74
	AuditLogActionMessageUnpin           AuditLogActionType = 75
	AuditLogActionStageInstanceCreate    AuditLogActionType = 83
	AuditLogActionStageInstanceUpdate    AuditLogActionType = 84
	AuditLogActionStageInstanceDelete    AuditLogActionType = 85
	AuditLogActionStickerCreate          AuditLogActionType = 90
	AuditLogActionStickerUpdate          AuditLogActionType = 91
	AuditLogActionStickerDelete          AuditLogActionType = 92
	AuditLogActionThreadCreate           AuditLogActionType = 110
	AuditLogActionThreadUpdate           AuditLogActionType = 111
	AuditLogActionThreadDelete           AuditLogActionType = 112
)

// AuditLogChange represents a single property change in an audit log entry
// (OpenAPI 3.1.0 AuditLogChangeSchema). Raw JSON is preserved for OldValue and
// NewValue so unknown or polymorphic change types never fail decoding.
type AuditLogChange struct {
	Key      string          `json:"key"`
	OldValue json.RawMessage `json:"old_value,omitempty"`
	NewValue json.RawMessage `json:"new_value,omitempty"`
}

// AuditLogOptions holds optional action-specific metadata on an audit log entry.
type AuditLogOptions struct {
	ChannelID            string `json:"channel_id,omitempty"`
	Count                *int   `json:"count,omitempty"`
	DeleteMemberDays     string `json:"delete_member_days,omitempty"`
	DeleteMessageSeconds *int   `json:"delete_message_seconds,omitempty"`
	ID                   string `json:"id,omitempty"`
	IntegrationType      *int   `json:"integration_type,omitempty"`
	MessageID            string `json:"message_id,omitempty"`
	MembersRemoved       *int   `json:"members_removed,omitempty"`
	RoleName             string `json:"role_name,omitempty"`
	SelfAssignable       *bool  `json:"self_assignable,omitempty"`
	Type                 *int   `json:"type,omitempty"`
	InviterID            string `json:"inviter_id,omitempty"`
	MaxAge               *int   `json:"max_age,omitempty"`
	MaxUses              *int   `json:"max_uses,omitempty"`
	Temporary            *bool  `json:"temporary,omitempty"`
	Uses                 *int   `json:"uses,omitempty"`
}

// AuditLogEntry represents a single Fluxer guild audit log record
// (OpenAPI 3.1.0 GuildAuditLogEntryResponse).
type AuditLogEntry struct {
	ID         Snowflake          `json:"id"`
	ActionType AuditLogActionType `json:"action_type"`
	UserID     *Snowflake         `json:"user_id,omitempty"`
	TargetID   *string            `json:"target_id,omitempty"`
	Reason     string             `json:"reason,omitempty"`
	Options    *AuditLogOptions   `json:"options,omitempty"`
	Changes    []AuditLogChange   `json:"changes,omitempty"`
}

// AuditLog is the response for GET /v1/guilds/{guild_id}/audit-logs
// (OpenAPI 3.1.0 GuildAuditLogListResponse).
type AuditLog struct {
	Entries  []AuditLogEntry `json:"audit_log_entries"`
	Users    []User          `json:"users"`
	Webhooks json.RawMessage `json:"webhooks,omitempty"`
	Threads  []Channel       `json:"threads,omitempty"`
}

// ListAuditLogsParams configures query parameters for
// GET /v1/guilds/{guild_id}/audit-logs.
type ListAuditLogsParams struct {
	Limit      int
	Before     Snowflake
	After      Snowflake
	UserID     Snowflake
	ActionType Optional[AuditLogActionType]
}
