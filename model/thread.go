package model

import "time"

// ThreadMetadata describes archive and lock state for a thread channel.
type ThreadMetadata struct {
	Archived            bool       `json:"archived"`
	AutoArchiveDuration int32      `json:"auto_archive_duration"`
	ArchiveTimestamp    *time.Time `json:"archive_timestamp,omitempty"`
	Locked              bool       `json:"locked"`
	Invitable           *bool      `json:"invitable,omitempty"`
	CreateTimestamp     *time.Time `json:"create_timestamp,omitempty"`
}

// ThreadMember represents a user's membership in a Fluxer thread
// (OpenAPI 3.1.0 ThreadMemberResponse).
type ThreadMember struct {
	ID            Snowflake  `json:"id,omitempty"`
	UserID        Snowflake  `json:"user_id,omitempty"`
	JoinTimestamp *time.Time `json:"join_timestamp,omitempty"`
	Flags         int32      `json:"flags"`
	Muted         bool       `json:"muted,omitempty"`
	Member        *Member    `json:"member,omitempty"`
}

// ForumTag describes a tag available on a forum channel.
type ForumTag struct {
	ID        Snowflake  `json:"id"`
	Name      string     `json:"name"`
	Moderated bool       `json:"moderated,omitempty"`
	EmojiID   *Snowflake `json:"emoji_id,omitempty"`
	EmojiName *string    `json:"emoji_name,omitempty"`
}

// ForumTagParams is the JSON body for POST /v1/channels/{channel_id}/tags and
// PUT /v1/channels/{channel_id}/tags/{tag_id} (OpenAPI 3.1.0 ForumTagRequest).
type ForumTagParams struct {
	Name      string              `json:"name"`
	Moderated Optional[bool]      `json:"moderated,omitzero"`
	EmojiID   Nullable[Snowflake] `json:"emoji_id,omitzero"`
	EmojiName Nullable[string]    `json:"emoji_name,omitzero"`
}

// StartThreadFromMessageParams is the JSON body for
// POST /v1/channels/{channel_id}/messages/{message_id}/threads.
type StartThreadFromMessageParams struct {
	Name                string          `json:"name"`
	AutoArchiveDuration Optional[int32] `json:"auto_archive_duration,omitzero"`
	RateLimitPerUser    Optional[int32] `json:"rate_limit_per_user,omitzero"`
}

// StartThreadParams is the JSON body for POST /v1/channels/{channel_id}/threads.
type StartThreadParams struct {
	Name                string          `json:"name"`
	Type                ChannelType     `json:"type"`
	AutoArchiveDuration Optional[int32] `json:"auto_archive_duration,omitzero"`
	RateLimitPerUser    Optional[int32] `json:"rate_limit_per_user,omitzero"`
	Invitable           Optional[bool]  `json:"invitable,omitzero"`
}

// ActiveThreads is the response for GET /v1/guilds/{guild_id}/threads/active.
type ActiveThreads struct {
	Threads []Channel      `json:"threads"`
	Members []ThreadMember `json:"members"`
}

// ArchivedThreads is the response for archived thread listing endpoints.
type ArchivedThreads struct {
	Threads []Channel      `json:"threads"`
	Members []ThreadMember `json:"members"`
	HasMore bool           `json:"has_more"`
}

// ListArchivedThreadsParams configures query parameters for archived thread listings.
type ListArchivedThreadsParams struct {
	Before string
	Limit  int
}

// ListThreadMembersParams configures query parameters for
// GET /v1/channels/{channel_id}/thread-members.
type ListThreadMembersParams struct {
	WithMember bool
	After      Snowflake
	Limit      int
}

// SearchThreadsParams configures query parameters for
// GET /v1/channels/{channel_id}/threads/search.
type SearchThreadsParams struct {
	Name      string
	Archived  Optional[bool]
	SortBy    string
	SortOrder string
	Limit     int
	Offset    int
	Tags      []Snowflake
}

// ThreadSearchResult is the response for GET /v1/channels/{channel_id}/threads/search.
type ThreadSearchResult struct {
	Threads      []Channel      `json:"threads,omitempty"`
	Members      []ThreadMember `json:"members,omitempty"`
	TotalResults int            `json:"total_results,omitempty"`
	HasMore      bool           `json:"has_more,omitempty"`
	RetryAfter   *float64       `json:"retry_after,omitempty"`
}
