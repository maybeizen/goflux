package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

var errServerReconnect = errors.New("gateway: server requested reconnect")

// Client manages a single Fluxer Gateway v1 connection, including handshake,
// authentication, heartbeats, sequence tracking, automatic reconnection,
// session resumption, optional zstd-stream compression, and bounded raw
// dispatch delivery.
type Client struct {
	cfg   Config
	state sessionState

	mu       sync.Mutex
	open     bool
	runCtx   context.Context
	runAbort context.CancelFunc
	doneCh   chan struct{}

	activeMu    sync.Mutex
	activeConn  Conn
	activeCodec *ZstdStreamCodec
	activeWrite sync.Mutex
}

// New validates opts and returns an idle Gateway Client. New performs no
// network I/O and starts no goroutines.
func New(opts ...Option) (*Client, error) {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if err := validateConfig(&cfg); err != nil {
		return nil, err
	}
	return &Client{cfg: cfg}, nil
}

// Snapshot returns an immutable, concurrency-safe copy of the current
// connection state, session metadata, sequence number, and heartbeat latency.
func (c *Client) Snapshot() SessionSnapshot {
	return c.state.snapshot()
}

// Done returns a channel that is closed when the active Gateway supervisor
// exits (due to Close or a terminal error). If the client is not currently
// open, Done returns an already-closed channel.
func (c *Client) Done() <-chan struct{} {
	c.mu.Lock()
	ch := c.doneCh
	c.mu.Unlock()
	if ch == nil {
		closed := make(chan struct{})
		close(closed)
		return closed
	}
	return ch
}

// Open starts the Gateway lifecycle and blocks until the initial session
// reaches READY, a fatal error occurs, or ctx is canceled.
//
// Calling Open while the client is already open returns ErrAlreadyOpen.
// If ctx is canceled before initial READY, Open cleanly stops all background
// goroutines and returns ctx.Err().
func (c *Client) Open(ctx context.Context) error {
	c.mu.Lock()
	if c.open {
		c.mu.Unlock()
		return ErrAlreadyOpen
	}
	runCtx, runAbort := context.WithCancel(context.Background())
	doneCh := make(chan struct{})
	c.open = true
	c.runCtx = runCtx
	c.runAbort = runAbort
	c.doneCh = doneCh
	c.mu.Unlock()

	readyCh := make(chan error, 1)
	dispatchCh := make(chan DispatchEvent, c.cfg.DispatchQueueSize)
	dispatchDone := make(chan struct{})

	go c.runDispatchWorker(runCtx, dispatchCh, dispatchDone)
	go c.runSupervisor(runCtx, readyCh, dispatchCh, dispatchDone, doneCh)

	select {
	case err := <-readyCh:
		if err != nil {
			_ = c.Close()
			return err
		}
		return nil
	case <-ctx.Done():
		_ = c.Close()
		return ctx.Err()
	}
}

// Close gracefully terminates the Gateway connection (sending close code 1000
// so Fluxer ends the session cleanly), cancels any pending reconnect backoff,
// and waits for all background goroutines to exit. Close is idempotent.
//
// Do not call Close synchronously from inside a DispatchHandler callback;
// cancel the parent context or invoke Close from another goroutine instead.
func (c *Client) Close() error {
	c.mu.Lock()
	if !c.open {
		c.mu.Unlock()
		return nil
	}
	abort := c.runAbort
	doneCh := c.doneCh
	c.mu.Unlock()

	c.state.setState(StateClosing)
	abort()
	c.closeActiveConn(CloseNormal, "client shutdown")
	<-doneCh

	c.mu.Lock()
	if c.doneCh == doneCh {
		c.open = false
		c.state.setState(StateDisconnected)
	}
	c.mu.Unlock()
	return nil
}

// SendCommand encodes and writes a client-to-server Gateway command frame on
// the active WebSocket connection (compressing automatically when zstd-stream
// is enabled). Returns ErrNotConnected if no connection is currently active.
func (c *Client) SendCommand(ctx context.Context, op Opcode, data any) error {
	c.activeWrite.Lock()
	defer c.activeWrite.Unlock()

	c.activeMu.Lock()
	conn := c.activeConn
	codec := c.activeCodec
	c.activeMu.Unlock()

	if conn == nil {
		return ErrNotConnected
	}
	return c.writeCommandLocked(ctx, conn, codec, op, data)
}

