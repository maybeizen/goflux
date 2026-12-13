package events

import (
	"time"

	"github.com/maybeizen/goflux/model"
)

// MessageCreate represents the Fluxer Gateway MESSAGE_CREATE dispatch event.
type MessageCreate struct {
	model.Message
	GuildID *model.Snowflake `json:"guild_id,omitempty"`
	Member  *model.Member    `json:"member,omitempty"`
}

func (*MessageCreate) EventType() string { return "MESSAGE_CREATE" }
func (*MessageCreate) IsLocal() bool     { return false }

// MessageUpdate represents the Fluxer Gateway MESSAGE_UPDATE dispatch event.
// Because MESSAGE_UPDATE may carry partial updates, optional/nullable wrappers
// preserve the distinction between omitted, null, and zero values.
type MessageUpdate struct {
	ID              model.Snowflake                    `json:"id"`
	ChannelID       model.Snowflake                    `json:"channel_id"`
	GuildID         *model.Snowflake                   `json:"guild_id,omitempty"`
	Author          *model.User                        `json:"author,omitempty"`
	Content         model.Optional[string]             `json:"content,omitzero"`
	EditedTimestamp model.Nullable[time.Time]          `json:"edited_timestamp,omitzero"`
	Pinned          model.Optional[bool]               `json:"pinned,omitzero"`
	Flags           model.Optional[model.MessageFlags] `json:"flags,omitzero"`
	Embeds          model.Optional[[]model.Embed]      `json:"embeds,omitzero"`
	Attachments     model.Optional[[]model.Attachment] `json:"attachments,omitzero"`
}

func (*MessageUpdate) EventType() string { return "MESSAGE_UPDATE" }
func (*MessageUpdate) IsLocal() bool     { return false }

// MessageDelete represents the Fluxer Gateway MESSAGE_DELETE dispatch event.
type MessageDelete struct {
	ID        model.Snowflake  `json:"id"`
	ChannelID model.Snowflake  `json:"channel_id"`
	GuildID   *model.Snowflake `json:"guild_id,omitempty"`
}

func (*MessageDelete) EventType() string { return "MESSAGE_DELETE" }
func (*MessageDelete) IsLocal() bool     { return false }

// MessageDeleteBulk represents the Fluxer Gateway MESSAGE_DELETE_BULK dispatch event.
type MessageDeleteBulk struct {
	IDs       []model.Snowflake `json:"ids"`
	ChannelID model.Snowflake   `json:"channel_id"`
	GuildID   *model.Snowflake  `json:"guild_id,omitempty"`
}

func (*MessageDeleteBulk) EventType() string { return "MESSAGE_DELETE_BULK" }
func (*MessageDeleteBulk) IsLocal() bool     { return false }
