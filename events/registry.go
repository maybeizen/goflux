package events

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"sync"
)

// ErrDecodeEvent is the sentinel error matched by errors.Is on *DecodeError.
var ErrDecodeEvent = errors.New("events: decode gateway event")

// DecodeError reports a malformed JSON payload for a recognized Fluxer Gateway
// dispatch event while preserving the raw payload bytes for inspection.
type DecodeError struct {
	EventType string
	Raw       json.RawMessage
	Err       error
}

// Error returns a human-readable description of the decode failure without
// dumping raw payload contents that might contain sensitive user data.
func (e *DecodeError) Error() string {
	return fmt.Sprintf("events: decode %s: %v", e.EventType, e.Err)
}

// Unwrap returns the underlying JSON decoding error.
func (e *DecodeError) Unwrap() error { return e.Err }

// Is reports whether target matches ErrDecodeEvent.
func (e *DecodeError) Is(target error) bool { return target == ErrDecodeEvent }

// Factory constructs a fresh zero-valued pointer to a typed Event ready for
// json.Unmarshal.
type Factory func() Event

// Registry maps Fluxer Gateway dispatch event names (e.g. "MESSAGE_CREATE") to
// strongly typed Go event decoders. Registry is safe for concurrent use.
type Registry struct {
	mu        sync.RWMutex
	factories map[string]Factory
}

// NewRegistry returns a Registry pre-populated with all verified Fluxer Gateway
// dispatch events supported by GoFlux.
func NewRegistry() *Registry {
	r := &Registry{
		factories: map[string]Factory{
			"READY":                         func() Event { return &Ready{} },
			"RESUMED":                       func() Event { return &Resumed{} },
			"MESSAGE_CREATE":                func() Event { return &MessageCreate{} },
			"MESSAGE_UPDATE":                func() Event { return &MessageUpdate{} },
			"MESSAGE_DELETE":                func() Event { return &MessageDelete{} },
			"MESSAGE_DELETE_BULK":           func() Event { return &MessageDeleteBulk{} },
			"CHANNEL_CREATE":                func() Event { return &ChannelCreate{} },
			"CHANNEL_UPDATE":                func() Event { return &ChannelUpdate{} },
			"CHANNEL_DELETE":                func() Event { return &ChannelDelete{} },
			"CHANNEL_PINS_UPDATE":           func() Event { return &ChannelPinsUpdate{} },
			"GUILD_CREATE":                  func() Event { return &GuildCreate{} },
			"GUILD_UPDATE":                  func() Event { return &GuildUpdate{} },
			"GUILD_DELETE":                  func() Event { return &GuildDelete{} },
			"GUILD_BAN_ADD":                 func() Event { return &GuildBanAdd{} },
			"GUILD_BAN_REMOVE":              func() Event { return &GuildBanRemove{} },
			"GUILD_MEMBER_ADD":              func() Event { return &GuildMemberAdd{} },
			"GUILD_MEMBER_UPDATE":           func() Event { return &GuildMemberUpdate{} },
			"GUILD_MEMBER_REMOVE":           func() Event { return &GuildMemberRemove{} },
			"GUILD_ROLE_CREATE":             func() Event { return &GuildRoleCreate{} },
			"GUILD_ROLE_UPDATE":             func() Event { return &GuildRoleUpdate{} },
			"GUILD_ROLE_DELETE":             func() Event { return &GuildRoleDelete{} },
			"MESSAGE_REACTION_ADD":          func() Event { return &MessageReactionAdd{} },
			"MESSAGE_REACTION_REMOVE":       func() Event { return &MessageReactionRemove{} },
			"MESSAGE_REACTION_REMOVE_ALL":   func() Event { return &MessageReactionRemoveAll{} },
			"MESSAGE_REACTION_REMOVE_EMOJI": func() Event { return &MessageReactionRemoveEmoji{} },
			"USER_UPDATE":                   func() Event { return &UserUpdate{} },
			"PRESENCE_UPDATE":               func() Event { return &PresenceUpdate{} },
			"TYPING_START":                  func() Event { return &TypingStart{} },
			"WEBHOOKS_UPDATE":               func() Event { return &WebhooksUpdate{} },
			"INVITE_CREATE":                 func() Event { return &InviteCreate{} },
			"INVITE_DELETE":                 func() Event { return &InviteDelete{} },
			"GUILD_EMOJIS_UPDATE":           func() Event { return &GuildEmojisUpdate{} },
			"GUILD_STICKERS_UPDATE":         func() Event { return &GuildStickersUpdate{} },
			"THREAD_CREATE":                 func() Event { return &ThreadCreate{} },
			"THREAD_UPDATE":                 func() Event { return &ThreadUpdate{} },
			"THREAD_DELETE":                 func() Event { return &ThreadDelete{} },
			"THREAD_LIST_SYNC":              func() Event { return &ThreadListSync{} },
			"THREAD_MEMBER_UPDATE":          func() Event { return &ThreadMemberUpdate{} },
			"THREAD_MEMBERS_UPDATE":         func() Event { return &ThreadMembersUpdate{} },
		},
	}
	return r
}

// Register associates eventType with factory. Calls with an empty eventType or
// nil factory are ignored.
func (r *Registry) Register(eventType string, factory Factory) {
	if eventType == "" || factory == nil {
		return
	}
	r.mu.Lock()
	r.factories[eventType] = factory
	r.mu.Unlock()
}

// Has reports whether eventType has a registered typed decoder.
func (r *Registry) Has(eventType string) bool {
	r.mu.RLock()
	_, ok := r.factories[eventType]
	r.mu.RUnlock()
	return ok
}

// KnownEvents returns a sorted list of all registered Gateway dispatch event
// names.
func (r *Registry) KnownEvents() []string {
	r.mu.RLock()
	names := make([]string, 0, len(r.factories))
	for name := range r.factories {
		names = append(names, name)
	}
	r.mu.RUnlock()
	sort.Strings(names)
	return names
}

// Decode converts an incoming Fluxer Gateway dispatch into a typed Event and a
// defensive RawEvent snapshot.
//
// For unrecognized event types, Decode returns (raw, raw, nil) with
// raw.Unknown set to true so callers can deliver unknown events forward-
// compatibly without failing the connection.
//
// For recognized event types with malformed JSON, Decode returns (nil, raw,
// *DecodeError) so callers can report the decode failure and still inspect or
// forward the raw payload.
func (r *Registry) Decode(eventType string, data json.RawMessage, seq *int64, sessionID string, generation uint64) (Event, *RawEvent, error) {
	var dataCopy json.RawMessage
	if len(data) > 0 {
		dataCopy = make(json.RawMessage, len(data))
		copy(dataCopy, data)
	}
	var seqCopy *int64
	if seq != nil {
		v := *seq
		seqCopy = &v
	}

	r.mu.RLock()
	factory, ok := r.factories[eventType]
	r.mu.RUnlock()

	raw := &RawEvent{
		Type:       eventType,
		Data:       dataCopy,
		Seq:        seqCopy,
		SessionID:  sessionID,
		Generation: generation,
		Unknown:    !ok,
	}

	if !ok {
		return raw, raw, nil
	}

	ev := factory()
	trimmed := bytes.TrimSpace(dataCopy)
	if len(trimmed) > 0 && !bytes.Equal(trimmed, []byte("null")) {
		if err := json.Unmarshal(trimmed, ev); err != nil {
			return nil, raw, &DecodeError{
				EventType: eventType,
				Raw:       dataCopy,
				Err:       err,
			}
		}
	}
	return ev, raw, nil
}
