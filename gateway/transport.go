package gateway

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"github.com/coder/websocket"
)

// DefaultMaxReadBytes caps incoming WebSocket frames (16 MiB).
const DefaultMaxReadBytes int64 = 16 << 20

// MessageType identifies whether a WebSocket frame carries text or binary data.
type MessageType int

const (
	MessageText MessageType = iota + 1
	MessageBinary
)

// Conn is the narrow WebSocket connection contract used by the Gateway client.
// Implementations must allow one concurrent reader and serialized writers.
type Conn interface {
	Read(ctx context.Context) (MessageType, []byte, error)
	Write(ctx context.Context, typ MessageType, data []byte) error
	Close(code CloseCode, reason string) error
}

// Dialer establishes WebSocket connections to a Gateway URL.
type Dialer interface {
	Dial(ctx context.Context, url string) (Conn, error)
}

// CoderDialer implements Dialer using github.com/coder/websocket with
// configurable HTTP client, headers, and frame size limit.
type CoderDialer struct {
	HTTPClient   *http.Client
	HTTPHeader   http.Header
	MaxReadBytes int64
}

// Dial establishes a WebSocket connection to targetURL and returns a Conn whose
// writes are serialized by an internal mutex.
func (d *CoderDialer) Dial(ctx context.Context, targetURL string) (Conn, error) {
	opts := &websocket.DialOptions{
		HTTPClient: d.HTTPClient,
		HTTPHeader: d.HTTPHeader,
	}
	wsConn, _, err := websocket.Dial(ctx, targetURL, opts)
	if err != nil {
		return nil, err
	}
	limit := d.MaxReadBytes
	if limit <= 0 {
		limit = DefaultMaxReadBytes
	}
	wsConn.SetReadLimit(limit)
	return &coderConn{conn: wsConn}, nil
}

type coderConn struct {
	conn    *websocket.Conn
	writeMu sync.Mutex
}

func (c *coderConn) Read(ctx context.Context) (MessageType, []byte, error) {
	typ, data, err := c.conn.Read(ctx)
	if err != nil {
		var ce websocket.CloseError
		if errors.As(err, &ce) {
			return 0, nil, &CloseError{Code: CloseCode(ce.Code), Reason: ce.Reason}
		}
		return 0, nil, err
	}
	if typ == websocket.MessageBinary {
		return MessageBinary, data, nil
	}
	return MessageText, data, nil
}

func (c *coderConn) Write(ctx context.Context, typ MessageType, data []byte) error {
	wsType := websocket.MessageText
	if typ == MessageBinary {
		wsType = websocket.MessageBinary
	}
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.conn.Write(ctx, wsType, data)
}

func (c *coderConn) Close(code CloseCode, reason string) error {
	return c.conn.Close(websocket.StatusCode(code), reason)
}
