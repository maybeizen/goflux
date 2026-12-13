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

// MessageReferenceType identifies how a message references another message
// (OpenAPI 3.1.0 MessageReferenceTypeInput).
type MessageReferenceType int32

const (
	MessageReferenceTypeDefault MessageReferenceType = 0
	MessageReferenceTypeForward MessageReferenceType = 1
)

// MessageReference links a message to another message (for example, a reply or
// forward).
type MessageReference struct {
	Type          Optional[MessageReferenceType] `json:"type,omitzero"`
	MessageID     Snowflake                      `json:"message_id"`
	ChannelID     Optional[Snowflake]            `json:"channel_id,omitzero"`
	GuildID       Optional[Snowflake]            `json:"guild_id,omitzero"`
	AttachmentIDs []Snowflake                    `json:"attachment_ids,omitempty"`
	EmbedIndices  []int32                        `json:"embed_indices,omitempty"`
}

// AllowedMentions controls which mentions in a message notify users or roles
// (OpenAPI 3.1.0 AllowedMentionsRequest).
type AllowedMentions struct {
	Parse       []string       `json:"parse,omitempty"`
	Users       []Snowflake    `json:"users,omitempty"`
	Roles       []Snowflake    `json:"roles,omitempty"`
	RepliedUser Optional[bool] `json:"replied_user,omitzero"`
}

// Message represents a Fluxer message returned by message endpoints
// (OpenAPI 3.1.0 MessageResponseSchema).
type Message struct {
	ID               Snowflake         `json:"id"`
	ChannelID        Snowflake         `json:"channel_id"`
	Author           User              `json:"author"`
	WebhookID        *Snowflake        `json:"webhook_id,omitempty"`
	Type             MessageType       `json:"type"`
	Flags            MessageFlags      `json:"flags"`
	Content          string            `json:"content"`
	Timestamp        time.Time         `json:"timestamp"`
	EditedTimestamp  *time.Time        `json:"edited_timestamp,omitempty"`
	Pinned           bool              `json:"pinned"`
	MentionEveryone  bool              `json:"mention_everyone"`
	TTS              bool              `json:"tts"`
	Mentions         []User            `json:"mentions"`
	MentionRoles     []Snowflake       `json:"mention_roles"`
	Embeds           []Embed           `json:"embeds,omitempty"`
	Attachments      []Attachment      `json:"attachments,omitempty"`
	Reactions        []Reaction        `json:"reactions,omitempty"`
	MessageReference *MessageReference `json:"message_reference,omitempty"`
	Nonce            *string           `json:"nonce,omitempty"`
}

// CreateMessageParams is the request payload for creating a message via
// POST /v1/channels/{channel_id}/messages (MessageRequestSchema).
//
// Supported fields include text Content, Embeds, Attachments metadata (paired
// with multipart file uploads in rest.Client.ChannelMessageSendComplex),
// MessageReference (replies/forwards), AllowedMentions, TTS, Flags, and Nonce.
type CreateMessageParams struct {
	Content          string                 `json:"content,omitempty"`
	Embeds           []Embed                `json:"embeds,omitempty"`
	Attachments      []AttachmentMetadata   `json:"attachments,omitempty"`
	MessageReference *MessageReference      `json:"message_reference,omitempty"`
	AllowedMentions  *AllowedMentions       `json:"allowed_mentions,omitempty"`
	TTS              Optional[bool]         `json:"tts,omitzero"`
	Flags            Optional[MessageFlags] `json:"flags,omitzero"`
	Nonce            Optional[string]       `json:"nonce,omitzero"`
}

// Validate checks that at least one sendable payload element (Content, Embeds,
// or Attachments) is present without imposing undocumented restrictions.
func (p CreateMessageParams) Validate() error {
	if p.Content == "" && len(p.Embeds) == 0 && len(p.Attachments) == 0 {
		return ErrEmptyMessageContent
	}
	return nil
}

// EditMessageParams is the PATCH payload for editing an existing message via
// PATCH /v1/channels/{channel_id}/messages/{message_id}
// (MessageUpdateRequestSchema).
type EditMessageParams struct {
	Content         Nullable[string]               `json:"content,omitzero"`
	Embeds          Optional[[]Embed]              `json:"embeds,omitzero"`
	AllowedMentions Nullable[AllowedMentions]      `json:"allowed_mentions,omitzero"`
	Flags           Optional[MessageFlags]         `json:"flags,omitzero"`
	Attachments     Optional[[]AttachmentMetadata] `json:"attachments,omitzero"`
}

// ListMessagesParams configures query pagination for
// GET /v1/channels/{channel_id}/messages.
type ListMessagesParams struct {
	Limit     int
	Before    Snowflake
	After     Snowflake
	Around    Snowflake
	WithSaved Optional[bool]
}

// BulkDeleteMessagesParams is the JSON body for
// POST /v1/channels/{channel_id}/messages/bulk-delete.
type BulkDeleteMessagesParams struct {
	MessageIDs []Snowflake `json:"message_ids"`
}

// ChannelPin represents a single pinned message entry returned inside
// ChannelPinsPage (OpenAPI 3.1.0 ChannelPinResponse).
type ChannelPin struct {
	Message  Message   `json:"message"`
	PinnedAt time.Time `json:"pinned_at"`
}

// ChannelPinsPage is the paginated response from
// GET /v1/channels/{channel_id}/messages/pins (OpenAPI 3.1.0
// ChannelPinsResponse).
type ChannelPinsPage struct {
	Items   []ChannelPin `json:"items"`
	HasMore bool         `json:"has_more"`
}

// ListPinsParams configures query pagination for
// GET /v1/channels/{channel_id}/messages/pins.
type ListPinsParams struct {
	Limit     int
	Before    *time.Time
	WithSaved Optional[bool]
}
