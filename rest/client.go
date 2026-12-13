// Package rest implements an authenticated, rate-limited, instance-scoped
// Fluxer HTTP API v1 client.
//
// Package rest can be used standalone without opening a Gateway connection.
// All clients are per-instance with zero global mutable state.
package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/maybeizen/goflux/discovery"
	"github.com/maybeizen/goflux/internal/clock"
	"github.com/maybeizen/goflux/internal/ratelimit"
	"github.com/maybeizen/goflux/model"
)

const (
	// DefaultTimeout is applied when no HTTPClient is injected.
	DefaultTimeout = 30 * time.Second

	// DefaultMaxResponseBytes bounds response bodies read into memory (4 MiB).
	DefaultMaxResponseBytes int64 = 4 << 20

	// DefaultMaxRateLimitRetries is the maximum number of retries on server-
	// confirmed HTTP 429 responses when MaxRateLimitRetries is 0.
	DefaultMaxRateLimitRetries = 3

	// DefaultUserAgent identifies GoFlux on outgoing REST requests.
	DefaultUserAgent = "GoFlux (https://github.com/maybeizen/goflux, pre-alpha)"
)

var (
	// ErrEmptyToken is returned when a bot token is missing or contains
	// disallowed whitespace/control characters.
	ErrEmptyToken = errors.New("rest: bot token must be non-empty and contain no control characters")

	// ErrInvalidID is returned when a resource method receives a zero Snowflake.
	ErrInvalidID = errors.New("rest: resource ID must be non-zero")

	// ErrResponseTooLarge is returned when an HTTP response body exceeds
	// MaxResponseBytes.
	ErrResponseTooLarge = errors.New("rest: response body exceeds configured limit")
)

// Clock abstracts time reads and context-cancellable sleeps for deterministic
// rate-limit waiting.
type Clock interface {
	Now() time.Time
	Sleep(ctx context.Context, d time.Duration) error
}

// Config configures a per-instance REST Client.
type Config struct {
	// Token is the raw Fluxer bot token (without the "Bot " prefix).
	Token string

	// APIBaseURL is the versioned or unversioned Fluxer public API base URL
	// (e.g. "https://fluxer.com/api" or "https://fluxer.com/api/v1").
	// Required when calling New directly; populated automatically by Discover.
	APIBaseURL string

	// AllowInsecureHTTP permits plaintext http:// APIBaseURL for explicit local
	// development and offline testing. Defaults to false.
	AllowInsecureHTTP bool

	// HTTPClient is an optional caller-owned HTTP client. New copies the struct
	// value to attach cross-origin redirect credential protection and never
	// mutates the caller's *http.Client.
	HTTPClient *http.Client

	// MaxResponseBytes caps HTTP response body reads. Defaults to
	// DefaultMaxResponseBytes (4 MiB) when <= 0.
	MaxResponseBytes int64

	// MaxRateLimitRetries bounds automatic retries on HTTP 429 responses.
	// Defaults to DefaultMaxRateLimitRetries (3) when 0. Set to a negative value
	// (e.g. -1) to disable automatic 429 retries.
	MaxRateLimitRetries int

	// MaxRateLimitBuckets bounds retained rate-limit bucket entries per client.
	MaxRateLimitBuckets int

	// UserAgent overrides DefaultUserAgent when non-empty.
	UserAgent string

	// Clock overrides the real wall clock (primarily for deterministic tests).
	Clock Clock
}

// WebhookClientConfig configures a standalone webhook-only REST Client that
// requires no bot token and never sends Bot authorization headers.
type WebhookClientConfig struct {
	// APIBaseURL is the Fluxer public API base URL. Defaults to
	// "https://fluxer.com/api/v1" when empty.
	APIBaseURL string

	// AllowInsecureHTTP permits plaintext http:// APIBaseURL for explicit local
	// development and offline testing. Defaults to false.
	AllowInsecureHTTP bool

	// HTTPClient is an optional caller-owned HTTP client (copied, never mutated).
	HTTPClient *http.Client

	// MaxResponseBytes caps HTTP response body reads.
	MaxResponseBytes int64

	// MaxRateLimitRetries bounds automatic retries on HTTP 429 responses.
	MaxRateLimitRetries int

	// MaxRateLimitBuckets bounds retained rate-limit bucket entries per client.
	MaxRateLimitBuckets int

	// UserAgent overrides DefaultUserAgent when non-empty.
	UserAgent string

	// Clock overrides the real wall clock for deterministic testing.
	Clock Clock
}

type authMode int

const (
	authBot authMode = iota
	authWebhookToken
	authNone
)

type requestAuth struct {
	mode         authMode
	redactSecret string
}

