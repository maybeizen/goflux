package goflux

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/maybeizen/goflux/discovery"
	"github.com/maybeizen/goflux/events"
	"github.com/maybeizen/goflux/gateway"
	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

// Client is the primary high-level GoFlux bot client. It composes instance
// discovery, authenticated REST requests, Gateway lifecycle management, typed
// event decoding, and bounded event dispatching without any global state.
type Client struct {
	cfg        Config
	token      string
	registry   *events.Registry
	dispatcher *events.Dispatcher

	mu          sync.RWMutex
	rest        *rest.Client
	gw          *gateway.Client
	open        bool
	ready       bool
	botUser     *model.User
	terminalErr error
	doneCh      chan struct{}
	closeDone   func()
	watchDone   chan struct{}
	closeCtx    context.Context
	closeCancel context.CancelFunc
}

// New validates token and opts and returns an idle *Client. New performs no
// network I/O and launches no goroutines. Call Open to connect to the Fluxer
// Gateway.
func New(token string, opts ...Option) (*Client, error) {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" || hasDisallowedTokenChar(trimmed) {
		return nil, ErrEmptyToken
	}

	cfg := Config{
		ShutdownTimeout: DefaultShutdownTimeout,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.ShutdownTimeout <= 0 {
		cfg.ShutdownTimeout = DefaultShutdownTimeout
	}

	reg := cfg.Registry
	if reg == nil {
		reg = events.NewRegistry()
	}

	c := &Client{
		cfg:      cfg,
		token:    trimmed,
		registry: reg,
	}

	dispCfg := cfg.Dispatcher
	if dispCfg.ErrorHandler == nil {
		dispCfg.ErrorHandler = c.reportError
	}
	c.dispatcher = events.NewDispatcher(dispCfg)

	if cfg.RESTClient != nil {
		c.rest = cfg.RESTClient
		return c, nil
	}

	if cfg.APIBaseURL != "" || cfg.InstanceURL == "" {
		apiBase := cfg.APIBaseURL
		if apiBase == "" {
			apiBase = discovery.DefaultInstanceURL + "/api/v1"
		}
		rc, err := rest.New(rest.Config{
			Token:             trimmed,
			APIBaseURL:        apiBase,
			AllowInsecureHTTP: cfg.AllowInsecure,
			HTTPClient:        cfg.HTTPClient,
			Clock:             cfg.Clock,
		})
		if err != nil {
			return nil, err
		}
		c.rest = rc
		return c, nil
	}

	// Self-hosted InstanceURL without explicit APIBaseURL: validate discovery
	// config synchronously without making network requests.
	if _, err := discovery.NewResolver(discovery.Config{
		InstanceURL:       cfg.InstanceURL,
		AllowInsecureHTTP: cfg.AllowInsecure,
		HTTPClient:        cfg.HTTPClient,
	}); err != nil {
		return nil, err
	}
	return c, nil
}

// REST returns the underlying low-level *rest.Client. For self-hosted clients
// configured with only WithInstanceURL, REST returns nil until Open completes
// instance discovery.
func (c *Client) REST() *rest.Client {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.rest
}

// Gateway returns the active low-level *gateway.Client, or nil before Open.
func (c *Client) Gateway() *gateway.Client {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.gw
}

// IsReady reports whether the client currently holds a ready Gateway session.
func (c *Client) IsReady() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.ready
}

// BotUser returns a defensive copy of the authenticated bot user populated from
// Gateway READY, or nil if READY has not been received yet.
func (c *Client) BotUser() *model.User {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.botUser == nil {
		return nil
	}
	cp := *c.botUser
	return &cp
}

// TerminalErr returns the unrecoverable Gateway error that terminated the
// client after Open, or nil if none has occurred.
func (c *Client) TerminalErr() error {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.terminalErr
}

// Done returns a channel that closes when the client's active Gateway session
// ends (either via Close or a terminal Gateway error). Before Open, Done
// returns an already-closed channel.
func (c *Client) Done() <-chan struct{} {
	c.mu.RLock()
	ch := c.doneCh
	c.mu.RUnlock()
	if ch == nil {
		closed := make(chan struct{})
		close(closed)
		return closed
	}
	return ch
}

