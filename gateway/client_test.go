package gateway_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/maybeizen/goflux/gateway"
	"github.com/maybeizen/goflux/internal/testkit"
)

// fakeConn is an in-memory deterministic gateway.Conn for unit testing
// heartbeats, reconnects, resumes, and failure injection without network timing.
type fakeConn struct {
	mu            sync.Mutex
	inCh          chan fakeFrame
	outCh         chan fakeFrame
	readCh        chan struct{}
	closed        bool
	closeErr      error
	writeErr      error
	writeErrAfter int
	writes        int
	closeLog      []gateway.CloseCode
}

type fakeFrame struct {
	typ  gateway.MessageType
	data []byte
	err  error
}

func newFakeConn() *fakeConn {
	return &fakeConn{
		inCh:   make(chan fakeFrame, 32),
		outCh:  make(chan fakeFrame, 32),
		readCh: make(chan struct{}, 32),
	}
}

func (f *fakeConn) push(jsonText string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return
	}
	f.inCh <- fakeFrame{typ: gateway.MessageText, data: []byte(jsonText)}
}

func (f *fakeConn) pushErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return
	}
	f.inCh <- fakeFrame{err: err}
}

func (f *fakeConn) Read(ctx context.Context) (gateway.MessageType, []byte, error) {
	select {
	case <-ctx.Done():
		return 0, nil, ctx.Err()
	case fr, ok := <-f.inCh:
		if !ok {
			return 0, nil, io.EOF
		}
		if fr.err != nil {
			return 0, nil, fr.err
		}
		select {
		case f.readCh <- struct{}{}:
		default:
		}
		return fr.typ, fr.data, nil
	}
}

