package discovery_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maybeizen/goflux/discovery"
)

func TestNormalizeAPIBaseURL(t *testing.T) {
	cases := []struct {
		name          string
		raw           string
		ver           int
		allowInsecure bool
		want          string
		wantErr       error
	}{
		{
			name: "hosted api_public",
			raw:  "https://fluxer.com/api",
			ver:  1,
			want: "https://fluxer.com/api/v1",
		},
		{
			name: "already has v1 suffix",
			raw:  "https://fluxer.com/api/v1/",
			ver:  1,
			want: "https://fluxer.com/api/v1",
		},
		{
			name: "self-hosted path prefix with trailing slash",
			raw:  "https://chat.example.com/subpath/api/",
			ver:  0, // defaults to 1
			want: "https://chat.example.com/subpath/api/v1",
		},
		{
			name:          "http rejected by default",
			raw:           "http://localhost:8080/api",
			ver:           1,
			allowInsecure: false,
			wantErr:       discovery.ErrInsecureScheme,
		},
		{
			name:          "http allowed when opt-in",
			raw:           "http://localhost:8080/api",
			ver:           1,
			allowInsecure: true,
			want:          "http://localhost:8080/api/v1",
		},
		{
			name:    "unsupported scheme",
			raw:     "ftp://example.com/api",
			ver:     1,
			wantErr: discovery.ErrInvalidURL,
		},
		{
			name:    "empty url",
			raw:     "   ",
			ver:     1,
			wantErr: discovery.ErrInvalidURL,
		},
		{
			name:    "missing host",
			raw:     "https:///api",
			ver:     1,
			wantErr: discovery.ErrInvalidURL,
		},
		{
			name:    "userinfo rejected",
			raw:     "https://user:pass@example.com/api",
			ver:     1,
			wantErr: discovery.ErrInvalidURL,
		},
		{
			name:    "query rejected",
			raw:     "https://example.com/api?foo=bar",
			ver:     1,
			wantErr: discovery.ErrInvalidURL,
		},
		{
			name:    "fragment rejected",
			raw:     "https://example.com/api#frag",
			ver:     1,
			wantErr: discovery.ErrInvalidURL,
		},
		{
			name:    "bare trailing question mark rejected",
			raw:     "https://example.com/api?",
			ver:     1,
			wantErr: discovery.ErrInvalidURL,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := discovery.NormalizeAPIBaseURL(tc.raw, tc.ver, tc.allowInsecure)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestResolverExplicitOverrideAndConfigValidation(t *testing.T) {
	// Invalid instance URL fails in NewResolver.
	if _, err := discovery.NewResolver(discovery.Config{InstanceURL: "http://localhost:8080"}); !errors.Is(err, discovery.ErrInsecureScheme) {
		t.Fatalf("expected ErrInsecureScheme, got %v", err)
	}
	// Invalid override fails in NewResolver.
	if _, err := discovery.NewResolver(discovery.Config{APIBaseURLOverride: "http://localhost:8080/api"}); !errors.Is(err, discovery.ErrInsecureScheme) {
		t.Fatalf("expected ErrInsecureScheme for override, got %v", err)
	}

	// Explicit override performs zero network calls.
	r, err := discovery.NewResolver(discovery.Config{
		APIBaseURLOverride: "https://selfhosted.example/fluxer/api/v1",
	})
	if err != nil {
		t.Fatalf("NewResolver error: %v", err)
	}
	res, err := r.Resolve(context.Background())
	if err != nil {
		t.Fatalf("Resolve override error: %v", err)
	}
	if res.InstanceURL != discovery.DefaultInstanceURL {
		t.Fatalf("InstanceURL = %q, want %q", res.InstanceURL, discovery.DefaultInstanceURL)
	}
	if res.APIBaseURL != "https://selfhosted.example/fluxer/api/v1" {
		t.Fatalf("APIBaseURL = %q", res.APIBaseURL)
	}
}

func TestResolverWellKnownSuccessAndIsolation(t *testing.T) {
	srvA := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/prefix/.well-known/fluxer" {
			t.Errorf("unexpected path: %s", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Header.Get("Authorization") != "" {
			t.Errorf("discovery request leaked Authorization header")
		}
		if r.Header.Get("User-Agent") != "GoFluxTest/1.0" {
			t.Errorf("User-Agent = %q, want GoFluxTest/1.0", r.Header.Get("User-Agent"))
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"api_code_version": 1,
			"endpoints": {
				"api_public": "http://127.0.0.1:9001/prefix/api",
				"gateway": "ws://127.0.0.1:9001/gw/",
				"media": "http://127.0.0.1:9001/media/",
				"static_cdn": "http://127.0.0.1:9001/cdn/",
				"invite": "http://127.0.0.1:9001/inv/"
			},
			"features": {"self_hosted": true}
		}`))
	}))
	defer srvA.Close()

	srvB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"endpoints": {
				"api_public": "https://other.example/api"
			}
		}`))
	}))
	defer srvB.Close()

	resA, err := discovery.NewResolver(discovery.Config{
		InstanceURL:       srvA.URL + "/prefix",
		HTTPClient:        srvA.Client(),
		AllowInsecureHTTP: true,
		UserAgent:         "GoFluxTest/1.0",
	})
	if err != nil {
		t.Fatalf("NewResolver A: %v", err)
	}
	resB, err := discovery.NewResolver(discovery.Config{
		InstanceURL:       srvB.URL,
		HTTPClient:        srvB.Client(),
		AllowInsecureHTTP: true,
	})
	if err != nil {
		t.Fatalf("NewResolver B: %v", err)
	}

	gotA, err := resA.Resolve(context.Background())
	if err != nil {
		t.Fatalf("Resolve A: %v", err)
	}
	gotB, err := resB.Resolve(context.Background())
	if err != nil {
		t.Fatalf("Resolve B: %v", err)
	}

	if gotA.APIBaseURL != "http://127.0.0.1:9001/prefix/api/v1" {
		t.Fatalf("gotA.APIBaseURL = %q", gotA.APIBaseURL)
	}
	if gotA.GatewayURL != "ws://127.0.0.1:9001/gw" || gotA.MediaURL != "http://127.0.0.1:9001/media" ||
		gotA.StaticCDNURL != "http://127.0.0.1:9001/cdn" || gotA.InviteURL != "http://127.0.0.1:9001/inv" {
		t.Fatalf("unexpected gotA endpoints: %+v", gotA)
	}
	if gotA.Features["self_hosted"] != true {
		t.Fatalf("gotA.Features = %v", gotA.Features)
	}
	if gotB.APIBaseURL != "https://other.example/api/v1" || gotB.APICodeVersion != 1 {
		t.Fatalf("unexpected gotB: %+v", gotB)
	}
}

