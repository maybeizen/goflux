package gateway

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestBuildGatewayURLAndConfigValidation(t *testing.T) {
	cases := []struct {
		name          string
		raw           string
		ver           int
		compress      bool
		allowInsecure bool
		wantContains  []string
		wantErr       error
	}{
		{
			name:         "wss uncompressed",
			raw:          "wss://gateway.fluxer.com",
			ver:          1,
			wantContains: []string{"wss://gateway.fluxer.com?", "encoding=json", "v=1"},
		},
		{
			name:         "preserves existing query and enables zstd-stream",
			raw:          "wss://gw.selfhosted.example/ws?region=eu",
			ver:          0,
			compress:     true,
			wantContains: []string{"region=eu", "v=1", "encoding=json", "compress=zstd-stream", "stream=1"},
		},
		{
			name:          "ws rejected without opt-in",
			raw:           "ws://127.0.0.1:8080",
			ver:           1,
			allowInsecure: false,
			wantErr:       ErrInsecureScheme,
		},
		{
			name:          "ws allowed with opt-in",
			raw:           "ws://127.0.0.1:8080",
			ver:           1,
			allowInsecure: true,
			wantContains:  []string{"ws://127.0.0.1:8080?", "v=1", "encoding=json"},
		},
		{name: "empty", raw: " ", wantErr: ErrInvalidURL},
		{name: "missing host", raw: "wss:///ws", wantErr: ErrInvalidURL},
		{name: "userinfo", raw: "wss://u:p@gw.example", wantErr: ErrInvalidURL},
		{name: "fragment", raw: "wss://gw.example#frag", wantErr: ErrInvalidURL},
		{name: "http scheme", raw: "https://gw.example", wantErr: ErrInvalidURL},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BuildGatewayURL(tc.raw, tc.ver, tc.compress, tc.allowInsecure)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("err = %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected err: %v", err)
			}
			for _, sub := range tc.wantContains {
				if !strings.Contains(got, sub) {
					t.Fatalf("URL %q missing %q", got, sub)
				}
			}
		})
	}

	// Config options and validation.
	cfg := defaultConfig()
	for _, opt := range []Option{
		WithToken("bot-secret"),
		WithGatewayURL(""),
		WithAllowInsecureWS(true),
		WithCompression(true),
		WithDialer(nil),
		WithClock(nil),
		WithLogger(slog.Default()),
		WithDispatchHandler(func(context.Context, DispatchEvent) {}),
		WithErrorHandler(func(error) {}),
		WithDispatchQueueSize(0),
		WithIgnoredEvents([]string{"TYPING_START"}),
		WithIdentifyFlags(4),
		WithShard(0, 2),
		WithPresence(PresenceUpdateData{Status: "online"}),
		WithReconnectPolicy(ReconnectPolicy{BaseDelay: 0, MaxDelay: 0, MaxAttempts: 3}),
		WithDialTimeout(0),
		WithMaxDecompressedBytes(0),
	} {
		opt(&cfg)
	}
	cfg.Version = 0
	if err := validateConfig(&cfg); err != nil {
		t.Fatalf("validateConfig valid: %v", err)
	}

	// Delay calculation with defaults and max capping.
	if d := cfg.ReconnectPolicy.delayForAttempt(1); d != DefaultReconnectBaseDelay {
		t.Fatalf("attempt 1 delay = %v", d)
	}
	if d := cfg.ReconnectPolicy.delayForAttempt(10); d != DefaultReconnectMaxDelay {
		t.Fatalf("attempt 10 delay = %v, want max %v", d, DefaultReconnectMaxDelay)
	}

	// Error cases in validateConfig.
	badTok := defaultConfig()
	badTok.Token = "bad\ntok"
	if err := validateConfig(&badTok); !errors.Is(err, ErrEmptyToken) {
		t.Fatalf("bad token err = %v", err)
	}
	badURL := defaultConfig()
	badURL.Token = "tok"
	badURL.GatewayURL = "ws://127.0.0.1"
	if err := validateConfig(&badURL); !errors.Is(err, ErrInsecureScheme) {
		t.Fatalf("bad url err = %v", err)
	}
	tooManyIgnored := defaultConfig()
	tooManyIgnored.Token = "tok"
	tooManyIgnored.IgnoredEvents = make([]string, MaxIgnoredEvents+1)
	if err := validateConfig(&tooManyIgnored); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("too many ignored err = %v", err)
	}
	badShard := defaultConfig()
	badShard.Token = "tok"
	badShard.Shard = &[2]int{2, 2}
	if err := validateConfig(&badShard); !errors.Is(err, ErrInvalidPayload) {
		t.Fatalf("bad shard err = %v", err)
	}
}

