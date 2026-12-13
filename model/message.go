package model

import (
	"errors"
	"time"
)

// ErrEmptyMessageContent is returned when CreateMessageParams.Validate is
// called with empty content in this text-only Phase 1A message creation slice.
var ErrEmptyMessageContent = errors.New("model: message content must not be empty")

// MessageType identifies the kind of Fluxer message.
// Unknown numeric values are preserved on unmarshaling for forward compatibility.
type MessageType int32

// Documented Fluxer message types (OpenAPI 3.1.0 MessageType).
const (
	MessageTypeDefault              MessageType = 0
	MessageTypeRecipientAdd         MessageType = 1
	MessageTypeRecipientRemove      MessageType = 2
	MessageTypeCall                 MessageType = 3
	MessageTypeChannelNameChange    MessageType = 4
	MessageTypeChannelIconChange    MessageType = 5
	MessageTypeChannelPinnedMessage MessageType = 6
	MessageTypeUserJoin             MessageType = 7
	MessageTypeChannelFollowAdd     MessageType = 12
	MessageTypeThreadCreated        MessageType = 18
	MessageTypeReply                MessageType = 19
	MessageTypeThreadStarterMessage MessageType = 21
	MessageTypeStageStart           MessageType = 27
	MessageTypeStageEnd             MessageType = 28
	MessageTypeStageSpeaker         MessageType = 29
	MessageTypeStageRaiseHand       MessageType = 30
	MessageTypeStageTopic           MessageType = 31
	MessageTypePollResult           MessageType = 46
)

// MessageFlags is a bitfield of flags on a Fluxer message.
// Unknown bits are preserved for forward compatibility.
type MessageFlags int32

// Documented Fluxer message flags (OpenAPI 3.1.0 MessageFlags).
const (
	MessageFlagCrossposted             MessageFlags = 1 << 0  // 1
	MessageFlagIsCrosspost             MessageFlags = 1 << 1  // 2
	MessageFlagSuppressEmbeds          MessageFlags = 1 << 2  // 4
	MessageFlagSourceMessageDeleted    MessageFlags = 1 << 3  // 8
	MessageFlagSuppressNotifications   MessageFlags = 1 << 12 // 4096
	MessageFlagVoiceMessage            MessageFlags = 1 << 13 // 8192
	MessageFlagStageEndedAutomatically MessageFlags = 1 << 24 // 16777216
)

// Has reports whether all bits in flag are set on f.
func (f MessageFlags) Has(flag MessageFlags) bool {
	return f&flag == flag
}

// Message represents a Fluxer message returned by
// POST /v1/channels/{channel_id}/messages (OpenAPI 3.1.0 MessageResponseSchema).
type Message struct {
	ID              Snowflake    `json:"id"`
	ChannelID       Snowflake    `json:"channel_id"`
	Author          User         `json:"author"`
	WebhookID       *Snowflake   `json:"webhook_id,omitempty"`
	Type            MessageType  `json:"type"`
	Flags           MessageFlags `json:"flags"`
	Content         string       `json:"content"`
	Timestamp       time.Time    `json:"timestamp"`
	EditedTimestamp *time.Time   `json:"edited_timestamp,omitempty"`
	Pinned          bool         `json:"pinned"`
	MentionEveryone bool         `json:"mention_everyone"`
	TTS             bool         `json:"tts"`
	Mentions        []User       `json:"mentions"`
	MentionRoles    []Snowflake  `json:"mention_roles"`
	Nonce           *string      `json:"nonce,omitempty"`
}

// CreateMessageParams is the JSON request body for creating a text message via
// POST /v1/channels/{channel_id}/messages.
//
// Phase 1A supports text message creation (Content, TTS, Flags, and Nonce).
// Embeds, polls, attachments, stickers, and replies are deferred to Phase 1B.
type CreateMessageParams struct {
	Content string                 `json:"content"`
	TTS     Optional[bool]         `json:"tts,omitzero"`
	Flags   Optional[MessageFlags] `json:"flags,omitzero"`
	Nonce   Optional[string]       `json:"nonce,omitzero"`
}

// Validate checks that required fields for Phase 1A text message creation are
// present without imposing undocumented content restrictions.
func (p CreateMessageParams) Validate() error {
	if p.Content == "" {
		return ErrEmptyMessageContent
	}
	return nil
}
