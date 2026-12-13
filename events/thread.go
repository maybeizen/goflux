package events

import "github.com/maybeizen/goflux/model"

// ThreadCreate represents the Fluxer Gateway THREAD_CREATE dispatch event.
type ThreadCreate struct {
	model.Channel
	NewlyCreated bool `json:"newly_created,omitempty"`
}

func (*ThreadCreate) EventType() string { return "THREAD_CREATE" }
func (*ThreadCreate) IsLocal() bool     { return false }

// ThreadUpdate represents the Fluxer Gateway THREAD_UPDATE dispatch event.
type ThreadUpdate struct {
	model.Channel
}

func (*ThreadUpdate) EventType() string { return "THREAD_UPDATE" }
func (*ThreadUpdate) IsLocal() bool     { return false }

// ThreadDelete represents the Fluxer Gateway THREAD_DELETE dispatch event.
type ThreadDelete struct {
	ID       model.Snowflake   `json:"id"`
	GuildID  model.Snowflake   `json:"guild_id"`
	ParentID model.Snowflake   `json:"parent_id"`
	Type     model.ChannelType `json:"type"`
}

func (*ThreadDelete) EventType() string { return "THREAD_DELETE" }
func (*ThreadDelete) IsLocal() bool     { return false }

// ThreadListSync represents the Fluxer Gateway THREAD_LIST_SYNC dispatch event.
type ThreadListSync struct {
	GuildID    model.Snowflake      `json:"guild_id"`
	ChannelIDs []model.Snowflake    `json:"channel_ids,omitempty"`
	Threads    []model.Channel      `json:"threads"`
	Members    []model.ThreadMember `json:"members"`
}

func (*ThreadListSync) EventType() string { return "THREAD_LIST_SYNC" }
func (*ThreadListSync) IsLocal() bool     { return false }

// ThreadMemberUpdate represents the Fluxer Gateway THREAD_MEMBER_UPDATE dispatch event.
type ThreadMemberUpdate struct {
	model.ThreadMember
	GuildID model.Snowflake `json:"guild_id"`
}

func (*ThreadMemberUpdate) EventType() string { return "THREAD_MEMBER_UPDATE" }
func (*ThreadMemberUpdate) IsLocal() bool     { return false }

// ThreadMembersUpdate represents the Fluxer Gateway THREAD_MEMBERS_UPDATE dispatch event.
type ThreadMembersUpdate struct {
	ID               model.Snowflake      `json:"id"`
	GuildID          model.Snowflake      `json:"guild_id"`
	MemberCount      int32                `json:"member_count"`
	AddedMembers     []model.ThreadMember `json:"added_members,omitempty"`
	RemovedMemberIDs []model.Snowflake    `json:"removed_member_ids,omitempty"`
}

func (*ThreadMembersUpdate) EventType() string { return "THREAD_MEMBERS_UPDATE" }
func (*ThreadMembersUpdate) IsLocal() bool     { return false }
