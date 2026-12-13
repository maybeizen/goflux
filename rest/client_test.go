package rest

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maybeizen/goflux/discovery"
	"github.com/maybeizen/goflux/internal/testkit"
	"github.com/maybeizen/goflux/model"
)

func TestNewValidationAndCallerClientPreserved(t *testing.T) {
	if _, err := New(Config{Token: "   ", APIBaseURL: "https://fluxer.com/api"}); !errors.Is(err, ErrEmptyToken) {
		t.Fatalf("empty token err = %v, want ErrEmptyToken", err)
	}
	if _, err := New(Config{Token: "bad\ntoken", APIBaseURL: "https://fluxer.com/api"}); !errors.Is(err, ErrEmptyToken) {
		t.Fatalf("newline token err = %v, want ErrEmptyToken", err)
	}
	if _, err := New(Config{Token: "tok", APIBaseURL: "http://localhost:8080/api"}); !errors.Is(err, discovery.ErrInsecureScheme) {
		t.Fatalf("insecure URL err = %v, want ErrInsecureScheme", err)
	}

	callerClient := &http.Client{Timeout: 5 * time.Second}
	c, err := New(Config{
		Token:               "secret-token",
		APIBaseURL:          "https://fluxer.com/api",
		HTTPClient:          callerClient,
		MaxRateLimitRetries: -1,
		UserAgent:           "CustomAgent/1.0",
	})
	if err != nil {
		t.Fatalf("New error: %v", err)
	}
	if c.APIBaseURL() != "https://fluxer.com/api/v1" {
		t.Fatalf("APIBaseURL = %q, want https://fluxer.com/api/v1", c.APIBaseURL())
	}
	// Caller's *http.Client must remain untouched.
	if callerClient.CheckRedirect != nil {
		t.Fatal("New mutated caller-owned *http.Client.CheckRedirect")
	}
	if c.maxRateLimitRetries != 0 {
		t.Fatalf("maxRateLimitRetries = %d, want 0 when negative", c.maxRateLimitRetries)
	}
}

func TestDiscoverConstructor(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("discovery leaked Authorization header")
		}
		_, _ = w.Write([]byte(`{"api_code_version":1,"endpoints":{"api_public":"http://127.0.0.1:9999/api"}}`))
	}))
	defer srv.Close()

	// Discovery validation error.
	if _, _, err := Discover(context.Background(), discovery.Config{InstanceURL: "ftp://bad"}, Config{Token: "tok"}); err == nil {
		t.Fatal("expected discovery config error")
	}
	// Discovery resolve error (canceled ctx).
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := Discover(cctx, discovery.Config{InstanceURL: srv.URL, HTTPClient: srv.Client(), AllowInsecureHTTP: true}, Config{Token: "tok"}); err == nil {
		t.Fatal("expected discovery resolve error")
	}
	// REST config error after discovery succeeds.
	if _, _, err := Discover(context.Background(), discovery.Config{InstanceURL: srv.URL, HTTPClient: srv.Client(), AllowInsecureHTTP: true}, Config{Token: ""}); !errors.Is(err, ErrEmptyToken) {
		t.Fatalf("err = %v, want ErrEmptyToken", err)
	}
	// Full success.
	client, resolved, err := Discover(context.Background(), discovery.Config{
		InstanceURL:       srv.URL,
		HTTPClient:        srv.Client(),
		AllowInsecureHTTP: true,
	}, Config{Token: "bot-token"})
	if err != nil {
		t.Fatalf("Discover error: %v", err)
	}
	if resolved.APIBaseURL != "http://127.0.0.1:9999/api/v1" || client.APIBaseURL() != resolved.APIBaseURL {
		t.Fatalf("unexpected resolved/client APIBaseURL: %q / %q", resolved.APIBaseURL, client.APIBaseURL())
	}
}

