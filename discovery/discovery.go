// Package discovery resolves Fluxer instance metadata and API endpoints from
// `/.well-known/fluxer` or explicit caller overrides.
//
// Discovery requests are always unauthenticated and validate URL schemes
// (requiring HTTPS/WSS by default, with explicit opt-in for local HTTP/WS
// development). No global mutable endpoint state is used.
package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultInstanceURL is the hosted Fluxer instance origin verified against
	// official documentation (2026-12-12).
	DefaultInstanceURL = "https://fluxer.com"

	// WellKnownPath is the canonical unversioned Fluxer discovery path.
	WellKnownPath = "/.well-known/fluxer"

	// DefaultAPIVersion is the current Fluxer REST API version.
	DefaultAPIVersion = 1

	// DefaultMaxBodyBytes caps discovery responses to protect against unbounded
	// memory allocation (1 MiB).
	DefaultMaxBodyBytes int64 = 1 << 20

	// DefaultTimeout is the timeout used when no HTTPClient is injected.
	DefaultTimeout = 15 * time.Second
)

var (
	// ErrInvalidURL indicates a malformed or unsupported endpoint URL.
	ErrInvalidURL = errors.New("discovery: invalid URL")

	// ErrInsecureScheme indicates a plaintext http:// or ws:// URL was supplied
	// or returned when AllowInsecureHTTP is false.
	ErrInsecureScheme = errors.New("discovery: insecure URL scheme requires AllowInsecureHTTP")

	// ErrMissingAPIEndpoint indicates the discovery document omitted
	// endpoints.api_public.
	ErrMissingAPIEndpoint = errors.New("discovery: missing endpoints.api_public")

	// ErrUnexpectedStatus indicates the discovery endpoint returned a non-200
	// HTTP status code.
	ErrUnexpectedStatus = errors.New("discovery: unexpected HTTP status")

	// ErrBodyTooLarge indicates the discovery response exceeded MaxBodyBytes.
	ErrBodyTooLarge = errors.New("discovery: response body exceeds limit")
)

// Endpoints holds the service URLs advertised by `/.well-known/fluxer`.
type Endpoints struct {
	APIPublic string `json:"api_public"`
	Gateway   string `json:"gateway"`
	Media     string `json:"media"`
	StaticCDN string `json:"static_cdn"`
	Invite    string `json:"invite"`
	WebApp    string `json:"webapp"`
}

// WellKnownDocument is the subset of `/.well-known/fluxer` metadata needed by
// bots. Unknown fields are ignored so older and newer self-hosted builds decode
// cleanly.
type WellKnownDocument struct {
	APICodeVersion int            `json:"api_code_version"`
	Endpoints      Endpoints      `json:"endpoints"`
	Features       map[string]any `json:"features,omitempty"`
}

// ResolvedInstance contains validated, normalized endpoints for a single Fluxer
// instance.
type ResolvedInstance struct {
	InstanceURL    string
	APIBaseURL     string
	GatewayURL     string
	MediaURL       string
	StaticCDNURL   string
	InviteURL      string
	APICodeVersion int
	Features       map[string]any
}

// Config configures a per-instance Resolver.
type Config struct {
	// InstanceURL is the Fluxer instance origin (and optional path prefix).
	// Defaults to DefaultInstanceURL ("https://fluxer.com") when empty.
	InstanceURL string

	// APIBaseURLOverride bypasses network discovery and uses this explicit API
	// base URL directly (normalizing `/v1` without duplicating it).
	APIBaseURLOverride string

	// HTTPClient is an optional caller-owned HTTP client used for discovery.
	// Resolver never mutates the supplied client. If nil, a safe default client
	// with DefaultTimeout is created per Resolver.
	HTTPClient *http.Client

	// AllowInsecureHTTP permits plaintext http:// and ws:// URLs for explicit
	// local development and offline testing. Defaults to false.
	AllowInsecureHTTP bool

	// MaxBodyBytes bounds the discovery response body size. Defaults to
	// DefaultMaxBodyBytes (1 MiB) when <= 0.
	MaxBodyBytes int64

	// UserAgent optionally sets the User-Agent header on discovery requests.
	UserAgent string
}

