package model

import "time"

// AttachmentFlags is a bitfield of flags on a Fluxer message attachment
// (OpenAPI 3.1.0 MessageAttachmentFlags).
type AttachmentFlags int32

// Documented Fluxer attachment flags.
const (
	AttachmentFlagIsSpoiler             AttachmentFlags = 1 << 3 // 8
	AttachmentFlagContainsExplicitMedia AttachmentFlags = 1 << 4 // 16
	AttachmentFlagIsAnimated            AttachmentFlags = 1 << 5 // 32
)

// Has reports whether all bits in flag are set on f.
func (f AttachmentFlags) Has(flag AttachmentFlags) bool {
	return f&flag == flag
}

// Attachment represents a file attachment on a Fluxer message
// (OpenAPI 3.1.0 MessageAttachmentResponse).
type Attachment struct {
	ID          Snowflake       `json:"id"`
	Filename    string          `json:"filename"`
	Title       *string         `json:"title,omitempty"`
	Description *string         `json:"description,omitempty"`
	ContentType *string         `json:"content_type,omitempty"`
	ContentHash *string         `json:"content_hash,omitempty"`
	Size        int64           `json:"size"`
	URL         *string         `json:"url,omitempty"`
	ProxyURL    *string         `json:"proxy_url,omitempty"`
	Width       *int32          `json:"width,omitempty"`
	Height      *int32          `json:"height,omitempty"`
	Flags       AttachmentFlags `json:"flags"`
	NSFW        *bool           `json:"nsfw,omitempty"`
	ExpiresAt   *time.Time      `json:"expires_at,omitempty"`
	Expired     *bool           `json:"expired,omitempty"`
}

// AttachmentMetadata describes an uploaded or retained attachment in
// `payload_json` for POST/PATCH message requests (OpenAPI 3.1.0
// ClientAttachmentRequest / ClientAttachmentReferenceRequest).
type AttachmentMetadata struct {
	// ID is either the 0-based multipart file index ("0", "1", ...) for a new
	// upload or an existing attachment Snowflake ID when editing a message.
	ID          any             `json:"id"`
	Filename    string          `json:"filename,omitempty"`
	Title       *string         `json:"title,omitempty"`
	Description *string         `json:"description,omitempty"`
	ContentType string          `json:"content_type,omitempty"`
	Flags       AttachmentFlags `json:"flags,omitempty"`
}
