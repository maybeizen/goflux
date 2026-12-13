package events

import (
	"time"

	"github.com/maybeizen/goflux/model"
)

// ChannelCreate represents the Fluxer Gateway CHANNEL_CREATE dispatch event.
type ChannelCreate struct {
	model.Channel
}

func (*ChannelCreate) EventType() string { return "CHANNEL_CREATE" }
func (*ChannelCreate) IsLocal() bool     { return false }

// ChannelUpdate represents the Fluxer Gateway CHANNEL_UPDATE dispatch event.
type ChannelUpdate struct {
	model.Channel
}

func (*ChannelUpdate) EventType() string { return "CHANNEL_UPDATE" }
func (*ChannelUpdate) IsLocal() bool     { return false }

// ChannelDelete represents the Fluxer Gateway CHANNEL_DELETE dispatch event.
type ChannelDelete struct {
	model.Channel
}

func (*ChannelDelete) EventType() string { return "CHANNEL_DELETE" }
func (*ChannelDelete) IsLocal() bool     { return false }

// ChannelPinsUpdate represents the Fluxer Gateway CHANNEL_PINS_UPDATE dispatch event.
type ChannelPinsUpdate struct {
	GuildID          *model.Snowflake `json:"guild_id,omitempty"`
	ChannelID        model.Snowflake  `json:"channel_id"`
	LastPinTimestamp *time.Time       `json:"last_pin_timestamp,omitempty"`
}

func (*ChannelPinsUpdate) EventType() string { return "CHANNEL_PINS_UPDATE" }
func (*ChannelPinsUpdate) IsLocal() bool     { return false }
