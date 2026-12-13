package gateway

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/maybeizen/goflux/internal/clock"
)

const (
	// DefaultGatewayVersion is Fluxer's verified Gateway protocol version.
	DefaultGatewayVersion = 1

	// DefaultGatewayURL is the hosted Fluxer Gateway endpoint (use discovery or
	// rest.Client.GatewayBot for self-hosted instances).
	DefaultGatewayURL = "wss://gateway.fluxer.com"

	// DefaultDialTimeout bounds WebSocket connection establishment.
	DefaultDialTimeout = 15 * time.Second

	// DefaultDispatchQueueSize bounds buffered raw dispatch events delivered to
	// the consumer worker so slow consumers never block heartbeat ACKs.
	DefaultDispatchQueueSize = 256

	// DefaultReconnectBaseDelay is the initial exponential backoff delay.
	DefaultReconnectBaseDelay = time.Second

	// DefaultReconnectMaxDelay caps exponential reconnect backoff.
	DefaultReconnectMaxDelay = 60 * time.Second

	// MaxIgnoredEvents is Fluxer's documented limit for Identify.ignored_events.
	MaxIgnoredEvents = 256
)

// Clock abstracts wall-clock reads and context-cancellable sleeps for
// deterministic heartbeat and reconnect backoff testing.
type Clock interface {
	Now() time.Time
	Sleep(ctx context.Context, d time.Duration) error
}

// DispatchHandler receives immutable raw Gateway dispatch payloads on a
// dedicated bounded worker goroutine (preserving delivery order without
// blocking the WebSocket reader or heartbeat ACK loop).
type DispatchHandler func(ctx context.Context, event DispatchEvent)

// ErrorHandler receives non-fatal asynchronous Gateway errors (such as
// OpcodeGatewayError, decode errors, reconnect notices, or fatal disconnects
// occurring after Open has returned).
type ErrorHandler func(err error)

// ReconnectPolicy controls automatic reconnection backoff and attempt limits.
type ReconnectPolicy struct {
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	MaxAttempts int // 0 means unlimited reconnect attempts
}

func (p ReconnectPolicy) delayForAttempt(attempt int) time.Duration {
	base := p.BaseDelay
	if base <= 0 {
		base = DefaultReconnectBaseDelay
	}
	maxD := p.MaxDelay
	if maxD <= 0 {
		maxD = DefaultReconnectMaxDelay
	}
	d := base
	for i := 1; i < attempt && d < maxD; i++ {
		d *= 2
	}
	if d > maxD {
		return maxD
	}
	return d
}

// Config holds validated Gateway client settings.
type Config struct {
	Token                string
	GatewayURL           string
	Version              int
	Compress             bool
	AllowInsecureWS      bool
	Properties           IdentifyProperties
	Presence             *PresenceUpdateData
	IgnoredEvents        []string
	IdentifyFlags        uint64
	Shard                *[2]int
	Dialer               Dialer
	Clock                Clock
	Logger               *slog.Logger
	DialTimeout          time.Duration
	MaxDecompressedBytes int
	DispatchQueueSize    int
	DispatchHandler      DispatchHandler
	ErrorHandler         ErrorHandler
	ReconnectPolicy      ReconnectPolicy
}

// Option mutates a Gateway Config during New.
type Option func(*Config)

// WithToken sets the raw Fluxer bot token (without the "Bot " prefix).
func WithToken(token string) Option {
	return func(c *Config) { c.Token = token }
}

// WithGatewayURL sets the base Gateway WebSocket URL (from discovery,
// rest.Client.GatewayBot, or an explicit self-hosted override).
func WithGatewayURL(rawURL string) Option {
	return func(c *Config) { c.GatewayURL = rawURL }
}

// WithAllowInsecureWS permits plaintext ws:// URLs for local development and
// offline testing.
func WithAllowInsecureWS(allow bool) Option {
	return func(c *Config) { c.AllowInsecureWS = allow }
}

// WithCompression enables Fluxer's continuous connection-scoped Zstandard
// stream (`compress=zstd-stream&stream=1`).
func WithCompression(enabled bool) Option {
	return func(c *Config) { c.Compress = enabled }
}

// WithDialer injects a custom WebSocket Dialer.
func WithDialer(d Dialer) Option {
	return func(c *Config) { c.Dialer = d }
}

// WithClock injects a custom Clock for deterministic testing.
func WithClock(clk Clock) Option {
	return func(c *Config) { c.Clock = clk }
}

// WithLogger sets a structured logger (tokens are never logged).
func WithLogger(l *slog.Logger) Option {
	return func(c *Config) { c.Logger = l }
}

// WithDispatchHandler registers the consumer callback for raw DispatchEvents.
func WithDispatchHandler(h DispatchHandler) Option {
	return func(c *Config) { c.DispatchHandler = h }
}

// WithErrorHandler registers a callback for asynchronous Gateway errors.
func WithErrorHandler(h ErrorHandler) Option {
	return func(c *Config) { c.ErrorHandler = h }
}

// WithDispatchQueueSize configures the bounded dispatch queue capacity.
func WithDispatchQueueSize(n int) Option {
	return func(c *Config) { c.DispatchQueueSize = n }
}

// WithIgnoredEvents sets Fluxer's Identify.ignored_events filter (max 256).
func WithIgnoredEvents(events []string) Option {
	return func(c *Config) { c.IgnoredEvents = append([]string(nil), events...) }
}

// WithIdentifyFlags sets Fluxer's optional Identify.flags bitfield.
func WithIdentifyFlags(flags uint64) Option {
	return func(c *Config) { c.IdentifyFlags = flags }
}

// WithShard configures the [shard_id, shard_count] Identify field.
func WithShard(shardID, shardCount int) Option {
	return func(c *Config) { c.Shard = &[2]int{shardID, shardCount} }
}

