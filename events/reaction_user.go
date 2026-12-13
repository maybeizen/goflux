package events

import "github.com/maybeizen/goflux/model"

// MessageReactionAdd represents the Fluxer Gateway MESSAGE_REACTION_ADD dispatch event.
type MessageReactionAdd struct {
	UserID    model.Snowflake     `json:"user_id"`
	ChannelID model.Snowflake     `json:"channel_id"`
	MessageID model.Snowflake     `json:"message_id"`
	GuildID   *model.Snowflake    `json:"guild_id,omitempty"`
	Member    *model.Member       `json:"member,omitempty"`
	Emoji     model.ReactionEmoji `json:"emoji"`
}

func (*MessageReactionAdd) EventType() string { return "MESSAGE_REACTION_ADD" }
func (*MessageReactionAdd) IsLocal() bool     { return false }

// MessageReactionRemove represents the Fluxer Gateway MESSAGE_REACTION_REMOVE dispatch event.
type MessageReactionRemove struct {
	UserID    model.Snowflake     `json:"user_id"`
	ChannelID model.Snowflake     `json:"channel_id"`
	MessageID model.Snowflake     `json:"message_id"`
	GuildID   *model.Snowflake    `json:"guild_id,omitempty"`
	Emoji     model.ReactionEmoji `json:"emoji"`
}

func (*MessageReactionRemove) EventType() string { return "MESSAGE_REACTION_REMOVE" }
func (*MessageReactionRemove) IsLocal() bool     { return false }

// MessageReactionRemoveAll represents the Fluxer Gateway MESSAGE_REACTION_REMOVE_ALL dispatch event.
type MessageReactionRemoveAll struct {
	ChannelID model.Snowflake  `json:"channel_id"`
	MessageID model.Snowflake  `json:"message_id"`
	GuildID   *model.Snowflake `json:"guild_id,omitempty"`
}

func (*MessageReactionRemoveAll) EventType() string { return "MESSAGE_REACTION_REMOVE_ALL" }
func (*MessageReactionRemoveAll) IsLocal() bool     { return false }

// MessageReactionRemoveEmoji represents the Fluxer Gateway MESSAGE_REACTION_REMOVE_EMOJI dispatch event.
type MessageReactionRemoveEmoji struct {
	ChannelID model.Snowflake     `json:"channel_id"`
	MessageID model.Snowflake     `json:"message_id"`
	GuildID   *model.Snowflake    `json:"guild_id,omitempty"`
	Emoji     model.ReactionEmoji `json:"emoji"`
}

func (*MessageReactionRemoveEmoji) EventType() string { return "MESSAGE_REACTION_REMOVE_EMOJI" }
func (*MessageReactionRemoveEmoji) IsLocal() bool     { return false }

// UserUpdate represents the Fluxer Gateway USER_UPDATE dispatch event.
type UserUpdate struct {
	model.User
}

func (*UserUpdate) EventType() string { return "USER_UPDATE" }
func (*UserUpdate) IsLocal() bool     { return false }

// PresenceUpdate represents the Fluxer Gateway PRESENCE_UPDATE dispatch event.
type PresenceUpdate struct {
	User         model.User       `json:"user"`
	GuildID      *model.Snowflake `json:"guild_id,omitempty"`
	Status       string           `json:"status,omitempty"`
	CustomStatus *string          `json:"custom_status,omitempty"`
}

func (*PresenceUpdate) EventType() string { return "PRESENCE_UPDATE" }
func (*PresenceUpdate) IsLocal() bool     { return false }

// TypingStart represents the Fluxer Gateway TYPING_START dispatch event.
type TypingStart struct {
	ChannelID model.Snowflake  `json:"channel_id"`
	GuildID   *model.Snowflake `json:"guild_id,omitempty"`
	UserID    model.Snowflake  `json:"user_id"`
	Timestamp int64            `json:"timestamp"`
	Member    *model.Member    `json:"member,omitempty"`
}

func (*TypingStart) EventType() string { return "TYPING_START" }
func (*TypingStart) IsLocal() bool     { return false }