func (f *fakeConn) Write(ctx context.Context, typ gateway.MessageType, data []byte) error {
	f.mu.Lock()
	f.writes++
	werr := f.writeErr
	if f.writeErrAfter > 0 && f.writes <= f.writeErrAfter {
		werr = nil
	}
	closed := f.closed
	f.mu.Unlock()
	if werr != nil {
		return werr
	}
	if closed {
		return io.ErrClosedPipe
	}
	cp := append([]byte(nil), data...)
	select {
	case f.outCh <- fakeFrame{typ: typ, data: cp}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (f *fakeConn) Close(code gateway.CloseCode, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closeLog = append(f.closeLog, code)
	if !f.closed {
		f.closed = true
		close(f.inCh)
	}
	return f.closeErr
}

type dialerFunc func(ctx context.Context, url string) (gateway.Conn, error)

func (f dialerFunc) Dial(ctx context.Context, url string) (gateway.Conn, error) { return f(ctx, url) }

func TestClientRealWebSocketLifecycleUncompressedAndCompressed(t *testing.T) {
	for _, compress := range []bool{false, true} {
		name := "uncompressed"
		if compress {
			name = "zstd-stream"
		}
		t.Run(name, func(t *testing.T) {
			var gotQuery string
			var gotIdentify map[string]any
			var gotPresence atomic.Bool

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotQuery = r.URL.RawQuery
				conn, err := websocket.Accept(w, r, nil)
				if err != nil {
					return
				}
				defer func() { _ = conn.CloseNow() }()

				var srvCodec *gateway.ZstdStreamCodec
				if compress {
					srvCodec = gateway.NewZstdStreamCodec(0)
					defer srvCodec.Close()
				}

				send := func(msg string) error {
					if srvCodec != nil {
						b, err := srvCodec.Compress([]byte(msg))
						if err != nil {
							return err
						}
						return conn.Write(r.Context(), websocket.MessageBinary, b)
					}
					return conn.Write(r.Context(), websocket.MessageText, []byte(msg))
				}

				recv := func() ([]byte, error) {
					if srvCodec != nil {
						return srvCodec.NextPayload(r.Context(), func(ctx context.Context) ([]byte, error) {
							_, d, err := conn.Read(ctx)
							return d, err
						})
					}
					_, d, err := conn.Read(r.Context())
					return d, err
				}

				// 1. Send Hello.
				if err := send(`{"op":10,"d":{"heartbeat_interval":41250}}`); err != nil {
					return
				}
				// 2. Receive Identify.
				rawID, err := recv()
				if err != nil {
					return
				}
				_ = json.Unmarshal(rawID, &gotIdentify)

				// 3. Send READY + custom dispatch + GatewayError + unknown op + invalid JSON (uncompressed only).
				_ = send(`{"op":0,"s":1,"t":"READY","d":{"v":1,"session_id":"sess-live","user":{"id":"1","username":"bot","discriminator":"0001"}}}`)
				_ = send(`{"op":12,"d":{"code":"VOICE_FULL","message":"Channel full"}}`)
				_ = send(`{"op":99,"d":{}}`)
				if !compress {
					_ = send(`{malformed-json`)
				}
				_ = send(`{"op":0,"s":2,"t":"MESSAGE_CREATE","d":{"id":"99","content":"hi"}}`)
				// Server-requested heartbeat.
				_ = send(`{"op":1,"d":null}`)

				// Read client heartbeat + presence command until client closes.
				for {
					raw, err := recv()
					if err != nil {
						return
					}
					env, err := gateway.DecodeEnvelope(raw)
					if err != nil {
						continue
					}
					if env.Op == gateway.OpcodeHeartbeat {
						_ = send(`{"op":11}`)
					}
					if env.Op == gateway.OpcodePresenceUpdate {
						gotPresence.Store(true)
					}
				}
			}))
			defer srv.Close()

			wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
			dispatched := make(chan gateway.DispatchEvent, 8)
			errCh := make(chan error, 8)
			var panicOnce atomic.Bool

			client, err := gateway.New(
				nil, // nil option safely ignored
				gateway.WithToken("raw-bot-token"),
				gateway.WithGatewayURL(wsURL),
				gateway.WithAllowInsecureWS(true),
				gateway.WithCompression(compress),
				gateway.WithIgnoredEvents([]string{"TYPING_START"}),
				gateway.WithLogger(slog.New(slog.NewTextHandler(io.Discard, nil))),
				gateway.WithDispatchHandler(func(_ context.Context, ev gateway.DispatchEvent) {
					dispatched <- ev
					if ev.Type == "MESSAGE_CREATE" && panicOnce.CompareAndSwap(false, true) {
						panic("consumer boom")
					}
				}),
				gateway.WithErrorHandler(func(err error) {
					errCh <- err
				}),
			)
			if err != nil {
				t.Fatalf("gateway.New: %v", err)
			}

			// SendCommand before Open returns ErrNotConnected.
			if err := client.SendCommand(context.Background(), gateway.OpcodePresenceUpdate, gateway.PresenceUpdateData{Status: "online"}); !errors.Is(err, gateway.ErrNotConnected) {
				t.Fatalf("SendCommand before Open = %v, want ErrNotConnected", err)
			}
			// Close before Open is a safe no-op.
			if err := client.Close(); err != nil {
				t.Fatalf("Close before Open = %v", err)
			}

			if err := client.Open(context.Background()); err != nil {
				t.Fatalf("Open: %v", err)
			}
			// Duplicate Open fails with ErrAlreadyOpen.
			if err := client.Open(context.Background()); !errors.Is(err, gateway.ErrAlreadyOpen) {
				t.Fatalf("duplicate Open = %v, want ErrAlreadyOpen", err)
			}

			// Verify query params and Identify payload (raw token, no Discord intents).
			if !strings.Contains(gotQuery, "v=1") || !strings.Contains(gotQuery, "encoding=json") {
				t.Fatalf("unexpected query: %q", gotQuery)
			}
			if compress && (!strings.Contains(gotQuery, "compress=zstd-stream") || !strings.Contains(gotQuery, "stream=1")) {
				t.Fatalf("compressed query missing zstd-stream: %q", gotQuery)
			}
			dMap, _ := gotIdentify["d"].(map[string]any)
			if dMap["token"] != "raw-bot-token" {
				t.Fatalf("Identify token = %v, want raw-bot-token", dMap["token"])
			}
			if _, hasIntents := dMap["intents"]; hasIntents {
				t.Fatal("Identify must NOT include Discord intents field")
			}

			// Receive READY + MESSAGE_CREATE.
			var sawReady, sawMsg bool
			for !sawReady || !sawMsg {
				ev := <-dispatched
				if ev.Type == "READY" {
					sawReady = true
				}
				if ev.Type == "MESSAGE_CREATE" {
					sawMsg = true
				}
			}

			// Wait for non-fatal GatewayError + recovered panic error.
			if asyncErr := <-errCh; asyncErr == nil {
				t.Fatal("expected non-nil async error from GatewayError/panic")
			}

			// Send a presence command while connected.
			if err := client.SendCommand(context.Background(), gateway.OpcodePresenceUpdate, gateway.PresenceUpdateData{Status: "idle"}); err != nil {
				t.Fatalf("SendCommand: %v", err)
			}
			// Oversized SendCommand fails cleanly without tearing down connection.
			if err := client.SendCommand(context.Background(), gateway.OpcodePresenceUpdate, strings.Repeat("a", gateway.MaxClientFrameBytes)); !errors.Is(err, gateway.ErrFrameTooLarge) {
				t.Fatalf("oversized SendCommand = %v, want ErrFrameTooLarge", err)
			}

			snap := client.Snapshot()
			if snap.State != gateway.StateReady || snap.SessionID != "sess-live" {
				t.Fatalf("unexpected snapshot: %+v", snap)
			}

			if err := client.Close(); err != nil {
				t.Fatalf("Close: %v", err)
			}
			// Idempotent second Close.
			if err := client.Close(); err != nil {
				t.Fatalf("second Close: %v", err)
			}
			if client.Snapshot().State != gateway.StateDisconnected {
				t.Fatalf("state after Close = %v, want disconnected", client.Snapshot().State)
			}
		})
	}
}