func (c *Client) writeCommand(ctx context.Context, conn Conn, codec *ZstdStreamCodec, op Opcode, data any) error {
	c.activeWrite.Lock()
	defer c.activeWrite.Unlock()
	return c.writeCommandLocked(ctx, conn, codec, op, data)
}

func (c *Client) writeCommandLocked(ctx context.Context, conn Conn, codec *ZstdStreamCodec, op Opcode, data any) error {
	plain, err := EncodeCommand(op, data)
	if err != nil {
		return err
	}
	if codec != nil {
		compressed, err := codec.Compress(plain)
		if err != nil {
			return err
		}
		return conn.Write(ctx, MessageBinary, compressed)
	}
	return conn.Write(ctx, MessageText, plain)
}

func (c *Client) setActiveConn(conn Conn, codec *ZstdStreamCodec) {
	c.activeMu.Lock()
	c.activeConn = conn
	c.activeCodec = codec
	c.activeMu.Unlock()
}

func (c *Client) closeActiveConn(code CloseCode, reason string) {
	c.activeMu.Lock()
	conn := c.activeConn
	c.activeMu.Unlock()
	if conn != nil {
		_ = conn.Close(code, reason)
	}
}

func (c *Client) reportError(err error) {
	if c.cfg.Logger != nil {
		c.cfg.Logger.Error("gateway error", "err", c.redact(err.Error()))
	}
	if c.cfg.ErrorHandler != nil {
		c.cfg.ErrorHandler(err)
	}
}

func (c *Client) redact(s string) string {
	return strings.ReplaceAll(s, c.cfg.Token, "[REDACTED]")
}

func (c *Client) runDispatchWorker(ctx context.Context, ch <-chan DispatchEvent, done chan<- struct{}) {
	defer close(done)
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-ch:
			if !ok {
				return
			}
			c.invokeDispatchHandler(ctx, ev)
			// Advance acknowledged sequence ONLY after consumer processing and
			// only if the event still belongs to the active session.
			c.state.advanceSeq(ev.SessionID, ev.Seq)
		}
	}
}

func (c *Client) invokeDispatchHandler(ctx context.Context, ev DispatchEvent) {
	defer func() {
		if r := recover(); r != nil {
			c.reportError(fmt.Errorf("gateway: dispatch handler panic on %s: %v", ev.Type, r))
		}
	}()
	c.cfg.DispatchHandler(ctx, ev)
}

func (c *Client) runSupervisor(
	runCtx context.Context,
	readyCh chan<- error,
	dispatchCh chan DispatchEvent,
	dispatchDone <-chan struct{},
	doneCh chan<- struct{},
) {
	defer func() {
		close(dispatchCh)
		<-dispatchDone
		c.state.setState(StateDisconnected)
		close(doneCh)
	}()

	var initialSignaled bool
	signalInitial := func(err error) {
		if !initialSignaled {
			initialSignaled = true
			readyCh <- err
		}
	}

	attempt := 0
	for {
		reachedReady, err := c.runSingleConnection(runCtx, dispatchCh, func() {
			attempt = 0
			signalInitial(nil)
		})
		if runCtx.Err() != nil {
			signalInitial(runCtx.Err())
			return
		}
		if reachedReady {
			attempt = 0
		}

		action := classifyConnectionError(err)
		if action == ActionFatal {
			c.reportError(err)
			signalInitial(err)
			return
		}
		if action == ActionReidentify {
			c.state.clearSession()
		}

		attempt++
		if c.cfg.ReconnectPolicy.MaxAttempts > 0 && attempt > c.cfg.ReconnectPolicy.MaxAttempts {
			maxErr := fmt.Errorf("%w: last error: %w", ErrMaxReconnectAttempts, err)
			c.reportError(maxErr)
			signalInitial(maxErr)
			return
		}

		c.reportError(err)
		c.state.setState(StateReconnecting)
		delay := c.cfg.ReconnectPolicy.delayForAttempt(attempt)
		if sleepErr := c.cfg.Clock.Sleep(runCtx, delay); sleepErr != nil {
			signalInitial(sleepErr)
			return
		}
	}
}