// Resolver resolves endpoints for a single configured Fluxer instance.
type Resolver struct {
	instanceURL       string
	apiBaseOverride   string
	httpClient        http.Client
	allowInsecureHTTP bool
	maxBodyBytes      int64
	userAgent         string
}

// NewResolver validates cfg and returns a per-instance Resolver. NewResolver
// performs no network I/O.
func NewResolver(cfg Config) (*Resolver, error) {
	rawInstance := cfg.InstanceURL
	if rawInstance == "" {
		rawInstance = DefaultInstanceURL
	}
	instanceURL, err := validateHTTPURL(rawInstance, cfg.AllowInsecureHTTP)
	if err != nil {
		return nil, fmt.Errorf("instance URL: %w", err)
	}

	var apiOverride string
	if cfg.APIBaseURLOverride != "" {
		apiOverride, err = NormalizeAPIBaseURL(cfg.APIBaseURLOverride, DefaultAPIVersion, cfg.AllowInsecureHTTP)
		if err != nil {
			return nil, fmt.Errorf("API base URL override: %w", err)
		}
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
		if !allowInsecure && !strings.EqualFold(req.URL.Scheme, "https") {
			return fmt.Errorf("%w: redirect to %s", ErrInsecureScheme, req.URL.Scheme)
		}
		if callerCheckRedirect != nil {
			return callerCheckRedirect(req, via)
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		return nil
	}

	maxBody := cfg.MaxBodyBytes
	if maxBody <= 0 {
		maxBody = DefaultMaxBodyBytes
	}

	return &Resolver{
		instanceURL:       instanceURL,
		apiBaseOverride:   apiOverride,
		httpClient:        hc,
		allowInsecureHTTP: cfg.AllowInsecureHTTP,
		maxBodyBytes:      maxBody,
		userAgent:         cfg.UserAgent,
	}, nil
}

// Resolve returns the validated endpoints for the configured instance. If
// APIBaseURLOverride was configured, Resolve returns immediately without
// performing network I/O. Otherwise it sends an unauthenticated GET request to
// `<InstanceURL>/.well-known/fluxer`.
func (r *Resolver) Resolve(ctx context.Context) (*ResolvedInstance, error) {
	if r.apiBaseOverride != "" {
		return &ResolvedInstance{
			InstanceURL:    r.instanceURL,
			APIBaseURL:     r.apiBaseOverride,
			APICodeVersion: DefaultAPIVersion,
		}, nil
	}

	targetURL := r.instanceURL + WellKnownPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build discovery request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	if r.userAgent != "" {
		req.Header.Set("User-Agent", r.userAgent)
	}

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", WellKnownPath, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, r.maxBodyBytes))
		return nil, fmt.Errorf("%w: %d", ErrUnexpectedStatus, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, r.maxBodyBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read discovery body: %w", err)
	}
	if int64(len(body)) > r.maxBodyBytes {
		return nil, fmt.Errorf("%w (%d bytes)", ErrBodyTooLarge, r.maxBodyBytes)
	}

	var doc WellKnownDocument
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("decode discovery JSON: %w", err)
	}

	if strings.TrimSpace(doc.Endpoints.APIPublic) == "" {
		return nil, ErrMissingAPIEndpoint
	}

	apiVer := doc.APICodeVersion
	if apiVer <= 0 {
		apiVer = DefaultAPIVersion
	}

	apiBase, err := NormalizeAPIBaseURL(doc.Endpoints.APIPublic, apiVer, r.allowInsecureHTTP)
	if err != nil {
		return nil, fmt.Errorf("discovered api_public: %w", err)
	}

	resolved := &ResolvedInstance{
		InstanceURL:    r.instanceURL,
		APIBaseURL:     apiBase,
		APICodeVersion: apiVer,
	}

	if doc.Endpoints.Gateway != "" {
		gw, err := validateWSURL(doc.Endpoints.Gateway, r.allowInsecureHTTP)
		if err != nil {
			return nil, fmt.Errorf("discovered gateway: %w", err)
		}
		resolved.GatewayURL = gw
	}
	if doc.Endpoints.Media != "" {
		u, err := validateHTTPURL(doc.Endpoints.Media, r.allowInsecureHTTP)
		if err != nil {
			return nil, fmt.Errorf("discovered media: %w", err)
		}
		resolved.MediaURL = u
	}
	if doc.Endpoints.StaticCDN != "" {
		u, err := validateHTTPURL(doc.Endpoints.StaticCDN, r.allowInsecureHTTP)
		if err != nil {
			return nil, fmt.Errorf("discovered static_cdn: %w", err)
		}
		resolved.StaticCDNURL = u
	}
	if doc.Endpoints.Invite != "" {
		u, err := validateHTTPURL(doc.Endpoints.Invite, r.allowInsecureHTTP)
		if err != nil {
			return nil, fmt.Errorf("discovered invite: %w", err)
		}
		resolved.InviteURL = u
	}
	if doc.Features != nil {
		resolved.Features = maps.Clone(doc.Features)
	}

	return resolved, nil
}