func TestResolverErrorsAndCancellation(t *testing.T) {
	t.Run("non-200 status", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()
		r, _ := discovery.NewResolver(discovery.Config{InstanceURL: srv.URL, HTTPClient: srv.Client(), AllowInsecureHTTP: true})
		_, err := r.Resolve(context.Background())
		if !errors.Is(err, discovery.ErrUnexpectedStatus) {
			t.Fatalf("err = %v, want ErrUnexpectedStatus", err)
		}
	})

	t.Run("body too large", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(strings.Repeat("a", 64)))
		}))
		defer srv.Close()
		r, _ := discovery.NewResolver(discovery.Config{
			InstanceURL:       srv.URL,
			HTTPClient:        srv.Client(),
			AllowInsecureHTTP: true,
			MaxBodyBytes:      16,
		})
		_, err := r.Resolve(context.Background())
		if !errors.Is(err, discovery.ErrBodyTooLarge) {
			t.Fatalf("err = %v, want ErrBodyTooLarge", err)
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("{not json"))
		}))
		defer srv.Close()
		r, _ := discovery.NewResolver(discovery.Config{InstanceURL: srv.URL, HTTPClient: srv.Client(), AllowInsecureHTTP: true})
		if _, err := r.Resolve(context.Background()); err == nil {
			t.Fatal("expected JSON decode error")
		}
	})

	t.Run("missing api_public", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"endpoints":{}}`))
		}))
		defer srv.Close()
		r, _ := discovery.NewResolver(discovery.Config{InstanceURL: srv.URL, HTTPClient: srv.Client(), AllowInsecureHTTP: true})
		_, err := r.Resolve(context.Background())
		if !errors.Is(err, discovery.ErrMissingAPIEndpoint) {
			t.Fatalf("err = %v, want ErrMissingAPIEndpoint", err)
		}
	})

	t.Run("invalid discovered endpoints", func(t *testing.T) {
		payloads := []struct {
			name    string
			body    string
			wantErr error
		}{
			{"bad api_public", `{"endpoints":{"api_public":"ftp://bad"}}`, discovery.ErrInvalidURL},
			{"bad gateway scheme", `{"endpoints":{"api_public":"https://ok.example/api","gateway":"https://not-ws"}}`, discovery.ErrInvalidURL},
			{"bad gateway url", `{"endpoints":{"api_public":"https://ok.example/api","gateway":"ws://user@bad"}}`, discovery.ErrInvalidURL},
			{"bad media", `{"endpoints":{"api_public":"https://ok.example/api","media":"ftp://bad"}}`, discovery.ErrInvalidURL},
			{"bad static_cdn", `{"endpoints":{"api_public":"https://ok.example/api","static_cdn":"ftp://bad"}}`, discovery.ErrInvalidURL},
			{"bad invite", `{"endpoints":{"api_public":"https://ok.example/api","invite":"ftp://bad"}}`, discovery.ErrInvalidURL},
		}
		for _, tc := range payloads {
			t.Run(tc.name, func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					_, _ = w.Write([]byte(tc.body))
				}))
				defer srv.Close()
				r, _ := discovery.NewResolver(discovery.Config{InstanceURL: srv.URL, HTTPClient: srv.Client(), AllowInsecureHTTP: true})
				_, err := r.Resolve(context.Background())
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
			})
		}
	})

	t.Run("insecure ws rejected over https server", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"endpoints":{"api_public":"https://ok.example/api","gateway":"ws://insecure.example"}}`))
		}))
		defer srv.Close()
		r, err := discovery.NewResolver(discovery.Config{InstanceURL: srv.URL, HTTPClient: srv.Client()})
		if err != nil {
			t.Fatalf("NewResolver TLS: %v", err)
		}
		_, err = r.Resolve(context.Background())
		if !errors.Is(err, discovery.ErrInsecureScheme) {
			t.Fatalf("err = %v, want ErrInsecureScheme", err)
		}
	})

	t.Run("valid wss with query params preserved over https server", func(t *testing.T) {
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"endpoints":{"api_public":"https://ok.example/api","gateway":"wss://gw.example/?region=eu"}}`))
		}))
		defer srv.Close()
		r, err := discovery.NewResolver(discovery.Config{InstanceURL: srv.URL, HTTPClient: srv.Client()})
		if err != nil {
			t.Fatalf("NewResolver TLS: %v", err)
		}
		res, err := r.Resolve(context.Background())
		if err != nil {
			t.Fatalf("Resolve TLS: %v", err)
		}
		if res.GatewayURL != "wss://gw.example?region=eu" {
			t.Fatalf("GatewayURL = %q, want wss://gw.example?region=eu", res.GatewayURL)
		}
	})

	t.Run("https to http downgrade redirect blocked and caller CheckRedirect honored", func(t *testing.T) {
		plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"endpoints":{"api_public":"https://ok.example/api"}}`))
		}))
		defer plain.Close()

		var tlsSrv *httptest.Server
		tlsSrv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/downgrade/.well-known/fluxer":
				http.Redirect(w, r, plain.URL+"/.well-known/fluxer", http.StatusFound)
			case "/loop/.well-known/fluxer":
				http.Redirect(w, r, tlsSrv.URL+"/loop/.well-known/fluxer", http.StatusFound)
			case "/ok/.well-known/fluxer":
				http.Redirect(w, r, tlsSrv.URL+"/final", http.StatusFound)
			case "/final":
				_, _ = w.Write([]byte(`{"endpoints":{"api_public":"https://ok.example/api"}}`))
			}
		}))
		defer tlsSrv.Close()

		rDown, _ := discovery.NewResolver(discovery.Config{InstanceURL: tlsSrv.URL + "/downgrade", HTTPClient: tlsSrv.Client()})
		if _, err := rDown.Resolve(context.Background()); !errors.Is(err, discovery.ErrInsecureScheme) {
			t.Fatalf("downgrade redirect err = %v, want ErrInsecureScheme", err)
		}

		rLoop, _ := discovery.NewResolver(discovery.Config{InstanceURL: tlsSrv.URL + "/loop", HTTPClient: tlsSrv.Client()})
		if _, err := rLoop.Resolve(context.Background()); err == nil || !strings.Contains(err.Error(), "10 redirects") {
			t.Fatalf("loop redirect err = %v, want 10 redirects", err)
		}

		rOK, _ := discovery.NewResolver(discovery.Config{InstanceURL: tlsSrv.URL + "/ok", HTTPClient: tlsSrv.Client()})
		if res, err := rOK.Resolve(context.Background()); err != nil || res.APIBaseURL != "https://ok.example/api/v1" {
			t.Fatalf("same-https redirect = %v, %v", res, err)
		}

		customClient := tlsSrv.Client()
		customClient.CheckRedirect = func(*http.Request, []*http.Request) error {
			return errors.New("custom discovery stop")
		}
		rCustom, _ := discovery.NewResolver(discovery.Config{InstanceURL: tlsSrv.URL + "/ok", HTTPClient: customClient})
		if _, err := rCustom.Resolve(context.Background()); err == nil || !strings.Contains(err.Error(), "custom discovery stop") {
			t.Fatalf("custom redirect err = %v", err)
		}
	})

	t.Run("context canceled", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"endpoints":{"api_public":"https://ok.example/api"}}`))
		}))
		defer srv.Close()
		r, _ := discovery.NewResolver(discovery.Config{InstanceURL: srv.URL, HTTPClient: srv.Client(), AllowInsecureHTTP: true})
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := r.Resolve(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	})

	t.Run("read body error", func(t *testing.T) {
		rt := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       errReadCloser{err: errors.New("read boom")},
				Header:     make(http.Header),
			}, nil
		})
		r, _ := discovery.NewResolver(discovery.Config{
			InstanceURL: "https://example.com",
			HTTPClient:  &http.Client{Transport: rt},
		})
		if _, err := r.Resolve(context.Background()); err == nil || !strings.Contains(err.Error(), "read boom") {
			t.Fatalf("err = %v, want read boom", err)
		}
	})

	t.Run("nil context fails NewRequestWithContext", func(t *testing.T) {
		r, _ := discovery.NewResolver(discovery.Config{InstanceURL: "https://example.com"})
		//lint:ignore SA1012 intentionally testing nil context error path
		//nolint:staticcheck // intentionally testing nil context error path
		if _, err := r.Resolve(nil); err == nil {
			t.Fatal("expected error for nil context")
		}
	})
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type errReadCloser struct{ err error }

func (e errReadCloser) Read([]byte) (int, error) { return 0, e.err }
func (e errReadCloser) Close() error             { return nil }
