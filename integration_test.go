package goflux_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/maybeizen/goflux"
	"github.com/maybeizen/goflux/events"
	"github.com/maybeizen/goflux/gateway"
	"github.com/maybeizen/goflux/internal/testkit"
)

func TestEndToEndPingPongBot(t *testing.T) {
	const token = "e2e-bot-token"

	replyReceived := make(chan string, 1)
	var srvURL string

	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/fluxer", func(w http.ResponseWriter, _ *http.Request) {
		wsURL := "ws" + strings.TrimPrefix(srvURL, "http") + "/gateway"
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"endpoints":{"api_public":"` + srvURL + `/api","gateway":"` + wsURL + `"}}`))
	})
	mux.HandleFunc("/api/v1/channels/300/messages", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bot "+token {
			t.Errorf("Authorization = %q, want %q", got, "Bot "+token)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var body struct {
			Content string `json:"content"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode message body: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"500","channel_id":"300","content":"` + body.Content + `"}`))
		replyReceived <- body.Content
	})
	mux.HandleFunc("/gateway", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()
		ctx := r.Context()

		// 1. Send Hello.
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"op":10,"d":{"heartbeat_interval":60000}}`))

		// 2. Read Identify.
		_, raw, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var ident struct {
			Op int `json:"op"`
			D  struct {
				Token string `json:"token"`
			} `json:"d"`
		}
		if err := json.Unmarshal(raw, &ident); err != nil || ident.Op != 2 || ident.D.Token != token {
			t.Errorf("unexpected identify frame: %s", string(raw))
			return
		}

		// 3. Send READY and MESSAGE_CREATE ("!ping").
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"op":0,"t":"READY","s":1,"d":{"v":1,"user":{"id":"100","username":"pingbot","bot":true},"session_id":"e2e-sess"}}`))
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"op":0,"t":"MESSAGE_CREATE","s":2,"d":{"id":"400","channel_id":"300","content":"!ping","author":{"id":"200","username":"alice"}}}`))

		// Keep socket open until client closes.
		for {
			if _, _, err := conn.Read(ctx); err != nil {
				return
			}
		}
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	srvURL = srv.URL

	client, err := goflux.New(token,
		goflux.WithInstanceURL(srv.URL),
		goflux.WithAllowInsecure(true),
		goflux.WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("goflux.New: %v", err)
	}

	if _, err := client.AddHandler(func(ctx context.Context, c *goflux.Client, e *events.MessageCreate) {
		if e.Content == "!ping" {
			if _, err := c.ChannelMessageSend(ctx, e.ChannelID, "Pong!"); err != nil {
				t.Errorf("ChannelMessageSend: %v", err)
			}
		}
	}); err != nil {
		t.Fatalf("AddHandler: %v", err)
	}

	if err := client.Open(context.Background()); err != nil {
		t.Fatalf("Open: %v", err)
	}

	gotReply := <-replyReceived
	if gotReply != "Pong!" {
		t.Fatalf("reply = %q, want %q", gotReply, "Pong!")
	}
	if !client.IsReady() || client.BotUser() == nil || client.BotUser().Username != "pingbot" {
		t.Fatalf("unexpected client ready state: ready=%v user=%+v", client.IsReady(), client.BotUser())
	}

	if err := client.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestEndToEndReconnectPreservesHandlers(t *testing.T) {
	const token = "e2e-reconnect-token"

	replies := make(chan string, 4)
	reconnectTrigger := make(chan struct{})
	var connNum atomic.Int32
	var srvURL string

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/gateway/bot", func(w http.ResponseWriter, _ *http.Request) {
		wsURL := "ws" + strings.TrimPrefix(srvURL, "http") + "/gateway"
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"url":"` + wsURL + `","shards":1}`))
	})
	mux.HandleFunc("/api/v1/channels/300/messages", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Content string `json:"content"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"501","channel_id":"300","content":"` + body.Content + `"}`))
		replies <- body.Content
	})
	mux.HandleFunc("/gateway", func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()
		ctx := r.Context()

		n := connNum.Add(1)
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"op":10,"d":{"heartbeat_interval":60000}}`))
		_, raw, err := conn.Read(ctx)
		if err != nil {
			return
		}

		if n == 1 {
			_ = conn.Write(ctx, websocket.MessageText, []byte(`{"op":0,"t":"READY","s":1,"d":{"v":1,"user":{"id":"100","username":"pingbot","bot":true},"session_id":"sess-reconn"}}`))
			_ = conn.Write(ctx, websocket.MessageText, []byte(`{"op":0,"t":"MESSAGE_CREATE","s":2,"d":{"id":"401","channel_id":"300","content":"!ping"}}`))
			<-reconnectTrigger
			_ = conn.Write(ctx, websocket.MessageText, []byte(`{"op":7,"d":null}`))
			return
		}

		// Second connection must send op:6 RESUME.
		var resume struct {
			Op int `json:"op"`
			D  struct {
				SessionID string `json:"session_id"`
				Seq       int64  `json:"seq"`
			} `json:"d"`
		}
		if err := json.Unmarshal(raw, &resume); err != nil || resume.Op != 6 || resume.D.SessionID != "sess-reconn" {
			t.Errorf("expected RESUME on second connection, got: %s", string(raw))
			return
		}
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"op":0,"t":"RESUMED","s":3,"d":{}}`))
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"op":0,"t":"MESSAGE_CREATE","s":4,"d":{"id":"402","channel_id":"300","content":"!ping"}}`))

		for {
			if _, _, err := conn.Read(ctx); err != nil {
				return
			}
		}
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	srvURL = srv.URL

	clk := testkit.NewFakeClock(time.Unix(1000, 0))
	var handlerCalls atomic.Int32

	client, err := goflux.New(token,
		goflux.WithAPIBaseURL(srv.URL+"/api/v1"),
		goflux.WithAllowInsecure(true),
		goflux.WithHTTPClient(srv.Client()),
		goflux.WithClock(clk),
		goflux.WithReconnectPolicy(gateway.ReconnectPolicy{BaseDelay: time.Millisecond, MaxDelay: time.Millisecond}),
	)
	if err != nil {
		t.Fatalf("goflux.New: %v", err)
	}

	if _, err := client.AddHandler(func(ctx context.Context, c *goflux.Client, e *events.MessageCreate) {
		if e.Content == "!ping" {
			handlerCalls.Add(1)
			_, _ = c.ChannelMessageSend(ctx, e.ChannelID, "Pong!")
		}
	}); err != nil {
		t.Fatalf("AddHandler: %v", err)
	}

	if err := client.Open(context.Background()); err != nil {
		t.Fatalf("Open: %v", err)
	}

	if got := <-replies; got != "Pong!" {
		t.Fatalf("first reply = %q, want Pong!", got)
	}

	// Trigger server-requested reconnect and advance fake clock only for the
	// short reconnect backoff (not the 60s heartbeat timer).
	close(reconnectTrigger)
	var secondReply string
	for secondReply == "" {
		select {
		case secondReply = <-replies:
		case d := <-clk.WaitNotifications():
			if d <= time.Second {
				clk.Advance(d)
			}
		}
	}
	if secondReply != "Pong!" {
		t.Fatalf("second reply = %q, want Pong!", secondReply)
	}
	if got := handlerCalls.Load(); got != 2 {
		t.Fatalf("handlerCalls = %d, want 2 (no duplicate subscriptions)", got)
	}

	if err := client.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}
