package gateway

import (
	"encoding/json"
	"fmt"

	"github.com/maybeizen/goflux/model"
)

// MaxClientFrameBytes is Fluxer's documented maximum client-to-server Gateway
// frame size (both on the wire and uncompressed; exceeding closes with 4002).
const MaxClientFrameBytes = 16384

// Envelope is the top-level JSON wire frame exchanged over the Fluxer Gateway.
type Envelope struct {
	Op   Opcode          `json:"op"`
	Data json.RawMessage `json:"d,omitempty"`
	Seq  *int64          `json:"s,omitempty"`
	Type string          `json:"t,omitempty"`
}

// DecodeEnvelope parses a raw JSON frame into an Envelope and verifies that
// the required `op` field is present.
func DecodeEnvelope(raw []byte) (Envelope, error) {
	var probe struct {
		Op   *Opcode         `json:"op"`
		Data json.RawMessage `json:"d"`
		Seq  *int64          `json:"s"`
		Type string          `json:"t"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return Envelope{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}
	if probe.Op == nil {
		return Envelope{}, fmt.Errorf("%w: missing op field", ErrInvalidPayload)
	}
	return Envelope{
		Op:   *probe.Op,
		Data: probe.Data,
		Seq:  probe.Seq,
		Type: probe.Type,
	}, nil
}

// EncodeCommand marshals a client-to-server Gateway command frame and enforces
// Fluxer's 16,384-byte client payload cap.
func EncodeCommand(op Opcode, data any) ([]byte, error) {
	out, err := json.Marshal(struct {
		Op   Opcode `json:"op"`
		Data any    `json:"d"`
	}{
		Op:   op,
		Data: data,
	})
	if err != nil {
		return nil, fmt.Errorf("gateway: marshal op %d payload: %w", op, err)
	}
	if len(out) > MaxClientFrameBytes {
		return nil, fmt.Errorf("%w: %d bytes exceeds %d", ErrFrameTooLarge, len(out), MaxClientFrameBytes)
	}
	return out, nil
}

// HelloData is the payload of OpcodeHello (op: 10).
type HelloData struct {
	HeartbeatInterval int `json:"heartbeat_interval"`
}

// IdentifyProperties describes the client environment sent in OpcodeIdentify.
type IdentifyProperties struct {
	OS      string `json:"os"`
	Browser string `json:"browser"`
	Device  string `json:"device"`
}

// PresenceUpdateData optionally sets initial bot presence in OpcodeIdentify.
type PresenceUpdateData struct {
	Status       string  `json:"status"`
	AFK          bool    `json:"afk,omitempty"`
	CustomStatus *string `json:"custom_status,omitempty"`
}

// IdentifyData is the payload of OpcodeIdentify (op: 2).
// Fluxer uses the raw bot token (without "Bot " prefix) and has no Discord
// gateway intents bitmask; event filtering uses IgnoredEvents and Flags.
type IdentifyData struct {
	Token         string              `json:"token"`
	Properties    IdentifyProperties  `json:"properties"`
	Presence      *PresenceUpdateData `json:"presence,omitempty"`
	IgnoredEvents []string            `json:"ignored_events,omitempty"`
	Flags         uint64              `json:"flags,omitempty"`
	Shard         *[2]int             `json:"shard,omitempty"`
}

// ResumeData is the payload of OpcodeResume (op: 6).
type ResumeData struct {
	Token     string `json:"token"`
	SessionID string `json:"session_id"`
	Seq       int64  `json:"seq"`
}

// ReadyData is the subset of the READY dispatch payload needed for Gateway
// session lifecycle management.
type ReadyData struct {
	Version          int        `json:"v"`
	User             model.User `json:"user"`
	SessionID        string     `json:"session_id"`
	ResumeGatewayURL string     `json:"resume_gateway_url,omitempty"`
	Shard            *[2]int    `json:"shard,omitempty"`
}

// GatewayErrorData is the payload of Fluxer's non-fatal OpcodeGatewayError
// (op: 12).
type GatewayErrorData struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// RateLimitedData is the payload of the RATE_LIMITED dispatch event.
type RateLimitedData struct {
	Opcode     Opcode  `json:"opcode"`
	RetryAfter float64 `json:"retry_after"`
}

// DispatchEvent is an immutable raw Gateway dispatch delivered to consumers
// without requiring the full typed event catalog (Phase 2B).
type DispatchEvent struct {
	Type       string
	Seq        *int64
	Data       json.RawMessage
	SessionID  string
	Generation uint64
}
