package goflux

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/maybeizen/goflux/events"
	"github.com/maybeizen/goflux/gateway"
	"github.com/maybeizen/goflux/rest"
)

// DefaultShutdownTimeout bounds how long Client.Close waits for queued event
// handlers to finish draining before cancelling their context.
const DefaultShutdownTimeout = 5 * time.Second

// Config holds validated settings for a goflux.Client instance.
type Config struct {
	InstanceURL     string
	APIBaseURL      string
	GatewayURL      string
	AllowInsecure   bool
	HTTPClient      *http.Client
	Dialer          gateway.Dialer
	Clock           gateway.Clock
	Compression     bool
	Logger          *slog.Logger
	ErrorHandler    func(error)
	IgnoredEvents   []string
	IdentifyFlags   uint64
	Shard           *[2]int
	Presence        *gateway.PresenceUpdateData
	ReconnectPolicy gateway.ReconnectPolicy
	Dispatcher      events.DispatcherConfig
	Registry        *events.Registry
	RESTClient      *rest.Client
	ShutdownTimeout time.Duration
}

// Option mutates a Client Config during New.
type Option func(*Config)

// WithInstanceURL configures a self-hosted Fluxer instance origin to resolve
// via instance discovery during Open.
func WithInstanceURL(rawURL string) Option {
	return func(c *Config) { c.InstanceURL = rawURL }
}

// WithAPIBaseURL sets an explicit Fluxer REST API base URL (skipping instance
// discovery for REST).
func WithAPIBaseURL(rawURL string) Option {
	return func(c *Config) { c.APIBaseURL = rawURL }
}

// WithGatewayURL sets an explicit Fluxer Gateway WebSocket URL (skipping
// GET /v1/gateway/bot lookup during Open).
func WithGatewayURL(rawURL string) Option {
	return func(c *Config) { c.GatewayURL = rawURL }
}

// WithAllowInsecure permits plaintext http:// and ws:// endpoints for explicit
// local development and offline testing.
func WithAllowInsecure(allow bool) Option {
	return func(c *Config) { c.AllowInsecure = allow }
}

// WithHTTPClient injects a caller-owned *http.Client for discovery and REST.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Config) { c.HTTPClient = hc }
}

// WithDialer injects a custom WebSocket dialer for the Gateway connection.
func WithDialer(d gateway.Dialer) Option {
	return func(c *Config) { c.Dialer = d }
}

// WithClock injects a deterministic Clock shared by REST rate limiting and
// Gateway heartbeats/reconnect backoff.
func WithClock(clk gateway.Clock) Option {
	return func(c *Config) { c.Clock = clk }
}

// WithCompression enables Fluxer's continuous zstd-stream Gateway compression.
func WithCompression(enabled bool) Option {
	return func(c *Config) { c.Compression = enabled }
}

// WithLogger configures a structured logger (bot tokens are never logged).
func WithLogger(l *slog.Logger) Option {
	return func(c *Config) { c.Logger = l }
}

// WithErrorHandler registers a callback invoked for asynchronous decode,
// handler panic, and Gateway lifecycle errors.
func WithErrorHandler(h func(error)) Option {
	return func(c *Config) { c.ErrorHandler = h }
}

// WithIgnoredEvents sets Fluxer's Identify.ignored_events filter.
func WithIgnoredEvents(names []string) Option {
	return func(c *Config) { c.IgnoredEvents = append([]string(nil), names...) }
}

// WithIdentifyFlags sets Fluxer's optional Identify.flags bitfield.
func WithIdentifyFlags(flags uint64) Option {
	return func(c *Config) { c.IdentifyFlags = flags }
}

// WithShard configures the [shard_id, shard_count] Identify field.
func WithShard(shardID, shardCount int) Option {
	return func(c *Config) { c.Shard = &[2]int{shardID, shardCount} }
}

// WithPresence sets the initial presence sent in Gateway Identify.
func WithPresence(p gateway.PresenceUpdateData) Option {
	return func(c *Config) {
		cp := p
		c.Presence = &cp
	}
}

// WithReconnectPolicy configures Gateway exponential reconnect backoff.
func WithReconnectPolicy(p gateway.ReconnectPolicy) Option {
	return func(c *Config) { c.ReconnectPolicy = p }
}

// WithDispatcherConfig customizes the bounded event dispatcher (queue size,
// worker count, backpressure policy, and panic recovery).
func WithDispatcherConfig(cfg events.DispatcherConfig) Option {
	return func(c *Config) { c.Dispatcher = cfg }
}

// WithRegistry supplies a custom events.Registry for decoding Gateway events.
func WithRegistry(reg *events.Registry) Option {
	return func(c *Config) { c.Registry = reg }
}

// WithRESTClient injects a pre-configured, caller-owned *rest.Client.
func WithRESTClient(rc *rest.Client) Option {
	return func(c *Config) { c.RESTClient = rc }
}

// WithShutdownTimeout overrides DefaultShutdownTimeout for Client.Close.
func WithShutdownTimeout(d time.Duration) Option {
	return func(c *Config) { c.ShutdownTimeout = d }
}