// Client executes authenticated, rate-limited requests against a single Fluxer
// instance's REST API.
type Client struct {
	token               string
	apiBaseURL          string
	apiOrigin           origin
	httpClient          http.Client
	limiter             *ratelimit.Limiter
	maxResponseBytes    int64
	maxRateLimitRetries int
	userAgent           string
}

type origin struct {
	scheme string
	host   string
}

func hasDisallowedTokenChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] <= 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

// NewWebhookClient creates a standalone REST Client for webhook-token and
// unauthenticated endpoints without requiring a bot token or Gateway
// connection. Bot-authenticated methods called on this client return
// ErrEmptyToken.
func NewWebhookClient(cfg WebhookClientConfig) (*Client, error) {
	apiBase := cfg.APIBaseURL
	if apiBase == "" {
		apiBase = discovery.DefaultInstanceURL + "/api/v1"
	}
	return newClient(Config{
		APIBaseURL:          apiBase,
		AllowInsecureHTTP:   cfg.AllowInsecureHTTP,
		HTTPClient:          cfg.HTTPClient,
		MaxResponseBytes:    cfg.MaxResponseBytes,
		MaxRateLimitRetries: cfg.MaxRateLimitRetries,
		MaxRateLimitBuckets: cfg.MaxRateLimitBuckets,
		UserAgent:           cfg.UserAgent,
		Clock:               cfg.Clock,
	}, false)
}

// New validates cfg and returns an isolated REST Client without performing any
// network I/O.
func New(cfg Config) (*Client, error) {
	return newClient(cfg, true)
}

func newClient(cfg Config, requireToken bool) (*Client, error) {
	token := strings.TrimSpace(cfg.Token)
	if requireToken && (token == "" || hasDisallowedTokenChar(token)) {
		return nil, ErrEmptyToken
	}

	apiBase, err := discovery.NormalizeAPIBaseURL(cfg.APIBaseURL, discovery.DefaultAPIVersion, cfg.AllowInsecureHTTP)
	if err != nil {
		return nil, fmt.Errorf("rest: invalid APIBaseURL: %w", err)
	}
	// NormalizeAPIBaseURL has already parsed and validated apiBase.
	parsedBase, _ := url.Parse(apiBase)
	baseOrigin := origin{
		scheme: strings.ToLower(parsedBase.Scheme),
		host:   strings.ToLower(parsedBase.Host),
	}

	var hc http.Client
	if cfg.HTTPClient != nil {
		// Copy by value so caller's *http.Client is never mutated.
		hc = *cfg.HTTPClient
	} else {
		hc = http.Client{Timeout: DefaultTimeout}
	}
	callerCheckRedirect := hc.CheckRedirect
	allowInsecure := cfg.AllowInsecureHTTP
	hc.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if !sameOrigin(baseOrigin, req.URL) {
			req.Header.Del("Authorization")
			req.Header.Del("X-Audit-Log-Reason")
		}
		if !allowInsecure && !strings.EqualFold(req.URL.Scheme, "https") {
			return fmt.Errorf("%w: redirect to %s", discovery.ErrInsecureScheme, req.URL.Scheme)
		}
		if callerCheckRedirect != nil {
			return callerCheckRedirect(req, via)
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}

	maxBytes := cfg.MaxResponseBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxResponseBytes
	}

	maxRetries := cfg.MaxRateLimitRetries
	if maxRetries == 0 {
		maxRetries = DefaultMaxRateLimitRetries
	} else if maxRetries < 0 {
		maxRetries = 0
	}

	ua := cfg.UserAgent
	if ua == "" {
		ua = DefaultUserAgent
	}

	var clk clock.Clock = clock.Real{}
	if cfg.Clock != nil {
		clk = cfg.Clock
	}

	return &Client{
		token:      token,
		apiBaseURL: apiBase,
		apiOrigin:  baseOrigin,
		httpClient: hc,
		limiter: ratelimit.New(ratelimit.Config{
			Clock:      clk,
			MaxBuckets: cfg.MaxRateLimitBuckets,
		}),
		maxResponseBytes:    maxBytes,
		maxRateLimitRetries: maxRetries,
		userAgent:           ua,
	}, nil
}

// Discover resolves a Fluxer instance via `/.well-known/fluxer` (or an explicit
// override in discCfg) without sending credentials to discovery, then constructs
// an authenticated REST Client for the resolved `api_public` endpoint.
func Discover(ctx context.Context, discCfg discovery.Config, restCfg Config) (*Client, *discovery.ResolvedInstance, error) {
	resolver, err := discovery.NewResolver(discCfg)
	if err != nil {
		return nil, nil, err
	}
	resolved, err := resolver.Resolve(ctx)
	if err != nil {
		return nil, nil, err
	}
	restCfg.APIBaseURL = resolved.APIBaseURL
	restCfg.AllowInsecureHTTP = discCfg.AllowInsecureHTTP
	client, err := New(restCfg)
	if err != nil {
		return nil, nil, err
	}
	return client, resolved, nil
}