func TestRedirectStripsAuthorizationCrossOrigin(t *testing.T) {
	var crossAuth string
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		crossAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer other.Close()

	var sameAuth string
	var primary *httptest.Server
	primary = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/cross":
			http.Redirect(w, r, other.URL+"/dest", http.StatusFound)
		case "/v1/same":
			http.Redirect(w, r, primary.URL+"/v1/final", http.StatusFound)
		case "/v1/final":
			sameAuth = r.Header.Get("Authorization")
			w.WriteHeader(http.StatusNoContent)
		case "/v1/loop":
			http.Redirect(w, r, primary.URL+"/v1/loop", http.StatusFound)
		}
	}))
	defer primary.Close()

	c, err := New(Config{
		Token:             "super-secret",
		APIBaseURL:        primary.URL,
		AllowInsecureHTTP: true,
		HTTPClient:        primary.Client(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	if err := c.doJSON(context.Background(), http.MethodGet, "/cross", "/cross", "", nil, nil); err != nil {
		t.Fatalf("cross redirect: %v", err)
	}
	if crossAuth != "" {
		t.Fatalf("cross-origin redirect leaked Authorization: %q", crossAuth)
	}

	if err := c.doJSON(context.Background(), http.MethodGet, "/same", "/same", "", nil, nil); err != nil {
		t.Fatalf("same redirect: %v", err)
	}
	if sameAuth != "Bot super-secret" {
		t.Fatalf("same-origin redirect auth = %q, want Bot super-secret", sameAuth)
	}

	// Default 10-redirect cap.
	if err := c.doJSON(context.Background(), http.MethodGet, "/loop", "/loop", "", nil, nil); err == nil || !strings.Contains(err.Error(), "10 redirects") {
		t.Fatalf("loop redirect err = %v, want 10 redirects", err)
	}

	// Caller custom CheckRedirect is invoked too.
	customErr := errors.New("caller stop redirect")
	hc := primary.Client()
	hc.CheckRedirect = func(*http.Request, []*http.Request) error { return customErr }
	c2, _ := New(Config{
		Token:             "super-secret",
		APIBaseURL:        primary.URL,
		AllowInsecureHTTP: true,
		HTTPClient:        hc,
	})
	if err := c2.doJSON(context.Background(), http.MethodGet, "/same", "/same", "", nil, nil); err == nil || !strings.Contains(err.Error(), "caller stop redirect") {
		t.Fatalf("custom redirect err = %v", err)
	}

	// HTTPS -> HTTP downgrade redirect must be blocked when AllowInsecureHTTP is false.
	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/dest", http.StatusFound)
	}))
	defer tlsSrv.Close()
	cTLS, err := New(Config{
		Token:      "super-secret",
		APIBaseURL: tlsSrv.URL,
		HTTPClient: tlsSrv.Client(),
	})
	if err != nil {
		t.Fatalf("New TLS: %v", err)
	}
	if err := cTLS.doJSON(context.Background(), http.MethodGet, "/down", "/down", "", nil, nil); !errors.Is(err, discovery.ErrInsecureScheme) {
		t.Fatalf("downgrade redirect err = %v, want ErrInsecureScheme", err)
	}

	// sameOrigin nil URL guard.
	if sameOrigin(origin{scheme: "https", host: "a"}, nil) {
		t.Fatal("sameOrigin(nil) must be false")
	}
}