func classifyConnectionError(err error) RecoveryAction {
	var ce *CloseError
	if errors.As(err, &ce) {
		return ClassifyCloseCode(ce.Code)
	}
	return ActionResume
}

func (c *Client) resolveTargetURL() string {
	base := c.cfg.GatewayURL
	if _, resumeURL, _, ok := c.state.resumeInfo(); ok && resumeURL != "" {
		if isTrustedResumeURL(c.cfg.GatewayURL, resumeURL, c.cfg.AllowInsecureWS) {
			base = resumeURL
		} else {
			c.reportError(fmt.Errorf("%w: ignoring untrusted resume_gateway_url", ErrInvalidURL))
		}
	}
	// Both c.cfg.GatewayURL and trusted resumeURL are already validated.
	u, _ := BuildGatewayURL(base, c.cfg.Version, c.cfg.Compress, c.cfg.AllowInsecureWS)
	return u
}

func (c *Client) runSingleConnection(
	runCtx context.Context,
	dispatchCh chan<- DispatchEvent,
	onReady func(),
) (bool, error) {
	gen := c.state.nextGeneration()
	c.state.setState(StateConnecting)

	targetURL := c.resolveTargetURL()

	dialCtx, dialCancel := context.WithTimeout(runCtx, c.cfg.DialTimeout)
	conn, err := c.cfg.Dialer.Dial(dialCtx, targetURL)
	dialCancel()
	if err != nil {
		return false, fmt.Errorf("gateway: dial: %s", c.redact(err.Error()))
	}

	var codec *ZstdStreamCodec
	if c.cfg.Compress {
		codec = NewZstdStreamCodec(c.cfg.MaxDecompressedBytes)
	}
	c.setActiveConn(conn, codec)

	connCtx, connCancel := context.WithCancel(runCtx)
	hbErrCh := make(chan error, 1)
	var hbDone chan struct{}

	defer func() {
		connCancel()
		closeCode := CloseUnknownError // 4000 preserves session for Resume on reconnect
		if runCtx.Err() != nil {
			closeCode = CloseNormal // 1000 ends session cleanly on intentional shutdown
		}
		_ = conn.Close(closeCode, "connection closed")
		if hbDone != nil {
			<-hbDone
		}
		// Acquire activeWrite before clearing activeConn/activeCodec and
		// closing codec so SendCommand cannot race with codec.Close().
		c.activeWrite.Lock()
		c.setActiveConn(nil, nil)
		if codec != nil {
			codec.Close()
		}
		c.activeWrite.Unlock()
	}()

	c.state.setState(StateHandshaking)
	rawHello, err := c.readRawPayload(connCtx, conn, codec)
	if err != nil {
		return false, err
	}
	helloEnv, err := DecodeEnvelope(rawHello)
	if err != nil || helloEnv.Op != OpcodeHello {
		return false, fmt.Errorf("%w: expected Hello (op 10)", ErrInvalidPayload)
	}
	var hello HelloData
	if err := json.Unmarshal(helloEnv.Data, &hello); err != nil || hello.HeartbeatInterval <= 0 {
		return false, fmt.Errorf("%w: invalid Hello heartbeat_interval", ErrInvalidPayload)
	}

	hbDone = make(chan struct{})
	go c.runHeartbeat(connCtx, connCancel, conn, codec, time.Duration(hello.HeartbeatInterval)*time.Millisecond, hbErrCh, hbDone)

	if err := c.sendAuth(connCtx, conn, codec); err != nil {
		return false, err
	}

	reachedReady := false
	for {
		raw, err := c.readRawPayload(connCtx, conn, codec)
		if err != nil {
			select {
			case hbErr := <-hbErrCh:
				return reachedReady, hbErr
			default:
				return reachedReady, err
			}
		}

		env, err := DecodeEnvelope(raw)
		if err != nil {
			c.reportError(err)
			continue
		}

		switch env.Op {
		case OpcodeHeartbeat:
			if err := c.writeCommand(connCtx, conn, codec, OpcodeHeartbeat, c.state.heartbeatSeq()); err != nil {
				return reachedReady, err
			}
		case OpcodeHeartbeatACK:
			c.state.markHeartbeatACK(c.cfg.Clock.Now())
		case OpcodeReconnect:
			return reachedReady, errServerReconnect
		case OpcodeInvalidSession:
			// Fluxer always sends d: false and keeps the socket open for fresh Identify.
			c.state.clearSession()
			if err := c.sendIdentify(connCtx, conn, codec); err != nil {
				return reachedReady, err
			}
		case OpcodeGatewayError:
			var gwErr GatewayErrorData
			_ = json.Unmarshal(env.Data, &gwErr)
			c.reportError(fmt.Errorf("gateway: server error %s: %s", gwErr.Code, gwErr.Message))
		case OpcodeDispatch:
			switch env.Type {
			case "READY":
				var ready ReadyData
				if err := json.Unmarshal(env.Data, &ready); err != nil {
					return reachedReady, fmt.Errorf("%w: decode READY: %w", ErrInvalidPayload, err)
				}
				c.state.setReady(ready.SessionID, ready.ResumeGatewayURL)
				reachedReady = true
				onReady()
			case "RESUMED":
				c.state.setState(StateReady)
				reachedReady = true
				onReady()
			}

			snap := c.state.snapshot()
			if c.cfg.DispatchHandler == nil {
				c.state.advanceSeq(snap.SessionID, env.Seq)
				continue
			}

			ev := DispatchEvent{
				Type:       env.Type,
				Seq:        env.Seq,
				Data:       env.Data,
				SessionID:  snap.SessionID,
				Generation: gen,
			}
			select {
			case dispatchCh <- ev:
			case <-connCtx.Done():
				return reachedReady, connCtx.Err()
			}
		default:
			// Forward-compatible: ignore unknown server opcodes.
		}
	}
}

