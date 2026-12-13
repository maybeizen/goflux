package model

import "time"

// Member represents a Fluxer guild member (OpenAPI 3.1.0 GuildMemberResponse).
type Member struct {
	User                       *User       `json:"user,omitempty"`
	Nick                       *string     `json:"nick,omitempty"`
	Avatar                     *string     `json:"avatar,omitempty"`
	Banner                     *string     `json:"banner,omitempty"`
	AccentColor                *int32      `json:"accent_color,omitempty"`
	Roles                      []Snowflake `json:"roles,omitempty"`
	JoinedAt                   *time.Time  `json:"joined_at,omitempty"`
	Mute                       bool        `json:"mute,omitempty"`
	Deaf                       bool        `json:"deaf,omitempty"`
	CommunicationDisabledUntil *time.Time  `json:"communication_disabled_until,omitempty"`
}