func TestDoJSONRateLimitRetryAndNoReplayOn5xxOrTransport(t *testing.T) {
	clk := testkit.NewFakeClock(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))

	t.Run("429 retries and succeeds deterministically", func(t *testing.T) {
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := attempts.Add(1)
			if n == 1 {
				w.Header().Set("X-RateLimit-Bucket", "msg")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"code":"RATE_LIMITED","message":"Slow down","retry_after":0.5,"global":false}`))
				return
			}
			w.Header().Set("X-RateLimit-Bucket", "msg")
			w.Header().Set("X-RateLimit-Remaining", "4")
			w.Header().Set("X-RateLimit-Reset-After", "5.0")
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))
		defer srv.Close()

		c, err := New(Config{
			Token:             "tok",
			APIBaseURL:        srv.URL,
			AllowInsecureHTTP: true,
			HTTPClient:        srv.Client(),
			Clock:             clk,
		})
		if err != nil {
			t.Fatalf("New: %v", err)
		}

		var out struct {
			OK bool `json:"ok"`
		}
		done := make(chan error, 1)
		go func() {
			done <- c.doJSON(context.Background(), http.MethodPost, "/channels/{id}/messages", "/channels/1/messages", "1", map[string]string{"content": "hi"}, &out)
		}()

		w := <-clk.WaitNotifications()
		if w != 500*time.Millisecond {
			t.Fatalf("429 wait = %v, want 500ms", w)
		}
		clk.Advance(500 * time.Millisecond)

		if err := <-done; err != nil {
			t.Fatalf("doJSON after 429 retry error: %v", err)
		}
		if !out.OK || attempts.Load() != 2 {
			t.Fatalf("out=%+v attempts=%d, want ok=true attempts=2", out, attempts.Load())
		}
	})

	t.Run("429 retry exhaustion surfaces typed APIError", func(t *testing.T) {
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"code":"RATE_LIMITED","message":"Busy","retry_after":0.1}`))
		}))
		defer srv.Close()

		c, _ := New(Config{
			Token:               "tok",
			APIBaseURL:          srv.URL,
			AllowInsecureHTTP:   true,
			HTTPClient:          srv.Client(),
			Clock:               clk,
			MaxRateLimitRetries: 1,
		})

		done := make(chan error, 1)
		go func() {
			done <- c.doJSON(context.Background(), http.MethodPost, "/channels/{id}/messages", "/channels/2/messages", "2", nil, nil)
		}()
		<-clk.WaitNotifications()
		clk.Advance(100 * time.Millisecond)

		err := <-done
		var apiErr *model.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != 429 || apiErr.Code != "RATE_LIMITED" {
			t.Fatalf("err = %v, want 429 APIError", err)
		}
		if attempts.Load() != 2 {
			t.Fatalf("attempts = %d, want 2 (initial + 1 retry)", attempts.Load())
		}
	})

	t.Run("5xx is NOT automatically retried", func(t *testing.T) {
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"INTERNAL_ERROR","message":"boom"}`))
		}))
		defer srv.Close()

		c, _ := New(Config{
			Token:             "tok",
			APIBaseURL:        srv.URL,
			AllowInsecureHTTP: true,
			HTTPClient:        srv.Client(),
			Clock:             clk,
		})
		err := c.doJSON(context.Background(), http.MethodPost, "/channels/{id}/messages", "/channels/3/messages", "3", nil, nil)
		if !errors.Is(err, &model.APIError{StatusCode: 500, Code: "INTERNAL_ERROR"}) {
			t.Fatalf("err = %v, want 500 INTERNAL_ERROR", err)
		}
		if attempts.Load() != 1 {
			t.Fatalf("5xx attempts = %d, want 1 (must not replay writes)", attempts.Load())
		}
	})

	t.Run("transport error redacts token and is NOT retried", func(t *testing.T) {
		var attempts atomic.Int32
		rt := rtFunc(func(r *http.Request) (*http.Response, error) {
			attempts.Add(1)
			return nil, errors.New("dial failed for secret-tok-999")
		})
		c, _ := New(Config{
			Token:      "secret-tok-999",
			APIBaseURL: "https://fluxer.com/api",
			HTTPClient: &http.Client{Transport: rt},
		})
		err := c.doJSON(context.Background(), http.MethodPost, "/channels/{id}/messages", "/channels/4/messages", "4", nil, nil)
		if err == nil || strings.Contains(err.Error(), "secret-tok-999") || !strings.Contains(err.Error(), "[REDACTED]") {
			t.Fatalf("transport error must redact token, got: %v", err)
		}
		if attempts.Load() != 1 {
			t.Fatalf("transport attempts = %d, want 1", attempts.Load())
		}
	})
}

func TestDoJSONErrorEdgeCases(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/big":
			_, _ = w.Write([]byte(strings.Repeat("x", 64)))
		case "/v1/badjson":
			_, _ = w.Write([]byte("{invalid"))
		}
	}))
	defer srv.Close()

	c, _ := New(Config{
		Token:             "tok",
		APIBaseURL:        srv.URL,
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
		MaxResponseBytes:  16,
	})

	// Unmarshalable request body.
	if err := c.doJSON(context.Background(), http.MethodPost, "/x", "/x", "", make(chan int), nil); err == nil {
		t.Fatal("expected marshal error for chan")
	}

	// Response too large.
	if err := c.doJSON(context.Background(), http.MethodGet, "/big", "/big", "", nil, nil); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("err = %v, want ErrResponseTooLarge", err)
	}

	// Invalid response JSON.
	var dst map[string]any
	if err := c.doJSON(context.Background(), http.MethodGet, "/badjson", "/badjson", "", nil, &dst); err == nil {
		t.Fatal("expected JSON decode error")
	}

	// Context canceled before request.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.doJSON(ctx, http.MethodGet, "/big", "/big", "", nil, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}

	// Context canceled during transport.
	rtCancel := rtFunc(func(r *http.Request) (*http.Response, error) {
		return nil, context.DeadlineExceeded
	})
	cCancel, _ := New(Config{Token: "tok", APIBaseURL: "https://fluxer.com/api", HTTPClient: &http.Client{Transport: rtCancel}})
	if err := cCancel.doJSON(context.Background(), http.MethodGet, "/x", "/x", "", nil, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want DeadlineExceeded", err)
	}

	// Body read error.
	rtReadErr := rtFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: badBody{err: errors.New("read failed")}, Header: make(http.Header)}, nil
	})
	cReadErr, _ := New(Config{Token: "tok", APIBaseURL: "https://fluxer.com/api", HTTPClient: &http.Client{Transport: rtReadErr}})
	if err := cReadErr.doJSON(context.Background(), http.MethodGet, "/x", "/x", "", nil, nil); err == nil || !strings.Contains(err.Error(), "read failed") {
		t.Fatalf("err = %v, want read failed", err)
	}

	// Invalid method triggers NewRequestWithContext error.
	if err := c.doJSON(context.Background(), "BAD METHOD", "/x", "/x", "", nil, nil); err == nil {
		t.Fatal("expected build request error for invalid HTTP method")
	}
}

type rtFunc func(*http.Request) (*http.Response, error)

func (f rtFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type badBody struct{ err error }

func (b badBody) Read([]byte) (int, error) { return 0, b.err }
func (b badBody) Close() error             { return nil }
