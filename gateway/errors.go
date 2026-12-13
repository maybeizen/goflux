package gateway

import (
	"errors"
	"fmt"
)

var (
	// ErrEmptyToken is returned when a bot token is missing or contains control characters.
	ErrEmptyToken = errors.New("gateway: bot token must be non-empty and contain no control characters")

	// ErrInvalidURL is returned when a Gateway WebSocket URL is malformed.
	ErrInvalidURL = errors.New("gateway: invalid WebSocket URL")

	// ErrInsecureScheme is returned when a ws:// URL is used without AllowInsecureWS.
	ErrInsecureScheme = errors.New("gateway: insecure ws:// scheme requires AllowInsecureWS")

	// ErrAlreadyOpen is returned when Open is called on a client that is already active.
	ErrAlreadyOpen = errors.New("gateway: client is already open")

	// ErrNotConnected is returned when an operation requires an active connection.
	ErrNotConnected = errors.New("gateway: not connected")

	// ErrClosed is returned when an operation is attempted on a closed client.
	ErrClosed = errors.New("gateway: client is closed")

	// ErrFrameTooLarge is returned when an outgoing frame exceeds MaxClientFrameBytes
	// or an incoming frame exceeds MaxReadBytes.
	ErrFrameTooLarge = errors.New("gateway: frame exceeds size limit")

	// ErrDecompressedTooLarge is returned when a compressed frame expands beyond
	// MaxDecompressedBytes (decompression bomb protection).
	ErrDecompressedTooLarge = errors.New("gateway: decompressed payload exceeds limit")

	// ErrInvalidPayload is returned when an incoming Gateway frame cannot be decoded.
	ErrInvalidPayload = errors.New("gateway: invalid protocol payload")

	// ErrHeartbeatTimeout is returned when a heartbeat ACK is not received before
	// the next heartbeat interval.
	ErrHeartbeatTimeout = errors.New("gateway: heartbeat acknowledgement timeout")

	// ErrMaxReconnectAttempts is returned when reconnect attempts are exhausted.
	ErrMaxReconnectAttempts = errors.New("gateway: maximum reconnect attempts reached")
)

// CloseError represents a WebSocket close frame received from the Gateway.
type CloseError struct {
	Code   CloseCode
	Reason string
}

// Error implements the error interface.
func (e *CloseError) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("gateway: closed with code %d: %s", e.Code, e.Reason)
	}
	return fmt.Sprintf("gateway: closed with code %d", e.Code)
}

// Is allows errors.Is matching against another *CloseError by Code.
func (e *CloseError) Is(target error) bool {
	t, ok := target.(*CloseError)
	if !ok || t == nil {
		return false
	}
	return e.Code == t.Code
}