// Open resolves instance/Gateway endpoints as needed, starts the bounded event
// dispatcher, and connects to the Fluxer Gateway, blocking until initial READY
// is received, a fatal error occurs, or ctx is cancelled.
//
// A Client has a single lifecycle: once Close has been called or Open fails
// after starting the dispatcher, create a new Client via New.
func (c *Client) Open(ctx context.Context) error {
	c.mu.Lock()
	if c.open {
		c.mu.Unlock()
		return ErrAlreadyOpen
	}
	doneCh := make(chan struct{})
	var doneOnce sync.Once
	closeDone := func() { doneOnce.Do(func() { close(doneCh) }) }
	closeCtx, closeCancel := context.WithCancel(context.Background())
	c.open = true
	c.doneCh = doneCh
	c.closeDone = closeDone
	c.closeCtx = closeCtx
	c.closeCancel = closeCancel
	c.terminalErr = nil
	rc := c.rest
	c.mu.Unlock()

	cleanupFailure := func() {
		closeCancel()
		shutCtx, cancel := context.WithTimeout(context.Background(), c.cfg.ShutdownTimeout)
		_ = c.dispatcher.Shutdown(shutCtx)
		cancel()
		c.mu.Lock()
		c.open = false
		c.ready = false
		c.gw = nil
		closeDone()
		c.mu.Unlock()
	}

	if err := c.dispatcher.Start(); err != nil {
		cleanupFailure()
		return err
	}

	gwURL := c.cfg.GatewayURL
	if rc == nil {
		discoveredRC, res, err := rest.Discover(ctx, discovery.Config{
			InstanceURL:       c.cfg.InstanceURL,
			AllowInsecureHTTP: c.cfg.AllowInsecure,
			HTTPClient:        c.cfg.HTTPClient,
		}, rest.Config{
			Token:             c.token,
			AllowInsecureHTTP: c.cfg.AllowInsecure,
			HTTPClient:        c.cfg.HTTPClient,
			Clock:             c.cfg.Clock,
		})
		if err != nil {
			cleanupFailure()
			return err
		}
		rc = discoveredRC
		c.mu.Lock()
		c.rest = rc
		c.mu.Unlock()
		if gwURL == "" && res.GatewayURL != "" {
			gwURL = res.GatewayURL
		}
	}

	if gwURL == "" {
		info, err := rc.GatewayBot(ctx)
		if err != nil {
			cleanupFailure()
			return err
		}
		gwURL = info.URL
	}

	gwOpts := []gateway.Option{
		gateway.WithToken(c.token),
		gateway.WithGatewayURL(gwURL),
		gateway.WithAllowInsecureWS(c.cfg.AllowInsecure),
		gateway.WithCompression(c.cfg.Compression),
		gateway.WithReconnectPolicy(c.cfg.ReconnectPolicy),
		gateway.WithDispatchHandler(c.handleGatewayDispatch),
		gateway.WithErrorHandler(c.handleGatewayError),
	}
	if c.cfg.Dialer != nil {
		gwOpts = append(gwOpts, gateway.WithDialer(c.cfg.Dialer))
	}
	if c.cfg.Clock != nil {
		gwOpts = append(gwOpts, gateway.WithClock(c.cfg.Clock))
	}
	if c.cfg.Logger != nil {
		gwOpts = append(gwOpts, gateway.WithLogger(c.cfg.Logger))
	}
	if len(c.cfg.IgnoredEvents) > 0 {
		gwOpts = append(gwOpts, gateway.WithIgnoredEvents(c.cfg.IgnoredEvents))
	}
	if c.cfg.IdentifyFlags != 0 {
		gwOpts = append(gwOpts, gateway.WithIdentifyFlags(c.cfg.IdentifyFlags))
	}
	if c.cfg.Shard != nil {
		gwOpts = append(gwOpts, gateway.WithShard(c.cfg.Shard[0], c.cfg.Shard[1]))
	}
	if c.cfg.Presence != nil {
		gwOpts = append(gwOpts, gateway.WithPresence(*c.cfg.Presence))
	}

	gw, err := gateway.New(gwOpts...)
	if err != nil {
		cleanupFailure()
		return err
	}

	c.mu.Lock()
	if !c.open {
		c.mu.Unlock()
		closeDone()
		return context.Canceled
	}
	c.gw = gw
	c.mu.Unlock()

	if err := gw.Open(ctx); err != nil {
		cleanupFailure()
		return err
	}

	watchDone := make(chan struct{})
	c.mu.Lock()
	c.ready = true
	c.watchDone = watchDone
	c.mu.Unlock()

	go func() {
		defer close(watchDone)
		<-gw.Done()
		c.mu.Lock()
		c.ready = false
		closeDone()
		c.mu.Unlock()
	}()

	return nil
}