func (c *Client) readRawPayload(ctx context.Context, conn Conn, codec *ZstdStreamCodec) ([]byte, error) {
	if codec != nil {
		return codec.NextPayload(ctx, func(fctx context.Context) ([]byte, error) {
			_, data, err := conn.Read(fctx)
			return data, err
		})
	}
	_, data, err := conn.Read(ctx)
	return data, err
}

func (c *Client) sendAuth(ctx context.Context, conn Conn, codec *ZstdStreamCodec) error {
	if sessionID, _, seq, ok := c.state.resumeInfo(); ok {
		c.state.setState(StateResuming)
		return c.writeCommand(ctx, conn, codec, OpcodeResume, ResumeData{
			Token:     c.cfg.Token,
			SessionID: sessionID,
			Seq:       seq,
		})
	}
	return c.sendIdentify(ctx, conn, codec)
}

func (c *Client) sendIdentify(ctx context.Context, conn Conn, codec *ZstdStreamCodec) error {
	c.state.setState(StateIdentifying)
	return c.writeCommand(ctx, conn, codec, OpcodeIdentify, IdentifyData{
		Token:         c.cfg.Token,
		Properties:    c.cfg.Properties,
		Presence:      c.cfg.Presence,
		IgnoredEvents: c.cfg.IgnoredEvents,
		Flags:         c.cfg.IdentifyFlags,
		Shard:         c.cfg.Shard,
	})
}

func (c *Client) runHeartbeat(
	connCtx context.Context,
	connCancel context.CancelFunc,
	conn Conn,
	codec *ZstdStreamCodec,
	interval time.Duration,
	hbErrCh chan<- error,
	done chan<- struct{},
) {
	defer close(done)
	for {
		if err := c.cfg.Clock.Sleep(connCtx, interval); err != nil {
			return
		}
		if !c.state.markHeartbeatSent(c.cfg.Clock.Now()) {
			hbErrCh <- ErrHeartbeatTimeout
			connCancel()
			_ = conn.Close(CloseUnknownError, "heartbeat timeout")
			return
		}
		if err := c.writeCommand(connCtx, conn, codec, OpcodeHeartbeat, c.state.heartbeatSeq()); err != nil {
			hbErrCh <- err
			connCancel()
			_ = conn.Close(CloseUnknownError, "heartbeat write failed")
			return
		}
	}
}
