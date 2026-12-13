package rest_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func TestThreadsAndForumEndpoints(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/10/messages/20/threads":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"30","type":11,"name":"Discussion"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/999/messages/20/threads":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/10/threads":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"31","type":11,"name":"Standalone"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/999/threads":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/threads/active":
			_, _ = w.Write([]byte(`{"threads":[{"id":"30","type":11}],"members":[]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/999/threads/active":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodGet && (r.URL.Path == "/v1/channels/10/threads/archived/public" ||
			r.URL.Path == "/v1/channels/10/threads/archived/private" ||
			r.URL.Path == "/v1/channels/10/users/@me/threads/archived/private"):
			_, _ = w.Write([]byte(`{"threads":[{"id":"30","type":11}],"members":[],"has_more":false}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/999/threads/archived/public":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/10/threads/search":
			_, _ = w.Write([]byte(`{"threads":[{"id":"30","type":11}],"total_results":1,"has_more":false}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/999/threads/search":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/30/thread-members":
			_, _ = w.Write([]byte(`[{"id":"30","user_id":"200","flags":0}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/999/thread-members":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/30/thread-members/200":
			_, _ = w.Write([]byte(`{"id":"30","user_id":"200","flags":0}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/30/thread-members/999":
			w.WriteHeader(http.StatusNotFound)
		case (r.Method == http.MethodPut || r.Method == http.MethodDelete) &&
			(r.URL.Path == "/v1/channels/30/thread-members/@me" || r.URL.Path == "/v1/channels/30/thread-members/200"):
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/10/tags":
			_, _ = w.Write([]byte(`{"id":"10","type":15,"name":"forum"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/999/tags":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodPut && r.URL.Path == "/v1/channels/10/tags/40":
			_, _ = w.Write([]byte(`{"id":"10","type":15,"name":"forum"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v1/channels/10/tags/999":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/channels/10/tags/40":
			_, _ = w.Write([]byte(`{"id":"10","type":15,"name":"forum"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/channels/10/tags/999":
			w.WriteHeader(http.StatusNotFound)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := newAdminTestClient(t, srv)
	ctx := context.Background()

	if _, err := c.ThreadStartFromMessage(ctx, 0, 20, model.StartThreadFromMessageParams{Name: "x"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ThreadStartFromMessage(0) = %v", err)
	}
	if _, err := c.ThreadStartFromMessage(ctx, 10, 20, model.StartThreadFromMessageParams{}); err == nil {
		t.Fatal("expected error for empty thread name")
	}
	if _, err := c.ThreadStartFromMessage(ctx, 999, 20, model.StartThreadFromMessageParams{Name: "x"}); err == nil {
		t.Fatal("expected error for 403 ThreadStartFromMessage")
	}
	if th, err := c.ThreadStartFromMessage(ctx, 10, 20, model.StartThreadFromMessageParams{Name: "Discussion"}); err != nil || th.ID != 30 {
		t.Fatalf("ThreadStartFromMessage = %+v, %v", th, err)
	}

	if _, err := c.ThreadStart(ctx, 0, model.StartThreadParams{Name: "x"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ThreadStart(0) = %v", err)
	}
	if _, err := c.ThreadStart(ctx, 10, model.StartThreadParams{}); err == nil {
		t.Fatal("expected error for empty ThreadStart name")
	}
	if _, err := c.ThreadStart(ctx, 999, model.StartThreadParams{Name: "x"}); err == nil {
		t.Fatal("expected error for 403 ThreadStart")
	}
	if th, err := c.ThreadStart(ctx, 10, model.StartThreadParams{Name: "Standalone", Type: 11}); err != nil || th.ID != 31 {
		t.Fatalf("ThreadStart = %+v, %v", th, err)
	}

	if _, err := c.GuildThreadsActive(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildThreadsActive(0) = %v", err)
	}
	if _, err := c.GuildThreadsActive(ctx, 999); err == nil {
		t.Fatal("expected error for 403 GuildThreadsActive")
	}
	if at, err := c.GuildThreadsActive(ctx, 100); err != nil || len(at.Threads) != 1 {
		t.Fatalf("GuildThreadsActive = %+v, %v", at, err)
	}

	if _, err := c.ChannelThreadsArchivedPublic(ctx, 0, model.ListArchivedThreadsParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ArchivedPublic(0) = %v", err)
	}
	if _, err := c.ChannelThreadsArchivedPublic(ctx, 10, model.ListArchivedThreadsParams{Limit: 101}); err == nil {
		t.Fatal("expected error for limit > 100")
	}
	if _, err := c.ChannelThreadsArchivedPublic(ctx, 999, model.ListArchivedThreadsParams{}); err == nil {
		t.Fatal("expected error for 403 ArchivedPublic")
	}
	if ar, err := c.ChannelThreadsArchivedPublic(ctx, 10, model.ListArchivedThreadsParams{Before: "2026-12-12T00:00:00Z", Limit: 10}); err != nil || len(ar.Threads) != 1 {
		t.Fatalf("ArchivedPublic = %+v, %v", ar, err)
	}
	if _, err := c.ChannelThreadsArchivedPrivate(ctx, 10, model.ListArchivedThreadsParams{}); err != nil {
		t.Fatalf("ArchivedPrivate = %v", err)
	}
	if _, err := c.ChannelThreadsArchivedPrivateJoined(ctx, 10, model.ListArchivedThreadsParams{}); err != nil {
		t.Fatalf("ArchivedPrivateJoined = %v", err)
	}

	if _, err := c.ChannelThreadsSearch(ctx, 0, model.SearchThreadsParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Search(0) = %v", err)
	}
	if _, err := c.ChannelThreadsSearch(ctx, 999, model.SearchThreadsParams{}); err == nil {
		t.Fatal("expected error for 403 Search")
	}
	if sr, err := c.ChannelThreadsSearch(ctx, 10, model.SearchThreadsParams{
		Name:      "bug",
		Archived:  model.Some(false),
		SortBy:    "last_message_time",
		SortOrder: "desc",
		Limit:     10,
		Offset:    1,
		Tags:      []model.Snowflake{40},
	}); err != nil || sr.TotalResults != 1 {
		t.Fatalf("Search = %+v, %v", sr, err)
	}

	if _, err := c.ThreadMembers(ctx, 0, model.ListThreadMembersParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ThreadMembers(0) = %v", err)
	}
	if _, err := c.ThreadMembers(ctx, 999, model.ListThreadMembersParams{}); err == nil {
		t.Fatal("expected error for 403 ThreadMembers")
	}
	if ms, err := c.ThreadMembers(ctx, 30, model.ListThreadMembersParams{WithMember: true, After: 1, Limit: 10}); err != nil || len(ms) != 1 {
		t.Fatalf("ThreadMembers = %+v, %v", ms, err)
	}
	if _, err := c.ThreadMember(ctx, 0, 200, false); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ThreadMember(0) = %v", err)
	}
	if _, err := c.ThreadMember(ctx, 30, 999, false); err == nil {
		t.Fatal("expected error for 404 ThreadMember")
	}
	if tm, err := c.ThreadMember(ctx, 30, 200, true); err != nil || tm.UserID != 200 {
		t.Fatalf("ThreadMember = %+v, %v", tm, err)
	}

	if err := c.ThreadJoin(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ThreadJoin(0) = %v", err)
	}
	if err := c.ThreadJoin(ctx, 30); err != nil {
		t.Fatalf("ThreadJoin = %v", err)
	}
	if err := c.ThreadLeave(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ThreadLeave(0) = %v", err)
	}
	if err := c.ThreadLeave(ctx, 30); err != nil {
		t.Fatalf("ThreadLeave = %v", err)
	}
	if err := c.ThreadMemberAdd(ctx, 0, 200); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ThreadMemberAdd(0) = %v", err)
	}
	if err := c.ThreadMemberAdd(ctx, 30, 200); err != nil {
		t.Fatalf("ThreadMemberAdd = %v", err)
	}
	if err := c.ThreadMemberRemove(ctx, 0, 200); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ThreadMemberRemove(0) = %v", err)
	}
	if err := c.ThreadMemberRemove(ctx, 30, 200); err != nil {
		t.Fatalf("ThreadMemberRemove = %v", err)
	}

	// Forum tags
	if _, err := c.ForumTagCreate(ctx, 0, model.ForumTagParams{Name: "bug"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ForumTagCreate(0) = %v", err)
	}
	if _, err := c.ForumTagCreate(ctx, 10, model.ForumTagParams{}); err == nil {
		t.Fatal("expected error for empty tag name")
	}
	if _, err := c.ForumTagCreate(ctx, 999, model.ForumTagParams{Name: "bug"}); err == nil {
		t.Fatal("expected error for 403 ForumTagCreate")
	}
	if ch, err := c.ForumTagCreate(ctx, 10, model.ForumTagParams{Name: "bug"}); err != nil || ch.ID != 10 {
		t.Fatalf("ForumTagCreate = %+v, %v", ch, err)
	}
	if _, err := c.ForumTagEdit(ctx, 0, 40, model.ForumTagParams{Name: "bug"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ForumTagEdit(0) = %v", err)
	}
	if _, err := c.ForumTagEdit(ctx, 10, 40, model.ForumTagParams{}); err == nil {
		t.Fatal("expected error for empty tag edit name")
	}
	if _, err := c.ForumTagEdit(ctx, 10, 999, model.ForumTagParams{Name: "bug"}); err == nil {
		t.Fatal("expected error for 404 ForumTagEdit")
	}
	if ch, err := c.ForumTagEdit(ctx, 10, 40, model.ForumTagParams{Name: "fixed"}); err != nil || ch.ID != 10 {
		t.Fatalf("ForumTagEdit = %+v, %v", ch, err)
	}
	if _, err := c.ForumTagDelete(ctx, 0, 40); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ForumTagDelete(0) = %v", err)
	}
	if _, err := c.ForumTagDelete(ctx, 10, 999); err == nil {
		t.Fatal("expected error for 404 ForumTagDelete")
	}
	if ch, err := c.ForumTagDelete(ctx, 10, 40); err != nil || ch.ID != 10 {
		t.Fatalf("ForumTagDelete = %+v, %v", ch, err)
	}
}