// Close gracefully terminates the Gateway connection, emits a local
// *events.ClientClosed notification, and drains queued event handlers within
// ShutdownTimeout. Close is idempotent.
//
// Do not call Close synchronously from inside an event handler callback;
// cancel the parent context or invoke Close from another goroutine instead.
func (c *Client) Close() error {
	c.mu.Lock()
	if !c.open {
		c.mu.Unlock()
		return nil
	}
	gw := c.gw
	watchDone := c.watchDone
	closeCancel := c.closeCancel
	closeDone := c.closeDone
	c.open = false
	c.ready = false
	c.mu.Unlock()

	// Cancel closeCtx before closing the Gateway so any in-flight
	// handleGatewayError enqueue under backpressure unblocks immediately.
	closeCancel()

	if gw != nil {
		_ = gw.Close()
	}
	if watchDone != nil {
		<-watchDone
	}
	closeDone()

	shutCtx, cancel := context.WithTimeout(context.Background(), c.cfg.ShutdownTimeout)
	defer cancel()

	_ = c.dispatcher.Enqueue(shutCtx, &events.ClientClosed{})
	return c.dispatcher.Shutdown(shutCtx)
}

func (c *Client) handleGatewayDispatch(ctx context.Context, d gateway.DispatchEvent) {
	ev, raw, err := c.registry.Decode(d.Type, d.Data, d.Seq, d.SessionID, d.Generation)
	if err != nil {
		c.reportError(err)
		c.enqueue(ctx, raw)
		return
	}
	if raw.Unknown {
		c.enqueue(ctx, raw)
		return
	}

	switch typed := ev.(type) {
	case *events.Ready:
		userCopy := typed.User
		c.mu.Lock()
		c.ready = true
		c.botUser = &userCopy
		c.mu.Unlock()
		c.enqueue(ctx, typed)
		c.enqueue(ctx, raw)
		c.enqueue(ctx, &events.Connected{
			SessionID:  d.SessionID,
			Generation: d.Generation,
			Resumed:    false,
		})
	case *events.Resumed:
		c.mu.Lock()
		c.ready = true
		c.mu.Unlock()
		c.enqueue(ctx, typed)
		c.enqueue(ctx, raw)
		c.enqueue(ctx, &events.Connected{
			SessionID:  d.SessionID,
			Generation: d.Generation,
			Resumed:    true,
		})
	default:
		c.enqueue(ctx, ev)
		c.enqueue(ctx, raw)
	}
}

func (c *Client) handleGatewayError(err error) {
	var (
		gen   uint64
		state gateway.State
	)
	c.mu.RLock()
	gw := c.gw
	closeCtx := c.closeCtx
	c.mu.RUnlock()
	if gw != nil {
		snap := gw.Snapshot()
		gen = snap.Generation
		state = snap.State
	}

	var closeErr *gateway.CloseError
	isFatal := errors.Is(err, gateway.ErrMaxReconnectAttempts) ||
		(errors.As(err, &closeErr) && gateway.ClassifyCloseCode(closeErr.Code) == gateway.ActionFatal)

	if isFatal {
		c.mu.Lock()
		c.ready = false
		c.terminalErr = err
		c.mu.Unlock()
		c.enqueue(closeCtx, &events.Disconnected{Generation: gen, Err: err})
		c.enqueue(closeCtx, &events.TerminalError{Err: err})
	} else if state != gateway.StateReady {
		c.mu.Lock()
		c.ready = false
		c.mu.Unlock()
		if closeErr != nil && gateway.ClassifyCloseCode(closeErr.Code) == gateway.ActionReidentify {
			c.enqueue(closeCtx, &events.SessionInvalidated{Generation: gen})
		}
		c.enqueue(closeCtx, &events.Disconnected{Generation: gen, Err: err})
		c.enqueue(closeCtx, &events.Reconnecting{Generation: gen, Err: err})
	}

	c.reportError(err)
}

func (c *Client) enqueue(ctx context.Context, ev events.Event) {
	if err := c.dispatcher.Enqueue(ctx, ev); err != nil && !errors.Is(err, events.ErrDispatcherClosed) && !errors.Is(err, context.Canceled) {
		c.reportError(err)
	}
}

func (c *Client) reportError(err error) {
	if c.cfg.Logger != nil {
		c.cfg.Logger.Error("goflux client error", "err", c.redact(err.Error()))
	}
	if c.cfg.ErrorHandler != nil {
		c.cfg.ErrorHandler(err)
	}
}

func (c *Client) redact(s string) string {
	return strings.ReplaceAll(s, c.token, "[REDACTED]")
}

func hasDisallowedTokenChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] <= 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}