func TestSessionStateAndStrings(t *testing.T) {
	for _, st := range []State{
		StateDisconnected, StateConnecting, StateHandshaking,
		StateIdentifying, StateResuming, StateReady,
		StateReconnecting, StateClosing, State(99),
	} {
		if st.String() == "" {
			t.Fatalf("empty string for state %d", st)
		}
	}

	var ss sessionState
	ss.setState(StateConnecting)
	if g := ss.nextGeneration(); g != 1 {
		t.Fatalf("gen = %d, want 1", g)
	}
	if ss.heartbeatSeq() != nil {
		t.Fatal("initial heartbeatSeq must be nil")
	}
	if _, _, _, ok := ss.resumeInfo(); ok {
		t.Fatal("initial resumeInfo must be false")
	}

	ss.advanceSeq("", nil)
	s1 := int64(5)
	ss.advanceSeq("", &s1)
	sOld := int64(3)
	ss.advanceSeq("", &sOld)
	if ss.heartbeatSeq() != int64(5) {
		t.Fatalf("heartbeatSeq = %v, want 5", ss.heartbeatSeq())
	}

	ss.setReady("sess-1", "wss://gw.example/resume")
	// Stale sessionID cannot advance current session's sequence.
	sStale := int64(999)
	ss.advanceSeq("sess-old", &sStale)
	if ss.heartbeatSeq() != int64(5) {
		t.Fatalf("stale session overwrote heartbeatSeq: %v", ss.heartbeatSeq())
	}
	sid, rurl, seq, ok := ss.resumeInfo()
	if !ok || sid != "sess-1" || rurl != "wss://gw.example/resume" || seq != 5 {
		t.Fatalf("resumeInfo = (%q, %q, %d, %v)", sid, rurl, seq, ok)
	}

	// isTrustedResumeURL boundary checks.
	if !isTrustedResumeURL("wss://gw.example", "wss://gw.example/resume?r=1", false) {
		t.Fatal("same-host wss resume URL should be trusted")
	}
	if isTrustedResumeURL("://bad", "wss://gw.example", false) {
		t.Fatal("invalid base URL should return false")
	}
	if isTrustedResumeURL("wss://gw.example", "wss://attacker.example", false) {
		t.Fatal("cross-host resume URL must be rejected")
	}
	if isTrustedResumeURL("wss://gw.example", "ws://gw.example", true) {
		t.Fatal("wss->ws downgrade resume URL must be rejected even when allowInsecure=true")
	}
	if isTrustedResumeURL("ws://gw.example", "ws://gw.example/r", false) {
		t.Fatal("ws resume URL must be rejected when allowInsecure=false")
	}
	if isTrustedResumeURL("ws://gw.example", "ftp://gw.example", true) {
		t.Fatal("non-ws scheme must be rejected")
	}
	if isTrustedResumeURL("wss://gw.example", "wss://user@gw.example", false) {
		t.Fatal("userinfo in resume URL must be rejected")
	}

	t0 := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	if !ss.markHeartbeatSent(t0) {
		t.Fatal("first markHeartbeatSent should return true")
	}
	if ss.markHeartbeatSent(t0.Add(time.Second)) {
		t.Fatal("second markHeartbeatSent before ACK must return false")
	}
	ss.markHeartbeatACK(t0.Add(42 * time.Millisecond))
	snap := ss.snapshot()
	if snap.HeartbeatLatency != 42*time.Millisecond || snap.State != StateReady {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}

	ss.clearSession()
	if _, _, _, ok := ss.resumeInfo(); ok {
		t.Fatal("resumeInfo after clearSession must be false")
	}

	// writeCommandLocked propagates codec.Compress errors.
	c, _ := New(WithToken("tok"))
	closedCodec := NewZstdStreamCodec(1024)
	closedCodec.Close()
	if err := c.writeCommandLocked(context.Background(), nil, closedCodec, OpcodeHeartbeat, nil); err == nil {
		t.Fatal("expected error writing through closed zstd codec")
	}
}

func FuzzBuildGatewayURL(f *testing.F) {
	f.Add("wss://gateway.fluxer.com")
	f.Add("ws://127.0.0.1:8080/ws?x=1")
	f.Add("https://invalid")
	f.Add("wss://user:pass@host")
	f.Fuzz(func(t *testing.T, raw string) {
		_, _ = BuildGatewayURL(raw, 1, true, false)
	})
}
