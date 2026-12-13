package gateway_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/coder/websocket"

	"github.com/maybeizen/goflux/gateway"
)

func TestCoderDialerReadWriteCloseAndConcurrentWrites(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()

		// Echo first 2 messages (1 text, 1 binary), then close with 4004.
		for i := 0; i < 2; i++ {
			typ, data, err := conn.Read(r.Context())
			if err != nil {
				return
			}
			if err := conn.Write(r.Context(), typ, data); err != nil {
				return
			}
		}
		_ = conn.Close(websocket.StatusCode(gateway.CloseAuthenticationFailed), "invalid token")
	}))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	dialer := &gateway.CoderDialer{HTTPClient: srv.Client()}

	// Invalid URL dial error.
	if _, err := dialer.Dial(context.Background(), "ws://127.0.0.1:1"); err == nil {
		t.Fatal("expected dial error on refused port")
	}

	conn, err := dialer.Dial(context.Background(), wsURL)
	if err != nil {
		t.Fatalf("Dial error: %v", err)
	}
	defer func() { _ = conn.Close(gateway.CloseNormal, "done") }()

	// Concurrent writes must be serialized without panics or races.
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		if err := conn.Write(context.Background(), gateway.MessageText, []byte(`{"op":1,"d":null}`)); err != nil {
			t.Errorf("Write text error: %v", err)
		}
	}()
	go func() {
		defer wg.Done()
		if err := conn.Write(context.Background(), gateway.MessageBinary, []byte{1, 2, 3}); err != nil {
			t.Errorf("Write binary error: %v", err)
		}
	}()
	wg.Wait()

	var sawText, sawBin bool
	for i := 0; i < 2; i++ {
		typ, _, err := conn.Read(context.Background())
		if err != nil {
			t.Fatalf("Read[%d] error: %v", i, err)
		}
		if typ == gateway.MessageText {
			sawText = true
		}
		if typ == gateway.MessageBinary {
			sawBin = true
		}
	}
	if !sawText || !sawBin {
		t.Fatalf("expected both text and binary echoes, got text=%v bin=%v", sawText, sawBin)
	}

	// Next Read must surface typed *gateway.CloseError with 4004.
	_, _, err = conn.Read(context.Background())
	if !errors.Is(err, &gateway.CloseError{Code: gateway.CloseAuthenticationFailed}) {
		t.Fatalf("Read close err = %v, want CloseError(4004)", err)
	}

	// Non-CloseError read error (canceled context).
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := conn.Read(cctx); err == nil {
		t.Fatal("expected error reading with canceled context")
	}
}
