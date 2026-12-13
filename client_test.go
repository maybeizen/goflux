package goflux_test

import (
	"bytes"
	"context"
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

	"github.com/maybeizen/goflux"
	"github.com/maybeizen/goflux/events"
	"github.com/maybeizen/goflux/gateway"
	"github.com/maybeizen/goflux/internal/testkit"
	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

type stubConn struct {
	mu     sync.Mutex
	inCh   chan stubFrame
	outCh  chan []byte
	closed bool
}

type stubFrame struct {
	data []byte
	err  error
}

func newStubConn() *stubConn {
	return &stubConn{
		inCh:  make(chan stubFrame, 32),
		outCh: make(chan []byte, 32),
	}
}

func (s *stubConn) push(msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.inCh <- stubFrame{data: []byte(msg)}
	}
}

func (s *stubConn) pushErr(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.inCh <- stubFrame{err: err}
	}
}

func (s *stubConn) Read(ctx context.Context) (gateway.MessageType, []byte, error) {
	select {
	case <-ctx.Done():
		return 0, nil, ctx.Err()
	case f, ok := <-s.inCh:
		if !ok {
			return 0, nil, io.EOF
		}
		return gateway.MessageText, f.data, f.err
	}
}

func (s *stubConn) Write(_ context.Context, _ gateway.MessageType, data []byte) error {
	cp := make([]byte, len(data))
	copy(cp, data)
	select {
	case s.outCh <- cp:
	default:
	}
	return nil
}

func (s *stubConn) Close(_ gateway.CloseCode, _ string) error {
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		close(s.inCh)
	}
	s.mu.Unlock()
	return nil
}

type dialFn func(ctx context.Context, rawURL string) (gateway.Conn, error)

func (f dialFn) Dial(ctx context.Context, rawURL string) (gateway.Conn, error) {
	return f(ctx, rawURL)
}

func TestNewValidationAndOptions(t *testing.T) {
	// Empty / whitespace / control char tokens rejected.
	for _, tok := range []string{"", "   ", "bad\ntoken", "bad token"} {
		if _, err := goflux.New(tok); !errors.Is(err, goflux.ErrEmptyToken) {
			t.Fatalf("New(%q) = %v, want ErrEmptyToken", tok, err)
		}
	}

	// Bad APIBaseURL rejected in New.
	if _, err := goflux.New("tok", goflux.WithAPIBaseURL("http://insecure.example/api/v1")); err == nil {
		t.Fatal("expected error for insecure http:// APIBaseURL")
	}

	// Bad InstanceURL rejected in New without network I/O.
	if _, err := goflux.New("tok", goflux.WithInstanceURL("http://insecure.example")); err == nil {
		t.Fatal("expected error for insecure http:// InstanceURL")
	}

	// Valid self-hosted InstanceURL defers REST creation until Open.
	c, err := goflux.New("tok",
		nil,
		goflux.WithInstanceURL("https://chat.example.com"),
		goflux.WithShutdownTimeout(0),
	)
	if err != nil {
		t.Fatalf("New(InstanceURL) error = %v", err)
	}
	if c.REST() != nil || c.Gateway() != nil || c.IsReady() || c.BotUser() != nil || c.TerminalErr() != nil {
		t.Fatal("expected idle state before Open")
	}
	// Done() before Open is already closed.
	select {
	case <-c.Done():
	default:
		t.Fatal("expected Done() closed before Open")
	}
	// Close() before Open is a safe no-op.
	if err := c.Close(); err != nil {
		t.Fatalf("Close before Open = %v", err)
	}

	// Caller-owned RESTClient option.
	rc, err := rest.New(rest.Config{Token: "tok", APIBaseURL: "https://fluxer.com/api/v1"})
	if err != nil {
		t.Fatalf("rest.New: %v", err)
	}
	c2, err := goflux.New("tok",
		goflux.WithRESTClient(rc),
		goflux.WithRegistry(events.NewRegistry()),
		goflux.WithDispatcherConfig(events.DispatcherConfig{QueueSize: 16, Workers: 1}),
		goflux.WithCompression(false),
		goflux.WithIgnoredEvents([]string{"TYPING_START"}),
		goflux.WithIdentifyFlags(1),
		goflux.WithShard(0, 1),
		goflux.WithPresence(gateway.PresenceUpdateData{Status: "online"}),
		goflux.WithReconnectPolicy(gateway.ReconnectPolicy{BaseDelay: time.Millisecond, MaxDelay: time.Millisecond, MaxAttempts: 1}),
		goflux.WithShutdownTimeout(2*time.Second),
	)
	if err != nil {
		t.Fatalf("New(WithRESTClient) error = %v", err)
	}
	if c2.REST() != rc {
		t.Fatal("expected caller-owned REST client to be returned by REST()")
	}
}

