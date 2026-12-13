package rest

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maybeizen/goflux/model"
)

func TestReactionEndpointsAndEmojiEncoding(t *testing.T) {
	var lastEscapedPath string
	var lastQuery string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastEscapedPath = r.URL.EscapedPath()
		lastQuery = r.URL.RawQuery

		switch {
		case r.Method == http.MethodPut && strings.HasSuffix(r.URL.EscapedPath(), "/@me"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && strings.HasSuffix(r.URL.EscapedPath(), "/@me"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && strings.HasSuffix(r.URL.EscapedPath(), "/777"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && strings.Contains(r.URL.EscapedPath(), "/v1/channels/200/messages/555/reactions/"):
			_, _ = w.Write([]byte(`[{"id":"777","username":"alice","discriminator":"0001","global_name":null,"avatar":null,"flags":0}]`))
		case r.Method == http.MethodDelete && r.URL.EscapedPath() == "/v1/channels/200/messages/555/reactions":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.EscapedPath(), "/v1/channels/200/messages/555/reactions/"):
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NOT_FOUND"}`))
		}
	}))
	defer srv.Close()

	c, err := New(Config{
		Token:             "tok",
		APIBaseURL:        srv.URL,
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	chID := model.Snowflake(200)
	msgID := model.Snowflake(555)
	userID := model.Snowflake(777)
	emojiID := model.Snowflake(99999)
	unicodeEmoji := model.ReactionEmoji{Name: "👍"}
	customEmoji := model.ReactionEmoji{ID: &emojiID, Name: "party"}
	badEmoji := model.ReactionEmoji{Name: "../bad"}

	// Add reaction (Unicode percent-encoded).
	if err := c.MessageReactionAdd(context.Background(), 0, msgID, unicodeEmoji); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("Add(0) = %v", err)
	}
	if err := c.MessageReactionAdd(context.Background(), chID, msgID, badEmoji); !errors.Is(err, model.ErrInvalidEmoji) {
		t.Fatalf("Add(bad emoji) = %v", err)
	}
	if err := c.MessageReactionAdd(context.Background(), chID, msgID, unicodeEmoji); err != nil {
		t.Fatalf("Add(unicode) = %v", err)
	}
	if lastEscapedPath != "/v1/channels/200/messages/555/reactions/%F0%9F%91%8D/@me" {
		t.Fatalf("Add(unicode) escaped path = %q", lastEscapedPath)
	}

	// Remove own reaction (custom emoji name:id).
	if err := c.MessageReactionRemoveOwn(context.Background(), 0, msgID, customEmoji); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("RemoveOwn(0) = %v", err)
	}
	if err := c.MessageReactionRemoveOwn(context.Background(), chID, msgID, badEmoji); !errors.Is(err, model.ErrInvalidEmoji) {
		t.Fatalf("RemoveOwn(bad emoji) = %v", err)
	}
	if err := c.MessageReactionRemoveOwn(context.Background(), chID, msgID, customEmoji); err != nil {
		t.Fatalf("RemoveOwn(custom) = %v", err)
	}
	if lastEscapedPath != "/v1/channels/200/messages/555/reactions/party:99999/@me" {
		t.Fatalf("RemoveOwn(custom) escaped path = %q", lastEscapedPath)
	}

	// Remove another user's reaction.
	if err := c.MessageReactionRemoveUser(context.Background(), chID, msgID, unicodeEmoji, 0); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("RemoveUser(0) = %v", err)
	}
	if err := c.MessageReactionRemoveUser(context.Background(), chID, msgID, badEmoji, userID); !errors.Is(err, model.ErrInvalidEmoji) {
		t.Fatalf("RemoveUser(bad emoji) = %v", err)
	}
	if err := c.MessageReactionRemoveUser(context.Background(), chID, msgID, unicodeEmoji, userID); err != nil {
		t.Fatalf("RemoveUser = %v", err)
	}
	if lastEscapedPath != "/v1/channels/200/messages/555/reactions/%F0%9F%91%8D/777" {
		t.Fatalf("RemoveUser escaped path = %q", lastEscapedPath)
	}

	// List reaction users with pagination.
	if _, err := c.MessageReactions(context.Background(), 0, msgID, unicodeEmoji, model.ListReactionUsersParams{}); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("List(0) = %v", err)
	}
	if _, err := c.MessageReactions(context.Background(), chID, msgID, badEmoji, model.ListReactionUsersParams{}); !errors.Is(err, model.ErrInvalidEmoji) {
		t.Fatalf("List(bad emoji) = %v", err)
	}
	if _, err := c.MessageReactions(context.Background(), model.Snowflake(999), msgID, unicodeEmoji, model.ListReactionUsersParams{}); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("List(404) = %v", err)
	}
	users, err := c.MessageReactions(context.Background(), chID, msgID, customEmoji, model.ListReactionUsersParams{
		Limit: 50,
		After: 100,
	})
	if err != nil || len(users) != 1 || users[0].Username != "alice" {
		t.Fatalf("List = %+v, %v", users, err)
	}
	if !strings.Contains(lastQuery, "limit=50") || !strings.Contains(lastQuery, "after=100") {
		t.Fatalf("List query = %q", lastQuery)
	}

	// Remove all reactions.
	if err := c.MessageReactionsRemoveAll(context.Background(), 0, msgID); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("RemoveAll(0) = %v", err)
	}
	if err := c.MessageReactionsRemoveAll(context.Background(), chID, msgID); err != nil {
		t.Fatalf("RemoveAll = %v", err)
	}

	// Remove all reactions for one emoji.
	if err := c.MessageReactionsRemoveEmoji(context.Background(), 0, msgID, unicodeEmoji); !errors.Is(err, ErrInvalidID) {
		t.Fatalf("RemoveEmoji(0) = %v", err)
	}
	if err := c.MessageReactionsRemoveEmoji(context.Background(), chID, msgID, badEmoji); !errors.Is(err, model.ErrInvalidEmoji) {
		t.Fatalf("RemoveEmoji(bad emoji) = %v", err)
	}
	if err := c.MessageReactionsRemoveEmoji(context.Background(), chID, msgID, unicodeEmoji); err != nil {
		t.Fatalf("RemoveEmoji = %v", err)
	}
}

func FuzzEncodeEmojiSegment(f *testing.F) {
	f.Add("👍")
	f.Add("👨‍👩‍👧‍👦")
	f.Add("party")
	f.Add(".")
	f.Add("..")
	f.Add("../etc/passwd")
	f.Add("a?b=1#c")

	f.Fuzz(func(t *testing.T, name string) {
		seg, err := encodeEmojiSegment(model.ReactionEmoji{Name: name})
		if err != nil {
			return
		}
		if seg == "" || seg == "." || seg == ".." || strings.ContainsAny(seg, "/\\?#") {
			t.Fatalf("encodeEmojiSegment(%q) produced unsafe path segment %q", name, seg)
		}
	})
}