// NormalizeAPIBaseURL validates raw as an HTTP(S) base URL, strips trailing
// slashes, preserves any path prefix, and ensures the version suffix
// `/v<apiVersion>` is present exactly once.
func NormalizeAPIBaseURL(raw string, apiVersion int, allowInsecure bool) (string, error) {
	if apiVersion <= 0 {
		apiVersion = DefaultAPIVersion
	}
	clean, err := validateHTTPURL(raw, allowInsecure)
	if err != nil {
		return "", err
	}
	verSeg := "/v" + strconv.Itoa(apiVersion)
	if strings.HasSuffix(clean, verSeg) {
		return clean, nil
	}
	return clean + verSeg, nil
}

func validateHTTPURL(raw string, allowInsecure bool) (string, error) {
	u, err := parseStrictURL(raw, false)
	if err != nil {
		return "", err
	}
	switch u.Scheme {
	case "https":
	case "http":
		if !allowInsecure {
			return "", fmt.Errorf("%w: %s", ErrInsecureScheme, u.Scheme)
		}
	default:
		return "", fmt.Errorf("%w: unsupported scheme %q", ErrInvalidURL, u.Scheme)
	}
	u.Path = strings.TrimRight(u.Path, "/")
	return u.String(), nil
}

func validateWSURL(raw string, allowInsecure bool) (string, error) {
	// Preserve existing query parameters on discovered Gateway URLs per ADR 0005.
	u, err := parseStrictURL(raw, true)
	if err != nil {
		return "", err
	}
	switch u.Scheme {
	case "wss":
	case "ws":
		if !allowInsecure {
			return "", fmt.Errorf("%w: %s", ErrInsecureScheme, u.Scheme)
		}
	default:
		return "", fmt.Errorf("%w: unsupported scheme %q", ErrInvalidURL, u.Scheme)
	}
	u.Path = strings.TrimRight(u.Path, "/")
	return u.String(), nil
}

func parseStrictURL(raw string, allowQuery bool) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("%w: empty URL", ErrInvalidURL)
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("%w: %q", ErrInvalidURL, raw)
	}
	if u.User != nil {
		return nil, fmt.Errorf("%w: embedded userinfo is not allowed", ErrInvalidURL)
	}
	if u.Fragment != "" {
		return nil, fmt.Errorf("%w: fragment is not allowed in endpoint URL", ErrInvalidURL)
	}
	if !allowQuery && (u.RawQuery != "" || u.ForceQuery) {
		return nil, fmt.Errorf("%w: query is not allowed in base URL", ErrInvalidURL)
	}
	u.Scheme = strings.ToLower(u.Scheme)
	return u, nil
}
