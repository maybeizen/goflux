package events

import (
	"time"

	"github.com/maybeizen/goflux/model"
)

// WebhooksUpdate represents the Fluxer Gateway WEBHOOKS_UPDATE dispatch event.
type WebhooksUpdate struct {
	GuildID   model.Snowflake `json:"guild_id"`
	ChannelID model.Snowflake `json:"channel_id"`
}

func (*WebhooksUpdate) EventType() string { return "WEBHOOKS_UPDATE" }
func (*WebhooksUpdate) IsLocal() bool     { return false }

// InviteCreate represents the Fluxer Gateway INVITE_CREATE dispatch event.
type InviteCreate struct {
	ChannelID model.Snowflake  `json:"channel_id"`
	Code      string           `json:"code"`
	GuildID   *model.Snowflake `json:"guild_id,omitempty"`
	Inviter   *model.User      `json:"inviter,omitempty"`
	MaxAge    int32            `json:"max_age,omitempty"`
	MaxUses   int32            `json:"max_uses,omitempty"`
	Temporary bool             `json:"temporary,omitempty"`
	Uses      int32            `json:"uses,omitempty"`
	CreatedAt *time.Time       `json:"created_at,omitempty"`
}

func (*InviteCreate) EventType() string { return "INVITE_CREATE" }
func (*InviteCreate) IsLocal() bool     { return false }

// InviteDelete represents the Fluxer Gateway INVITE_DELETE dispatch event.
type InviteDelete struct {
	ChannelID model.Snowflake  `json:"channel_id"`
	GuildID   *model.Snowflake `json:"guild_id,omitempty"`
	Code      string           `json:"code"`
}

func (*InviteDelete) EventType() string { return "INVITE_DELETE" }
func (*InviteDelete) IsLocal() bool     { return false }

// GuildEmojisUpdate represents the Fluxer Gateway GUILD_EMOJIS_UPDATE dispatch event.
type GuildEmojisUpdate struct {
	GuildID model.Snowflake    `json:"guild_id"`
	Emojis  []model.GuildEmoji `json:"emojis"`
}

func (*GuildEmojisUpdate) EventType() string { return "GUILD_EMOJIS_UPDATE" }
func (*GuildEmojisUpdate) IsLocal() bool     { return false }

// GuildStickersUpdate represents the Fluxer Gateway GUILD_STICKERS_UPDATE dispatch event.
type GuildStickersUpdate struct {
	GuildID  model.Snowflake      `json:"guild_id"`
	Stickers []model.GuildSticker `json:"stickers"`
}

func (*GuildStickersUpdate) EventType() string { return "GUILD_STICKERS_UPDATE" }
func (*GuildStickersUpdate) IsLocal() bool     { return false }