func TestClientReconnectResumeInvalidSessionAndHeartbeatTimeout(t *testing.T) {
	clk := testkit.NewFakeClock(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))

	conn1 := newFakeConn()
	conn2 := newFakeConn()
	conn3 := newFakeConn()
	var dialCount atomic.Int32
	var dialedURLs []string
	var urlMu sync.Mutex

	dialer := dialerFunc(func(_ context.Context, u string) (gateway.Conn, error) {
		urlMu.Lock()
		dialedURLs = append(dialedURLs, u)
		urlMu.Unlock()
		switch dialCount.Add(1) {
		case 1:
			return conn1, nil
		case 2:
			return conn2, nil
		default:
			return conn3, nil
		}
	})

	readyCount := make(chan string, 4)
	client, err := gateway.New(
		gateway.WithToken("tok"),
		gateway.WithGatewayURL("wss://gw.example"),
		gateway.WithDialer(dialer),
		gateway.WithClock(clk),
		gateway.WithReconnectPolicy(gateway.ReconnectPolicy{BaseDelay: time.Second, MaxDelay: 4 * time.Second}),
		gateway.WithDispatchHandler(func(_ context.Context, ev gateway.DispatchEvent) {
			if ev.Type == "READY" || ev.Type == "RESUMED" {
				readyCount <- ev.Type
			}
		}),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// Conn 1: Hello -> Identify -> READY (with same-host resume_gateway_url) + deterministic Heartbeat ACK.
	conn1.push(`{"op":10,"d":{"heartbeat_interval":10000}}`)
	go func() {
		<-conn1.outCh // Identify
		conn1.push(`{"op":0,"s":1,"t":"READY","d":{"v":1,"session_id":"sess-A","resume_gateway_url":"wss://gw.example/resume","user":{"id":"1","username":"b","discriminator":"0001"}}}`)
		conn1.push(`{"op":11}`)
	}()

	if err := client.Open(context.Background()); err != nil {
		t.Fatalf("Open: %v", err)
	}
	if typ := <-readyCount; typ != "READY" {
		t.Fatalf("first event = %q, want READY", typ)
	}

	// Trigger 2 heartbeats without ACK on conn1 -> second tick causes ErrHeartbeatTimeout -> reconnect to resume.example!
	<-clk.WaitNotifications() // 10s
	clk.Advance(10 * time.Second)
	hb1 := <-conn1.outCh
	if !strings.Contains(string(hb1.data), `"op":1`) {
		t.Fatalf("expected heartbeat frame, got %s", hb1.data)
	}

	// Prepare conn2 for Resume -> RESUMED -> then op:7 Reconnect!
	conn2.push(`{"op":10,"d":{"heartbeat_interval":60000}}`)
	go func() {
		resumeFrame := <-conn2.outCh
		if !strings.Contains(string(resumeFrame.data), `"op":6`) || !strings.Contains(string(resumeFrame.data), `"sess-A"`) {
			t.Errorf("expected Resume op:6 for sess-A, got %s", resumeFrame.data)
		}
		conn2.push(`{"op":0,"s":2,"t":"RESUMED","d":{}}`)
		conn2.push(`{"op":7}`) // Server requests reconnect
	}()

	// Prepare conn3: Hello -> Resume -> op:9 Invalid Session (d:false) -> client re-Identifies on open socket -> READY!
	conn3.push(`{"op":10,"d":{"heartbeat_interval":60000}}`)
	go func() {
		<-conn3.outCh // Resume
		conn3.push(`{"op":9,"d":false}`)
		reID := <-conn3.outCh // Fresh Identify on open socket
		if !strings.Contains(string(reID.data), `"op":2`) {
			t.Errorf("expected fresh Identify op:2 after op:9, got %s", reID.data)
		}
		conn3.push(`{"op":0,"s":1,"t":"READY","d":{"v":1,"session_id":"sess-B","user":{"id":"1","username":"b","discriminator":"0001"}}}`)
	}()

	// Advance clock for 2nd heartbeat (missed ACK -> timeout on conn1, 10s) + 1s backoff for conn2,
	// without triggering conn2/conn3's 60s heartbeat timers.
	for {
		select {
		case typ := <-readyCount:
			if typ != "RESUMED" {
				t.Fatalf("second event = %q, want RESUMED", typ)
			}
			goto afterResumed
		case d := <-clk.WaitNotifications():
			if d <= 10*time.Second {
				clk.Advance(d)
			}
		}
	}
afterResumed:

	// Backoff before conn3 (after op:7 Reconnect).
	<-clk.WaitNotifications() // 1s backoff before conn3 (or conn2 hb)
	clk.Advance(time.Second)
	select {
	case typ := <-readyCount:
		if typ != "READY" {
			t.Fatalf("third event = %q, want READY", typ)
		}
	case <-clk.WaitNotifications():
		clk.Advance(time.Second)
		if typ := <-readyCount; typ != "READY" {
			t.Fatalf("third event = %q, want READY", typ)
		}
	}

	urlMu.Lock()
	hasResumeURL := len(dialedURLs) >= 2 && strings.HasPrefix(dialedURLs[1], "wss://gw.example/resume")
	urlMu.Unlock()
	if !hasResumeURL {
		t.Fatalf("expected conn2 to dial same-host resume_gateway_url, dialed=%v", dialedURLs)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestClientFatalCloseMaxAttemptsAndEdgeFailures(t *testing.T) {
	t.Run("New validation error", func(t *testing.T) {
		if _, err := gateway.New(); !errors.Is(err, gateway.ErrEmptyToken) {
			t.Fatalf("New() err = %v, want ErrEmptyToken", err)
		}
	})

	t.Run("fatal 4004 stops immediately without reconnect", func(t *testing.T) {
		var dials atomic.Int32
		c, _ := gateway.New(
			gateway.WithToken("bad-tok"),
			gateway.WithGatewayURL("wss://gw.example"),
			gateway.WithDialer(dialerFunc(func(context.Context, string) (gateway.Conn, error) {
				dials.Add(1)
				fc := newFakeConn()
				fc.pushErr(&gateway.CloseError{Code: gateway.CloseAuthenticationFailed, Reason: "bad token"})
				return fc, nil
			})),
		)
		err := c.Open(context.Background())
		if !errors.Is(err, &gateway.CloseError{Code: gateway.CloseAuthenticationFailed}) {
			t.Fatalf("Open(4004) err = %v, want CloseError(4004)", err)
		}
		if dials.Load() != 1 {
			t.Fatalf("fatal 4004 dialed %d times, want 1", dials.Load())
		}
	})

	t.Run("max reconnect attempts exhausted and dial error token redacted", func(t *testing.T) {
		clk := testkit.NewFakeClock(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
		c, _ := gateway.New(
			gateway.WithToken("secret-xyz"),
			gateway.WithGatewayURL("wss://gw.example"),
			gateway.WithClock(clk),
			gateway.WithReconnectPolicy(gateway.ReconnectPolicy{BaseDelay: time.Second, MaxAttempts: 1}),
			gateway.WithDialer(dialerFunc(func(context.Context, string) (gateway.Conn, error) {
				return nil, errors.New("dial failed for secret-xyz")
			})),
		)
		errCh := make(chan error, 1)
		go func() { errCh <- c.Open(context.Background()) }()
		<-clk.WaitNotifications()
		clk.Advance(time.Second)
		err := <-errCh
		if !errors.Is(err, gateway.ErrMaxReconnectAttempts) || strings.Contains(err.Error(), "secret-xyz") {
			t.Fatalf("Open(max attempts) err = %v", err)
		}
	})

	t.Run("cancel during Open and cancel during backoff", func(t *testing.T) {
		clk := testkit.NewFakeClock(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
		c, _ := gateway.New(
			gateway.WithToken("tok"),
			gateway.WithGatewayURL("wss://gw.example"),
			gateway.WithClock(clk),
			gateway.WithDialer(dialerFunc(func(context.Context, string) (gateway.Conn, error) {
				return nil, errors.New("temp fail")
			})),
		)
		ctx, cancel := context.WithCancel(context.Background())
		errCh := make(chan error, 1)
		go func() { errCh <- c.Open(ctx) }()
		<-clk.WaitNotifications()
		cancel()
		if err := <-errCh; !errors.Is(err, context.Canceled) {
			t.Fatalf("Open(canceled) err = %v, want context.Canceled", err)
		}
	})

	t.Run("invalid Hello, invalid READY, write errors, reidentify close, and nil dispatch handler", func(t *testing.T) {
		clk := testkit.NewFakeClock(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
		var step atomic.Int32
		c, _ := gateway.New(
			gateway.WithToken("tok"),
			gateway.WithGatewayURL("wss://gw.example"),
			gateway.WithClock(clk),
			gateway.WithReconnectPolicy(gateway.ReconnectPolicy{BaseDelay: time.Millisecond}),
			gateway.WithDialer(dialerFunc(func(context.Context, string) (gateway.Conn, error) {
				fc := newFakeConn()
				switch step.Add(1) {
				case 1:
					// Non-Hello first frame.
					fc.push(`{"op":11}`)
				case 2:
					// Hello with invalid heartbeat_interval.
					fc.push(`{"op":10,"d":{"heartbeat_interval":0}}`)
				case 3:
					// Hello ok, Identify write fails.
					fc.writeErr = errors.New("write boom")
					fc.push(`{"op":10,"d":{"heartbeat_interval":5000}}`)
				case 4:
					// Hello ok, invalid READY JSON.
					fc.push(`{"op":10,"d":{"heartbeat_interval":5000}}`)
					fc.push(`{"op":0,"s":1,"t":"READY","d":"not-an-object"}`)
				case 5:
					// Close 4003 (ActionReidentify) after Hello.
					fc.push(`{"op":10,"d":{"heartbeat_interval":5000}}`)
					fc.pushErr(&gateway.CloseError{Code: gateway.CloseNotAuthenticated})
				case 6:
					// Server-requested heartbeat write fails on 2nd write (after Identify).
					fc.writeErrAfter = 1
					fc.writeErr = errors.New("hb reply fail")
					fc.push(`{"op":10,"d":{"heartbeat_interval":60000}}`)
					fc.push(`{"op":1,"d":null}`)
				case 7:
					// op:9 InvalidSession re-Identify write fails on 2nd write (after Identify).
					fc.writeErrAfter = 1
					fc.writeErr = errors.New("reidentify fail")
					fc.push(`{"op":10,"d":{"heartbeat_interval":60000}}`)
					fc.push(`{"op":9,"d":false}`)
				case 8:
					// Heartbeat goroutine write fails on 2nd write (after Identify).
					fc.writeErrAfter = 1
					fc.writeErr = errors.New("bg hb fail")
					fc.push(`{"op":10,"d":{"heartbeat_interval":5000}}`)
				default:
					// Finally succeed with nil DispatchHandler (exercises direct advanceSeq path).
					fc.push(`{"op":10,"d":{"heartbeat_interval":5000}}`)
					fc.push(`{"op":0,"s":1,"t":"READY","d":{"v":1,"session_id":"ok","resume_gateway_url":"invalid://bad","user":{"id":"1","username":"b","discriminator":"0001"}}}`)
					fc.push(`{"op":0,"s":2,"t":"PING","d":{}}`)
				}
				return fc, nil
			})),
		)

		done := make(chan error, 1)
		go func() { done <- c.Open(context.Background()) }()
		for {
			select {
			case err := <-done:
				if err != nil {
					t.Fatalf("Open eventually failed: %v", err)
				}
				// Verify invalid resume_gateway_url fails cleanly on next reconnect if triggered, then close.
				_ = c.Close()
				return
			case d := <-clk.WaitNotifications():
				clk.Advance(d)
			}
		}
	})

	t.Run("dispatch backpressure exits cleanly on Close", func(t *testing.T) {
		blockHandler := make(chan struct{})
		entered := make(chan struct{})
		fc := newFakeConn()
		fc.push(`{"op":10,"d":{"heartbeat_interval":60000}}`)
		go func() {
			<-fc.outCh // Identify
			fc.push(`{"op":0,"s":1,"t":"READY","d":{"v":1,"session_id":"s","user":{"id":"1","username":"b","discriminator":"0001"}}}`)
			fc.push(`{"op":0,"s":2,"t":"E1","d":{}}`)
			fc.push(`{"op":0,"s":3,"t":"E2","d":{}}`)
			fc.push(`{"op":0,"s":4,"t":"E3","d":{}}`)
		}()

		var once sync.Once
		c, _ := gateway.New(
			gateway.WithToken("tok"),
			gateway.WithGatewayURL("wss://gw.example"),
			gateway.WithDispatchQueueSize(1),
			gateway.WithDialer(dialerFunc(func(context.Context, string) (gateway.Conn, error) { return fc, nil })),
			gateway.WithDispatchHandler(func(ctx context.Context, _ gateway.DispatchEvent) {
				once.Do(func() { close(entered) })
				select {
				case <-blockHandler:
				case <-ctx.Done():
				}
			}),
		)
		if err := c.Open(context.Background()); err != nil {
			t.Fatalf("Open: %v", err)
		}
		<-entered
		// Synchronize deterministically until reader has pulled Hello, READY, E1, and E2.
		for i := 0; i < 4; i++ {
			<-fc.readCh
		}
		if err := c.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		close(blockHandler)
	})

	t.Run("untrusted cross-host resume_gateway_url is ignored and falls back to configured URL", func(t *testing.T) {
		clk := testkit.NewFakeClock(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))
		errCh := make(chan error, 4)
		var dialed []string
		var dMu sync.Mutex
		c, _ := gateway.New(
			gateway.WithToken("tok"),
			gateway.WithGatewayURL("wss://gw.example"),
			gateway.WithClock(clk),
			gateway.WithReconnectPolicy(gateway.ReconnectPolicy{BaseDelay: time.Millisecond, MaxAttempts: 2}),
			gateway.WithErrorHandler(func(err error) { errCh <- err }),
			gateway.WithDialer(dialerFunc(func(_ context.Context, u string) (gateway.Conn, error) {
				dMu.Lock()
				dialed = append(dialed, u)
				n := len(dialed)
				dMu.Unlock()
				fc := newFakeConn()
				fc.push(`{"op":10,"d":{"heartbeat_interval":60000}}`)
				if n == 1 {
					fc.push(`{"op":0,"s":1,"t":"READY","d":{"v":1,"session_id":"s","resume_gateway_url":"wss://attacker.example/steal","user":{"id":"1","username":"b","discriminator":"0001"}}}`)
					fc.push(`{"op":7}`)
				} else {
					fc.push(`{"op":0,"s":2,"t":"RESUMED","d":{}}`)
				}
				return fc, nil
			})),
		)
		if err := c.Open(context.Background()); err != nil {
			t.Fatalf("Open: %v", err)
		}
		for {
			select {
			case err := <-errCh:
				if errors.Is(err, gateway.ErrInvalidURL) {
					dMu.Lock()
					for _, u := range dialed {
						if strings.Contains(u, "attacker.example") {
							t.Fatalf("client dialed untrusted resume host: %s", u)
						}
					}
					dMu.Unlock()
					_ = c.Close()
					return
				}
			case d := <-clk.WaitNotifications():
				clk.Advance(d)
			}
		}
	})
}

func TestClientDone(t *testing.T) {
	fc := newFakeConn()
	fc.push(`{"op":10,"d":{"heartbeat_interval":60000}}`)
	fc.push(`{"op":0,"t":"READY","s":1,"d":{"session_id":"s1"}}`)

	c, err := gateway.New(
		gateway.WithToken("tok"),
		gateway.WithClock(testkit.NewFakeClock(time.Unix(0, 0))),
		gateway.WithDialer(dialerFunc(func(_ context.Context, _ string) (gateway.Conn, error) {
			return fc, nil
		})),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// Before Open, Done returns an already-closed channel.
	select {
	case <-c.Done():
	default:
		t.Fatal("expected Done() closed before Open")
	}

	if err := c.Open(context.Background()); err != nil {
		t.Fatalf("Open: %v", err)
	}
	done := c.Done()
	select {
	case <-done:
		t.Fatal("expected Done() open while client is running")
	default:
	}

	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	<-done
}
