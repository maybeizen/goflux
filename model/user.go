package model

// UserFlags is a bitfield of public flags on a Fluxer user account.
// Unknown bits are preserved for forward compatibility.
type UserFlags int32

// Documented Fluxer public user flags (OpenAPI 3.1.0 PublicUserFlags).
const (
	UserFlagStaff                      UserFlags = 1 << 0 // 1
	UserFlagPartner                    UserFlags = 1 << 2 // 4
	UserFlagBugHunter                  UserFlags = 1 << 3 // 8
	UserFlagFriendlyBot                UserFlags = 1 << 4 // 16
	UserFlagFriendlyBotManualApproval UserFlags = 1 << 5 // 32
	UserFlagSpammer                    UserFlags = 1 << 6 // 64
)

// Has reports whether all bits in flag are set on f.
func (f UserFlags) Has(flag UserFlags) bool {
	return f&flag == flag
}

// User represents a Fluxer user account returned by GET /v1/users/@me
// (UserPrivateResponse) or embedded as a message author (UserPartialResponse).
type User struct {
	ID            Snowflake `json:"id"`
	Username      string    `json:"username"`
	Discriminator string    `json:"discriminator"`
	GlobalName    *string   `json:"global_name,omitempty"`
	Avatar        *string   `json:"avatar,omitempty"`
	AvatarColor   *int32    `json:"avatar_color,omitempty"`
	Bot           bool      `json:"bot,omitempty"`
	System        bool      `json:"system,omitempty"`
	Flags         UserFlags `json:"flags,omitempty"`
	IsStaff       bool      `json:"is_staff,omitempty"`
	Verified      bool      `json:"verified,omitempty"`
	MFAEnabled    bool      `json:"mfa_enabled,omitempty"`
	Email         *string   `json:"email,omitempty"`
	Bio           *string   `json:"bio,omitempty"`
	Pronouns      *string   `json:"pronouns,omitempty"`
	AccentColor   *int32    `json:"accent_color,omitempty"`
	Banner        *string   `json:"banner,omitempty"`
	BannerColor   *int32    `json:"banner_color,omitempty"`
}