// APIBaseURL returns the validated, normalized versioned API base URL used by
// this client.
func (c *Client) APIBaseURL() string {
	return c.apiBaseURL
}

func sameOrigin(base origin, target *url.URL) bool {
	if target == nil {
		return false
	}
	return strings.EqualFold(base.scheme, target.Scheme) &&
		strings.EqualFold(base.host, target.Host)
}

func (c *Client) redactWith(s, extraSecret string) string {
	out := s
	if c.token != "" {
		out = strings.ReplaceAll(out, c.token, "[REDACTED]")
	}
	if extraSecret != "" {
		out = strings.ReplaceAll(out, extraSecret, "[REDACTED]")
		if escaped := url.PathEscape(extraSecret); escaped != extraSecret {
			out = strings.ReplaceAll(out, escaped, "[REDACTED]")
		}
	}
	return out
}

func (c *Client) redactURLError(err error, extraSecret string) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		cp := *ue
		cp.URL = c.redactWith(cp.URL, extraSecret)
		err = &cp
	}
	return err
}

// doJSON is the single internal request execution path used by all bot-
// authenticated REST resource methods.
func (c *Client) doJSON(
	ctx context.Context,
	method string,
	routeTemplate string,
	resourcePath string,
	majorParam string,
	reqBody any,
	dst any,
) error {
	return c.doJSONWithAuth(ctx, method, routeTemplate, resourcePath, majorParam, reqBody, dst, requestAuth{mode: authBot})
}

func (c *Client) doJSONWithAuth(
	ctx context.Context,
	method string,
	routeTemplate string,
	resourcePath string,
	majorParam string,
	reqBody any,
	dst any,
	auth requestAuth,
) error {
	if auth.mode == authBot && c.token == "" {
		return ErrEmptyToken
	}
	var payload []byte
	if reqBody != nil {
		var err error
		payload, err = json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("rest: encode request body: %w", err)
		}
	}

	var auditHeader string
	if method != http.MethodGet {
		if reason, ok := AuditLogReasonFromContext(ctx); ok {
			var err error
			auditHeader, err = encodeAuditLogReason(reason)
			if err != nil {
				return err
			}
		}
	}

	routeKey := method + " " + routeTemplate
	fullURL := c.apiBaseURL + resourcePath

	for attempt := 0; ; attempt++ {
		if err := c.limiter.Wait(ctx, routeKey, majorParam); err != nil {
			return err
		}

		var bodyReader io.Reader
		if payload != nil {
			bodyReader = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, fullURL, bodyReader)
		if err != nil {
			return fmt.Errorf("rest: build request: %s", c.redactWith(err.Error(), auth.redactSecret))
		}
		if auth.mode == authBot {
			req.Header.Set("Authorization", "Bot "+c.token)
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", c.userAgent)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if auditHeader != "" {
			req.Header.Set("X-Audit-Log-Reason", auditHeader)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			// Never automatically replay ambiguous transport errors (protects
			// non-idempotent writes such as message creation and webhook execution).
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, discovery.ErrInsecureScheme) {
				return c.redactURLError(err, auth.redactSecret)
			}
			return fmt.Errorf("rest: %s %s: %s", method, routeTemplate, c.redactWith(err.Error(), auth.redactSecret))
		}

		body, readErr := readBoundedBody(resp.Body, c.maxResponseBytes)
		if readErr != nil {
			return readErr
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			apiErr := model.DecodeAPIError(resp.StatusCode, body)
			c.limiter.Update(routeKey, majorParam, resp.StatusCode, resp.Header, apiErr.RetryAfter, apiErr.Global)
			if attempt >= c.maxRateLimitRetries {
				return apiErr
			}
			continue
		}

		c.limiter.Update(routeKey, majorParam, resp.StatusCode, resp.Header, nil, false)

		if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
			return model.DecodeAPIError(resp.StatusCode, body)
		}

		if dst != nil && resp.StatusCode != http.StatusNoContent && len(bytes.TrimSpace(body)) > 0 {
			if err := json.Unmarshal(body, dst); err != nil {
				return fmt.Errorf("rest: decode %s %s response: %w", method, routeTemplate, err)
			}
		}
		return nil
	}
}

func readBoundedBody(rc io.ReadCloser, maxBytes int64) ([]byte, error) {
	defer func() { _ = rc.Close() }()
	data, err := io.ReadAll(io.LimitReader(rc, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("rest: read response body: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("%w (%d bytes)", ErrResponseTooLarge, maxBytes)
	}
	return data, nil
}