func TestRESTConvenienceMethodsAndNotConfigured(t *testing.T) {
	// Self-hosted client before Open returns ErrRESTNotConfigured for all convenience methods.
	unopened, err := goflux.New("tok", goflux.WithInstanceURL("https://chat.example.com"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()
	checkErr := func(name string, err error) {
		t.Helper()
		if !errors.Is(err, goflux.ErrRESTNotConfigured) {
			t.Fatalf("%s = %v, want ErrRESTNotConfigured", name, err)
		}
	}
	_, err = unopened.CurrentUser(ctx)
	checkErr("CurrentUser", err)
	_, err = unopened.Channel(ctx, 1)
	checkErr("Channel", err)
	_, err = unopened.ChannelEdit(ctx, 1, model.ModifyChannelParams{})
	checkErr("ChannelEdit", err)
	checkErr("ChannelDelete", unopened.ChannelDelete(ctx, 1, model.DeleteChannelParams{}))
	_, err = unopened.ChannelMessage(ctx, 1, 2)
	checkErr("ChannelMessage", err)
	_, err = unopened.ChannelMessages(ctx, 1, model.ListMessagesParams{})
	checkErr("ChannelMessages", err)
	_, err = unopened.ChannelMessageSend(ctx, 1, "hi")
	checkErr("ChannelMessageSend", err)
	_, err = unopened.ChannelMessageSendComplex(ctx, 1, model.CreateMessageParams{Content: "hi"})
	checkErr("ChannelMessageSendComplex", err)
	_, err = unopened.ChannelMessageSendWithFiles(ctx, 1, model.CreateMessageParams{}, nil)
	checkErr("ChannelMessageSendWithFiles", err)
	_, err = unopened.ChannelMessageEdit(ctx, 1, 2, model.EditMessageParams{})
	checkErr("ChannelMessageEdit", err)
	checkErr("ChannelMessageDelete", unopened.ChannelMessageDelete(ctx, 1, 2))
	checkErr("ChannelMessagesBulkDelete", unopened.ChannelMessagesBulkDelete(ctx, 1, []model.Snowflake{2, 3}))
	checkErr("ChannelTyping", unopened.ChannelTyping(ctx, 1))
	thumbsUp := model.ReactionEmoji{Name: "👍"}
	checkErr("MessageReactionAdd", unopened.MessageReactionAdd(ctx, 1, 2, thumbsUp))
	checkErr("MessageReactionRemoveOwn", unopened.MessageReactionRemoveOwn(ctx, 1, 2, thumbsUp))
	checkErr("MessageReactionRemoveUser", unopened.MessageReactionRemoveUser(ctx, 1, 2, thumbsUp, 3))
	_, err = unopened.MessageReactions(ctx, 1, 2, thumbsUp, model.ListReactionUsersParams{})
	checkErr("MessageReactions", err)
	checkErr("MessageReactionsRemoveAll", unopened.MessageReactionsRemoveAll(ctx, 1, 2))
	checkErr("MessageReactionsRemoveEmoji", unopened.MessageReactionsRemoveEmoji(ctx, 1, 2, thumbsUp))

	// Now exercise every convenience method through a mock HTTP server.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/users/@me":
			_, _ = w.Write([]byte(`{"id":"100","username":"fluxbot","bot":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/1":
			_, _ = w.Write([]byte(`{"id":"1","type":0,"name":"general"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/channels/1":
			_, _ = w.Write([]byte(`{"id":"1","type":0,"name":"renamed"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/channels/1":
			_, _ = w.Write([]byte(`{"id":"1","type":0}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/1/messages/2":
			_, _ = w.Write([]byte(`{"id":"2","channel_id":"1","content":"hello"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/1/messages":
			_, _ = w.Write([]byte(`[{"id":"2","channel_id":"1","content":"hello"}]`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/1/messages":
			_, _ = w.Write([]byte(`{"id":"3","channel_id":"1","content":"sent"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/channels/1/messages/2":
			_, _ = w.Write([]byte(`{"id":"2","channel_id":"1","content":"edited"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/channels/1/messages/2":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/1/messages/bulk-delete":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/1/typing":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPut && strings.Contains(r.URL.Path, "/reactions/"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && strings.Contains(r.URL.Path, "/reactions"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && strings.Contains(r.URL.Path, "/reactions/"):
			_, _ = w.Write([]byte(`[{"id":"101","username":"alice"}]`))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := goflux.New("tok",
		goflux.WithAPIBaseURL(srv.URL+"/v1"),
		goflux.WithAllowInsecure(true),
		goflux.WithHTTPClient(srv.Client()),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if u, err := c.CurrentUser(ctx); err != nil || u.ID != 100 {
		t.Fatalf("CurrentUser: %v %+v", err, u)
	}
	if ch, err := c.Channel(ctx, 1); err != nil || ch.ID != 1 {
		t.Fatalf("Channel: %v %+v", err, ch)
	}
	if ch, err := c.ChannelEdit(ctx, 1, model.ModifyChannelParams{Name: model.Some("renamed")}); err != nil || ch.ID != 1 {
		t.Fatalf("ChannelEdit: %v %+v", err, ch)
	}
	if err := c.ChannelDelete(ctx, 1, model.DeleteChannelParams{}); err != nil {
		t.Fatalf("ChannelDelete: %v", err)
	}
	if m, err := c.ChannelMessage(ctx, 1, 2); err != nil || m.ID != 2 {
		t.Fatalf("ChannelMessage: %v %+v", err, m)
	}
	if ms, err := c.ChannelMessages(ctx, 1, model.ListMessagesParams{Limit: 10}); err != nil || len(ms) != 1 {
		t.Fatalf("ChannelMessages: %v %+v", err, ms)
	}
	if m, err := c.ChannelMessageSend(ctx, 1, "hi"); err != nil || m.ID != 3 {
		t.Fatalf("ChannelMessageSend: %v %+v", err, m)
	}
	if m, err := c.ChannelMessageSendWithFiles(ctx, 1, model.CreateMessageParams{Content: "file"}, []rest.File{
		{Name: "a.txt", ContentType: "text/plain", Reader: strings.NewReader("hello")},
	}); err != nil || m.ID != 3 {
		t.Fatalf("ChannelMessageSendWithFiles: %v %+v", err, m)
	}
	if m, err := c.ChannelMessageEdit(ctx, 1, 2, model.EditMessageParams{Content: model.NullableValue("edited")}); err != nil || m.ID != 2 {
		t.Fatalf("ChannelMessageEdit: %v %+v", err, m)
	}
	if err := c.ChannelMessageDelete(ctx, 1, 2); err != nil {
		t.Fatalf("ChannelMessageDelete: %v", err)
	}
	if err := c.ChannelMessagesBulkDelete(ctx, 1, []model.Snowflake{2, 3}); err != nil {
		t.Fatalf("ChannelMessagesBulkDelete: %v", err)
	}
	if err := c.ChannelTyping(ctx, 1); err != nil {
		t.Fatalf("ChannelTyping: %v", err)
	}
	if err := c.MessageReactionAdd(ctx, 1, 2, thumbsUp); err != nil {
		t.Fatalf("MessageReactionAdd: %v", err)
	}
	if err := c.MessageReactionRemoveOwn(ctx, 1, 2, thumbsUp); err != nil {
		t.Fatalf("MessageReactionRemoveOwn: %v", err)
	}
	if err := c.MessageReactionRemoveUser(ctx, 1, 2, thumbsUp, 101); err != nil {
		t.Fatalf("MessageReactionRemoveUser: %v", err)
	}
	if users, err := c.MessageReactions(ctx, 1, 2, thumbsUp, model.ListReactionUsersParams{}); err != nil || len(users) != 1 {
		t.Fatalf("MessageReactions: %v %+v", err, users)
	}
	if err := c.MessageReactionsRemoveAll(ctx, 1, 2); err != nil {
		t.Fatalf("MessageReactionsRemoveAll: %v", err)
	}
	if err := c.MessageReactionsRemoveEmoji(ctx, 1, 2, thumbsUp); err != nil {
		t.Fatalf("MessageReactionsRemoveEmoji: %v", err)
	}
}

func TestClientLifecycleDiscoveryEventsAndErrors(t *testing.T) {
	// Self-hosted discovery + GatewayBot + full event lifecycle (READY, MESSAGE_CREATE,
	// unknown event, malformed event, RESUMED, SessionInvalidated, TerminalError, ClientClosed).
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, nil))

	var srvURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/.well-known/fluxer":
			_, _ = w.Write([]byte(`{"endpoints":{"api_public":"` + srvURL + `/api","gateway":"ws://gateway.local"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	srvURL = srv.URL

	clk := testkit.NewFakeClock(time.Unix(1000, 0))
	conn1 := newStubConn()
	conn1.push(`{"op":10,"d":{"heartbeat_interval":60000}}`)
	conn1.push(`{"op":0,"t":"READY","s":1,"d":{"v":1,"user":{"id":"999","username":"fluxbot","bot":true},"session_id":"sess-1"}}`)

	conn2 := newStubConn()
	conn2.push(`{"op":10,"d":{"heartbeat_interval":60000}}`)
	conn2.push(`{"op":0,"t":"RESUMED","s":2,"d":{}}`)

	var dialCount atomic.Int32
	var asyncErrors []error
	var errMu sync.Mutex

	c, err := goflux.New("secret-bot-token",
		goflux.WithInstanceURL(srv.URL),
		goflux.WithAllowInsecure(true),
		goflux.WithHTTPClient(srv.Client()),
		goflux.WithClock(clk),
		goflux.WithLogger(logger),
		goflux.WithIgnoredEvents([]string{"TYPING_START"}),
		goflux.WithIdentifyFlags(0x1),
		goflux.WithShard(0, 1),
		goflux.WithPresence(gateway.PresenceUpdateData{Status: "online"}),
		goflux.WithReconnectPolicy(gateway.ReconnectPolicy{BaseDelay: time.Millisecond, MaxDelay: time.Millisecond}),
		goflux.WithErrorHandler(func(err error) {
			errMu.Lock()
			asyncErrors = append(asyncErrors, err)
			errMu.Unlock()
		}),
		goflux.WithDialer(dialFn(func(_ context.Context, _ string) (gateway.Conn, error) {
			switch dialCount.Add(1) {
			case 1:
				return conn1, nil
			default:
				return conn2, nil
			}
		})),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	readyCh := make(chan *events.Ready, 1)
	connectedCh := make(chan *events.Connected, 4)
	msgCh := make(chan *events.MessageCreate, 2)
	unknownCh := make(chan *events.RawEvent, 2)
	malformedRawCh := make(chan *events.RawEvent, 2)
	reconnCh := make(chan *events.Reconnecting, 2)
	invalidCh := make(chan *events.SessionInvalidated, 2)
	termCh := make(chan *events.TerminalError, 2)
	closedCh := make(chan *events.ClientClosed, 1)

	var onceReadyCount atomic.Int32
	goflux.AddHandlerOnce(c, func(_ *goflux.Client, _ *events.Ready) {
		onceReadyCount.Add(1)
	})
	_, _ = c.AddHandler(func(_ *goflux.Client, e *events.Ready) { readyCh <- e })
	_, _ = c.AddHandler(func(_ context.Context, _ *goflux.Client, e *events.Connected) { connectedCh <- e })
	goflux.AddHandler(c, func(_ *goflux.Client, e *events.MessageCreate) { msgCh <- e })
	_, _ = c.AddHandler(func(_ *goflux.Client, e *events.RawEvent) {
		if e.Unknown {
			unknownCh <- e
		}
		if e.Type == "MESSAGE_DELETE" {
			malformedRawCh <- e
		}
	})
	_, _ = c.AddHandler(func(_ *goflux.Client, e *events.Reconnecting) { reconnCh <- e })
	_, _ = c.AddHandler(func(_ *goflux.Client, e *events.SessionInvalidated) { invalidCh <- e })
	_, _ = c.AddHandler(func(_ *goflux.Client, e *events.TerminalError) { termCh <- e })
	_, _ = c.AddHandler(func(_ *goflux.Client, e *events.ClientClosed) { closedCh <- e })

	if err := c.Open(context.Background()); err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := c.Open(context.Background()); !errors.Is(err, goflux.ErrAlreadyOpen) {
		t.Fatalf("second Open = %v, want ErrAlreadyOpen", err)
	}

	rEv := <-readyCh
	if rEv.User.ID != 999 || !c.IsReady() || c.BotUser() == nil || c.BotUser().Username != "fluxbot" || c.Gateway() == nil {
		t.Fatalf("unexpected ready state: ready=%v user=%+v", c.IsReady(), c.BotUser())
	}
	connEv := <-connectedCh
	if connEv.Resumed || !connEv.IsLocal() {
		t.Fatalf("unexpected initial Connected: %+v", connEv)
	}

	// Deliver typed event, unknown event, and malformed event on conn1.
	conn1.push(`{"op":0,"t":"MESSAGE_CREATE","s":2,"d":{"id":"10","channel_id":"20","content":"hi"}}`)
	conn1.push(`{"op":0,"t":"BRAND_NEW_EVENT","s":3,"d":{"k":"v"}}`)
	conn1.push(`{"op":0,"t":"MESSAGE_DELETE","s":4,"d":{"id":true}}`)

	if m := <-msgCh; m.Content != "hi" {
		t.Fatalf("unexpected message: %+v", m)
	}
	if u := <-unknownCh; u.Type != "BRAND_NEW_EVENT" || !u.Unknown {
		t.Fatalf("unexpected unknown raw event: %+v", u)
	}
	if mr := <-malformedRawCh; mr.Type != "MESSAGE_DELETE" {
		t.Fatalf("expected raw event for malformed payload: %+v", mr)
	}

	// Trigger SessionInvalidated (close code 4007 invalid seq -> ActionReidentify) and reconnect -> RESUMED.
	conn1.pushErr(&gateway.CloseError{Code: gateway.CloseInvalidSequence, Reason: "bad seq"})
	<-invalidCh
	<-reconnCh

	var resumedConn *events.Connected
	for resumedConn == nil {
		select {
		case resumedConn = <-connectedCh:
		case d := <-clk.WaitNotifications():
			if d <= time.Second {
				clk.Advance(d)
			}
		}
	}
	if !resumedConn.Resumed {
		t.Fatalf("expected Resumed=true on reconnect, got %+v", resumedConn)
	}

	// Trigger fatal error (4004 auth failed) -> TerminalError and Done() closes.
	conn2.pushErr(&gateway.CloseError{Code: gateway.CloseAuthenticationFailed, Reason: "secret-bot-token revoked"})
	tEv := <-termCh
	if tEv.Err == nil {
		t.Fatal("expected non-nil TerminalError.Err")
	}
	<-c.Done()
	if c.TerminalErr() == nil || c.IsReady() {
		t.Fatalf("expected TerminalErr set and IsReady=false")
	}

	if err := c.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	<-closedCh
	if got := onceReadyCount.Load(); got != 1 {
		t.Fatalf("AddHandlerOnce(Ready) fired %d times, want 1", got)
	}

	// Re-opening a closed client returns events.ErrDispatcherClosed.
	if err := c.Open(context.Background()); !errors.Is(err, events.ErrDispatcherClosed) {
		t.Fatalf("Open after Close = %v, want ErrDispatcherClosed", err)
	}

	// Verify bot token is never leaked in logs.
	if strings.Contains(logBuf.String(), "secret-bot-token") {
		t.Fatalf("bot token leaked in logs: %s", logBuf.String())
	}
}

func TestClientOpenErrorPathsAndBackpressureDrop(t *testing.T) {
	ctx := context.Background()

	// 1. Discovery failure during Open.
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer failSrv.Close()

	c1, err := goflux.New("tok",
		goflux.WithInstanceURL(failSrv.URL),
		goflux.WithAllowInsecure(true),
		goflux.WithHTTPClient(failSrv.Client()),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := c1.Open(ctx); err == nil {
		t.Fatal("expected discovery failure on Open")
	}

	// 2. GatewayBot failure during Open (when GatewayURL not set).
	c2, err := goflux.New("tok",
		goflux.WithAPIBaseURL(failSrv.URL+"/v1"),
		goflux.WithAllowInsecure(true),
		goflux.WithHTTPClient(failSrv.Client()),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := c2.Open(ctx); err == nil {
		t.Fatal("expected GatewayBot failure on Open")
	}

	// 3. Invalid GatewayURL returned by GatewayBot fails gateway.New.
	badGWSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"url":"http://not-websocket"}`))
	}))
	defer badGWSrv.Close()

	c3, err := goflux.New("tok",
		goflux.WithAPIBaseURL(badGWSrv.URL+"/v1"),
		goflux.WithAllowInsecure(true),
		goflux.WithHTTPClient(badGWSrv.Client()),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := c3.Open(ctx); err == nil {
		t.Fatal("expected gateway.New failure for invalid Gateway URL")
	}

	// 4. gateway.Open failure (e.g. fatal auth failure during initial handshake).
	fcFail := newStubConn()
	fcFail.pushErr(&gateway.CloseError{Code: gateway.CloseAuthenticationFailed, Reason: "bad token"})
	c4, err := goflux.New("tok",
		goflux.WithGatewayURL("wss://gateway.fluxer.com"),
		goflux.WithDialer(dialFn(func(_ context.Context, _ string) (gateway.Conn, error) {
			return fcFail, nil
		})),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := c4.Open(ctx); err == nil {
		t.Fatal("expected gateway.Open failure")
	}

	// 5. Dispatcher queue full error reported via ErrorHandler under BackpressureDropNewest.
	errCh := make(chan error, 8)
	entered := make(chan struct{})
	release := make(chan struct{})
	fcDrop := newStubConn()
	fcDrop.push(`{"op":10,"d":{"heartbeat_interval":60000}}`)
	fcDrop.push(`{"op":0,"t":"READY","s":1,"d":{"v":1,"user":{"id":"1","username":"b"},"session_id":"s"}}`)

	c5, err := goflux.New("tok",
		goflux.WithGatewayURL("wss://gateway.fluxer.com"),
		goflux.WithClock(testkit.NewFakeClock(time.Unix(0, 0))),
		goflux.WithDispatcherConfig(events.DispatcherConfig{
			QueueSize:    1,
			Workers:      1,
			Backpressure: events.BackpressureDropNewest,
		}),
		goflux.WithErrorHandler(func(err error) {
			select {
			case errCh <- err:
			default:
			}
		}),
		goflux.WithDialer(dialFn(func(_ context.Context, _ string) (gateway.Conn, error) {
			return fcDrop, nil
		})),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var once sync.Once
	goflux.AddHandler(c5, func(_ *goflux.Client, _ *events.Ready) {
		once.Do(func() { close(entered) })
		<-release
	})
	if err := c5.Open(ctx); err != nil {
		t.Fatalf("Open: %v", err)
	}
	<-entered
	for range 5 {
		fcDrop.push(`{"op":0,"t":"MESSAGE_CREATE","s":2,"d":{"id":"1","channel_id":"2","content":"x"}}`)
	}
	gotQueueFull := false
	for !gotQueueFull {
		if errors.Is(<-errCh, events.ErrQueueFull) {
			gotQueueFull = true
		}
	}
	close(release)
	_ = c5.Close()
}

func TestClientPeerReviewRegressionFixes(t *testing.T) {
	// 1. In-session non-disconnect Gateway error keeps IsReady() == true and
	// does not emit Disconnected or Reconnecting.
	fc := newStubConn()
	fc.push(`{"op":10,"d":{"heartbeat_interval":60000}}`)
	fc.push(`{"op":0,"t":"READY","s":1,"d":{"v":1,"user":{"id":"1","username":"b"},"session_id":"s"}}`)

	errCh := make(chan error, 4)
	var discCount atomic.Int32
	c1, err := goflux.New("tok",
		goflux.WithGatewayURL("wss://gateway.fluxer.com"),
		goflux.WithClock(testkit.NewFakeClock(time.Unix(0, 0))),
		goflux.WithErrorHandler(func(err error) {
			select {
			case errCh <- err:
			default:
			}
		}),
		goflux.WithDialer(dialFn(func(_ context.Context, _ string) (gateway.Conn, error) {
			return fc, nil
		})),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	goflux.AddHandler(c1, func(_ *goflux.Client, _ *events.Disconnected) {
		discCount.Add(1)
	})
	if err := c1.Open(context.Background()); err != nil {
		t.Fatalf("Open: %v", err)
	}
	// Send malformed envelope (non-disconnect in-session error).
	fc.push(`{not-json`)
	if gotErr := <-errCh; gotErr == nil {
		t.Fatal("expected non-nil malformed envelope error")
	}
	if !c1.IsReady() {
		t.Fatal("expected IsReady() to remain true after non-disconnect in-session error")
	}
	if discCount.Load() != 0 {
		t.Fatalf("unexpected Disconnected event count = %d", discCount.Load())
	}
	_ = c1.Close()

	// 2. Concurrent Close while Open is blocked in GatewayBot returns context.Canceled cleanly.
	gwBotEntered := make(chan struct{})
	gwBotRelease := make(chan struct{})
	slowSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(gwBotEntered)
		<-gwBotRelease
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"url":"wss://gateway.fluxer.com","shards":1}`))
	}))
	defer slowSrv.Close()

	c2, err := goflux.New("tok",
		goflux.WithAPIBaseURL(slowSrv.URL+"/v1"),
		goflux.WithAllowInsecure(true),
		goflux.WithHTTPClient(slowSrv.Client()),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	openErrCh := make(chan error, 1)
	go func() {
		openErrCh <- c2.Open(context.Background())
	}()
	<-gwBotEntered
	if err := c2.Close(); err != nil {
		t.Fatalf("concurrent Close: %v", err)
	}
	close(gwBotRelease)
	if err := <-openErrCh; !errors.Is(err, context.Canceled) {
		t.Fatalf("Open interrupted by Close = %v, want context.Canceled", err)
	}
}
