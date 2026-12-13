package events

import "github.com/maybeizen/goflux/model"

// Ready represents the Fluxer Gateway READY dispatch event.
type Ready struct {
	Version          int           `json:"v"`
	User             model.User    `json:"user"`
	Guilds           []model.Guild `json:"guilds,omitempty"`
	SessionID        string        `json:"session_id"`
	ResumeGatewayURL string        `json:"resume_gateway_url,omitempty"`
	Shard            *[2]int       `json:"shard,omitempty"`
}

func (*Ready) EventType() string { return "READY" }
func (*Ready) IsLocal() bool     { return false }

// Resumed represents the Fluxer Gateway RESUMED dispatch event.
type Resumed struct{}

func (*Resumed) EventType() string { return "RESUMED" }
func (*Resumed) IsLocal() bool     { return false }

// Connected is a local lifecycle notification emitted when the client reaches
// an initial or resumed Gateway READY state.
type Connected struct {
	SessionID  string
	Generation uint64
	Resumed    bool
}

func (*Connected) EventType() string { return "LOCAL_CONNECTED" }
func (*Connected) IsLocal() bool     { return true }

// Disconnected is a local lifecycle notification emitted when a Gateway
// connection terminates.
type Disconnected struct {
	Generation uint64
	Err        error
}

func (*Disconnected) EventType() string { return "LOCAL_DISCONNECTED" }
func (*Disconnected) IsLocal() bool     { return true }

// Reconnecting is a local lifecycle notification emitted when the Gateway
// begins recovering a dropped connection.
type Reconnecting struct {
	Generation uint64
	Err        error
}

func (*Reconnecting) EventType() string { return "LOCAL_RECONNECTING" }
func (*Reconnecting) IsLocal() bool     { return true }

// SessionInvalidated is a local lifecycle notification emitted when the
// Gateway session cannot be resumed and fresh identification is required.
type SessionInvalidated struct {
	Generation uint64
}

func (*SessionInvalidated) EventType() string { return "LOCAL_SESSION_INVALIDATED" }
func (*SessionInvalidated) IsLocal() bool     { return true }

// ClientClosed is a local lifecycle notification emitted when goflux.Client
// closes gracefully.
type ClientClosed struct{}

func (*ClientClosed) EventType() string { return "LOCAL_CLIENT_CLOSED" }
func (*ClientClosed) IsLocal() bool     { return true }

// TerminalError is a local lifecycle notification emitted when the Gateway
// encounters an unrecoverable failure (such as 4004 Authentication Failed or
// exhausted reconnect attempts).
type TerminalError struct {
	Err error
}

func (*TerminalError) EventType() string { return "LOCAL_TERMINAL_ERROR" }
func (*TerminalError) IsLocal() bool     { return true }