// WithPresence sets the initial presence sent in Identify.
func WithPresence(p PresenceUpdateData) Option {
	return func(c *Config) {
		cp := p
		c.Presence = &cp
	}
}

// WithReconnectPolicy configures exponential reconnect backoff and max attempts.
func WithReconnectPolicy(p ReconnectPolicy) Option {
	return func(c *Config) { c.ReconnectPolicy = p }
}

// WithDialTimeout overrides the default WebSocket dial timeout.
func WithDialTimeout(d time.Duration) Option {
	return func(c *Config) { c.DialTimeout = d }
}

// WithMaxDecompressedBytes caps decompressed payload size per message.
func WithMaxDecompressedBytes(n int) Option {
	return func(c *Config) { c.MaxDecompressedBytes = n }
}

func defaultConfig() Config {
	return Config{
		GatewayURL: DefaultGatewayURL,
		Version:    DefaultGatewayVersion,
		Properties: IdentifyProperties{
			OS:      runtime.GOOS,
			Browser: "goflux",
			Device:  "goflux",
		},
		DialTimeout:          DefaultDialTimeout,
		MaxDecompressedBytes: DefaultMaxDecompressedBytes,
		DispatchQueueSize:    DefaultDispatchQueueSize,
		ReconnectPolicy: ReconnectPolicy{
			BaseDelay: DefaultReconnectBaseDelay,
			MaxDelay:  DefaultReconnectMaxDelay,
		},
	}
}

func validateConfig(cfg *Config) error {
	token := strings.TrimSpace(cfg.Token)
	if token == "" || hasDisallowedTokenChar(token) {
		return ErrEmptyToken
	}
	cfg.Token = token

	if cfg.GatewayURL == "" {
		cfg.GatewayURL = DefaultGatewayURL
	}
	if cfg.Version <= 0 {
		cfg.Version = DefaultGatewayVersion
	}
	if _, err := BuildGatewayURL(cfg.GatewayURL, cfg.Version, cfg.Compress, cfg.AllowInsecureWS); err != nil {
		return err
	}
	if len(cfg.IgnoredEvents) > MaxIgnoredEvents {
		return fmt.Errorf("%w: ignored_events exceeds maximum %d", ErrInvalidPayload, MaxIgnoredEvents)
	}
	if cfg.Shard != nil {
		id, count := cfg.Shard[0], cfg.Shard[1]
		if count < 1 || count > 16384 || id < 0 || id >= count {
			return fmt.Errorf("%w: invalid shard [%d, %d]", ErrInvalidPayload, id, count)
		}
	}
	if cfg.Dialer == nil {
		cfg.Dialer = &CoderDialer{}
	}
	if cfg.Clock == nil {
		cfg.Clock = clock.Real{}
	}
	if cfg.DialTimeout <= 0 {
		cfg.DialTimeout = DefaultDialTimeout
	}
	if cfg.DispatchQueueSize <= 0 {
		cfg.DispatchQueueSize = DefaultDispatchQueueSize
	}
	if cfg.MaxDecompressedBytes <= 0 {
		cfg.MaxDecompressedBytes = DefaultMaxDecompressedBytes
	}
	return nil
}

func hasDisallowedTokenChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] <= 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// BuildGatewayURL validates rawURL as a WebSocket endpoint, preserves any
// existing query parameters, and encodes Fluxer's required `v`, `encoding`,
// and optional `compress=zstd-stream&stream=1` parameters.
func BuildGatewayURL(rawURL string, version int, compress bool, allowInsecure bool) (string, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return "", fmt.Errorf("%w: empty URL", ErrInvalidURL)
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", fmt.Errorf("%w: %q", ErrInvalidURL, rawURL)
	}
	if u.User != nil {
		return "", fmt.Errorf("%w: userinfo not allowed", ErrInvalidURL)
	}
	if u.Fragment != "" {
		return "", fmt.Errorf("%w: fragment not allowed", ErrInvalidURL)
	}
	u.Scheme = strings.ToLower(u.Scheme)
	switch u.Scheme {
	case "wss":
	case "ws":
		if !allowInsecure {
			return "", fmt.Errorf("%w: %s", ErrInsecureScheme, u.Scheme)
		}
	default:
		return "", fmt.Errorf("%w: unsupported scheme %q", ErrInvalidURL, u.Scheme)
	}
	if version <= 0 {
		version = DefaultGatewayVersion
	}
	q := u.Query()
	q.Set("v", strconv.Itoa(version))
	q.Set("encoding", "json")
	if compress {
		q.Set("compress", "zstd-stream")
		q.Set("stream", "1")
	} else {
		q.Del("compress")
		q.Del("stream")
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

// isTrustedResumeURL verifies that a server-supplied resume_gateway_url is a
// valid WebSocket URL that does not downgrade wss:// to ws:// and remains on
// the same host as the configured GatewayURL.
func isTrustedResumeURL(baseRaw, resumeRaw string, allowInsecure bool) bool {
	baseU, err := url.Parse(strings.TrimSpace(baseRaw))
	if err != nil {
		return false
	}
	resU, err := url.Parse(strings.TrimSpace(resumeRaw))
	if err != nil || resU.Host == "" || resU.User != nil || resU.Fragment != "" {
		return false
	}
	baseScheme := strings.ToLower(baseU.Scheme)
	resScheme := strings.ToLower(resU.Scheme)
	if baseScheme == "wss" && resScheme != "wss" {
		return false
	}
	if resScheme == "ws" && !allowInsecure {
		return false
	}
	if resScheme != "wss" && resScheme != "ws" {
		return false
	}
	return strings.EqualFold(baseU.Host, resU.Host)
}
