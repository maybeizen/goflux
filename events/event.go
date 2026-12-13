// Package events defines strongly typed Fluxer Gateway dispatch event models,
// local client lifecycle notifications, a centralized event decoding registry,
// and a concurrency-safe bounded event dispatcher.
//
// Package events depends only on github.com/maybeizen/goflux/model and the Go
// standard library.
package events

import "encoding/json"

// Event is implemented by every typed Fluxer Gateway dispatch event, raw
// event, and local client lifecycle notification.
type Event interface {
	// EventType returns the Fluxer Gateway dispatch name (for example,
	// "MESSAGE_CREATE") or the local lifecycle notification name (prefixed
	// with "LOCAL_").
	EventType() string

	// IsLocal reports whether the event was synthesized locally by GoFlux
	// (such as Connected or ClientClosed) rather than received as a Fluxer
	// Gateway dispatch.
	IsLocal() bool
}

// RawEvent preserves an incoming Fluxer Gateway dispatch without requiring a
// typed schema. Unknown future Gateway dispatches are delivered as *RawEvent
// with Unknown set to true.
type RawEvent struct {
	Type       string
	Data       json.RawMessage
	Seq        *int64
	SessionID  string
	Generation uint64
	Unknown    bool
}

// EventType returns the raw Gateway dispatch name.
func (e *RawEvent) EventType() string { return e.Type }

// IsLocal reports false because RawEvent originates from the Gateway.
func (*RawEvent) IsLocal() bool { return false }
