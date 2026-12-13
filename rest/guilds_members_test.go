package rest_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func newAdminTestClient(t *testing.T, srv *httptest.Server) *rest.Client {
	t.Helper()
	c, err := rest.New(rest.Config{
		Token:             "test-bot-token",
		APIBaseURL:        srv.URL + "/v1",
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		t.Fatalf("rest.New: %v", err)
	}
	return c
}

func TestAuditLogReasonContextAndValidation(t *testing.T) {
	var nilCtx context.Context
	if _, ok := rest.AuditLogReasonFromContext(nilCtx); ok {
		t.Fatal("expected false for nil context")
	}
	if _, ok := rest.AuditLogReasonFromContext(context.Background()); ok {
		t.Fatal("expected false for context without reason")
	}
	ctxEmpty := rest.WithAuditLogReason(context.Background(), "")
	if _, ok := rest.AuditLogReasonFromContext(ctxEmpty); ok {
		t.Fatal("expected false for empty reason")
	}
	ctx := rest.WithAuditLogReason(context.Background(), "spam cleanup / 🧹")
	if got, ok := rest.AuditLogReasonFromContext(ctx); !ok || got != "spam cleanup / 🧹" {
		t.Fatalf("AuditLogReasonFromContext = %q, %v", got, ok)
	}

	var gotReasonHeader string
	var gotGetReasonHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet {
			gotGetReasonHeader = r.Header.Get("X-Audit-Log-Reason")
			_, _ = w.Write([]byte(`{"id":"100","name":"g"}`))
			return
		}
		gotReasonHeader = r.Header.Get("X-Audit-Log-Reason")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	c := newAdminTestClient(t, srv)
	// GET must not attach X-Audit-Log-Reason even if set on ctx.
	if _, err := c.Guild(ctx, 100); err != nil {
		t.Fatalf("Guild: %v", err)
	}
	if gotGetReasonHeader != "" {
		t.Fatalf("GET unexpectedly sent X-Audit-Log-Reason: %q", gotGetReasonHeader)
	}

	// DELETE attaches percent-encoded X-Audit-Log-Reason.
	if err := c.GuildMemberDelete(ctx, 100, 200); err != nil {
		t.Fatalf("GuildMemberDelete: %v", err)
	}
	if gotReasonHeader == "" || strings.Contains(gotReasonHeader, " ") {
		t.Fatalf("expected URL-encoded X-Audit-Log-Reason, got %q", gotReasonHeader)
	}

	// Reject control characters and >512 rune reasons.
	badCtrl := rest.WithAuditLogReason(context.Background(), "bad\r\nheader")
	if err := c.GuildMemberDelete(badCtrl, 100, 200); !errors.Is(err, rest.ErrInvalidAuditLogReason) {
		t.Fatalf("control char reason = %v, want ErrInvalidAuditLogReason", err)
	}
	tooLong := rest.WithAuditLogReason(context.Background(), strings.Repeat("a", rest.MaxAuditLogReasonLength+1))
	if err := c.GuildMemberDelete(tooLong, 100, 200); !errors.Is(err, rest.ErrInvalidAuditLogReason) {
		t.Fatalf("oversized reason = %v, want ErrInvalidAuditLogReason", err)
	}
}

func TestGuildEndpoints(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100":
			_, _ = w.Write([]byte(`{"id":"100","name":"Fluxer HQ"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/999":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"UNKNOWN_GUILD","message":"Unknown Guild"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["name"] != "New Name" {
				t.Errorf("unexpected patch body: %+v", body)
			}
			_, _ = w.Write([]byte(`{"id":"100","name":"New Name"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/999":
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"code":"MISSING_PERMISSIONS","message":"forbidden"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/users/@me/guilds":
			if r.URL.Query().Get("limit") == "1" {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			if r.URL.Query().Get("with_counts") != "true" || r.URL.Query().Get("before") != "50" || r.URL.Query().Get("after") != "10" {
				t.Errorf("unexpected query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`[{"id":"100","name":"Fluxer HQ"}]`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/users/@me/guilds/100":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := newAdminTestClient(t, srv)
	ctx := context.Background()

	if _, err := c.Guild(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Guild(0) = %v, want ErrInvalidID", err)
	}
	if _, err := c.Guild(ctx, 999); err == nil {
		t.Fatal("expected error for unknown guild")
	}
	g, err := c.Guild(ctx, 100)
	if err != nil || g.Name != "Fluxer HQ" {
		t.Fatalf("Guild(100) = %+v, %v", g, err)
	}

	if _, err := c.GuildEdit(ctx, 0, model.ModifyGuildParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildEdit(0) = %v, want ErrInvalidID", err)
	}
	if _, err := c.GuildEdit(ctx, 999, model.ModifyGuildParams{}); err == nil {
		t.Fatal("expected error for forbidden GuildEdit")
	}
	g2, err := c.GuildEdit(ctx, 100, model.ModifyGuildParams{Name: model.Some("New Name")})
	if err != nil || g2.Name != "New Name" {
		t.Fatalf("GuildEdit(100) = %+v, %v", g2, err)
	}

	if _, err := c.UserGuilds(ctx, model.ListGuildsParams{Limit: 201}); err == nil {
		t.Fatal("expected error for limit > 200")
	}
	if _, err := c.UserGuilds(ctx, model.ListGuildsParams{Limit: 1}); err == nil {
		t.Fatal("expected error for 500 UserGuilds")
	}
	gs, err := c.UserGuilds(ctx, model.ListGuildsParams{Before: 50, After: 10, Limit: 25, WithCounts: true})
	if err != nil || len(gs) != 1 {
		t.Fatalf("UserGuilds = %+v, %v", gs, err)
	}

	if err := c.GuildLeave(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildLeave(0) = %v, want ErrInvalidID", err)
	}
	if err := c.GuildLeave(ctx, 100); err != nil {
		t.Fatalf("GuildLeave(100) = %v", err)
	}
}

func TestMemberEndpointsAndPagination(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/members/200":
			_, _ = w.Write([]byte(`{"user":{"id":"200","username":"alice"},"roles":["300"]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/members/999":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/members":
			switch r.URL.Query().Get("after") {
			case "":
				_, _ = w.Write([]byte(`[{"user":{"id":"10","username":"u1"}},{"user":{"id":"20","username":"u2"}}]`))
			case "20":
				_, _ = w.Write([]byte(`[{"user":{"id":"30","username":"u3"}}]`))
			default:
				_, _ = w.Write([]byte(`[]`))
			}
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/101/members":
			// Empty first page.
			_, _ = w.Write([]byte(`[]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/102/members":
			// Non-progressing cursor (always returns ID 10).
			_, _ = w.Write([]byte(`[{"user":{"id":"10","username":"dup"}},{"user":{"id":"10","username":"dup"}}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/103/members":
			w.WriteHeader(http.StatusInternalServerError)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/guilds/100/members-search":
			_, _ = w.Write([]byte(`{"guild_id":"100","members":[{"user":{"id":"200","username":"alice"}}],"page_result_count":1,"total_result_count":1,"indexing":false}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/guilds/999/members-search":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/members/200":
			_, _ = w.Write([]byte(`{"user":{"id":"200","username":"alice"},"nick":"Ali"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/members/999":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/members/@me":
			_, _ = w.Write([]byte(`{"user":{"id":"1","username":"bot"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/999/members/@me":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/members/@me":
			_, _ = w.Write([]byte(`{"user":{"id":"1","username":"bot"},"nick":"BotNick"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/999/members/@me":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/members/200":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPut && r.URL.Path == "/v1/guilds/100/members/200/roles/300":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/members/200/roles/300":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := newAdminTestClient(t, srv)
	ctx := context.Background()

	// GuildMember
	if _, err := c.GuildMember(ctx, 0, 200); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildMember(0) = %v", err)
	}
	if _, err := c.GuildMember(ctx, 100, 999); err == nil {
		t.Fatal("expected error for unknown member")
	}
	m, err := c.GuildMember(ctx, 100, 200)
	if err != nil || m.User.ID != 200 {
		t.Fatalf("GuildMember = %+v, %v", m, err)
	}

	// GuildMembers & GuildMembersAll
	if _, err := c.GuildMembers(ctx, 0, model.ListMembersParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildMembers(0) = %v", err)
	}
	if _, err := c.GuildMembers(ctx, 100, model.ListMembersParams{Limit: 1001}); err == nil {
		t.Fatal("expected error for limit > 1000")
	}
	if err := c.GuildMembersAll(ctx, 0, 2, func(model.Member) error { return nil }); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildMembersAll(0) = %v", err)
	}
	if err := c.GuildMembersAll(ctx, 100, 2, nil); err == nil {
		t.Fatal("expected error for nil callback")
	}
	if err := c.GuildMembersAll(ctx, 100, 1001, func(model.Member) error { return nil }); err == nil {
		t.Fatal("expected error for pageSize > 1000")
	}
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	if err := c.GuildMembersAll(cancelCtx, 100, 0, func(model.Member) error { return nil }); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled GuildMembersAll = %v", err)
	}

	var collected []model.Snowflake
	if err := c.GuildMembersAll(ctx, 100, 2, func(m model.Member) error {
		collected = append(collected, m.User.ID)
		return nil
	}); err != nil || len(collected) != 3 {
		t.Fatalf("GuildMembersAll(100) = %v, %v", collected, err)
	}
	if err := c.GuildMembersAll(ctx, 101, 2, func(model.Member) error { return nil }); err != nil {
		t.Fatalf("empty GuildMembersAll = %v", err)
	}
	if err := c.GuildMembersAll(ctx, 102, 2, func(model.Member) error { return nil }); !errors.Is(err, rest.ErrPaginationStalled) {
		t.Fatalf("stalled GuildMembersAll = %v, want ErrPaginationStalled", err)
	}
	if err := c.GuildMembersAll(ctx, 103, 2, func(model.Member) error { return nil }); err == nil {
		t.Fatal("expected error from failing page")
	}
	stopErr := errors.New("stop early")
	if err := c.GuildMembersAll(ctx, 100, 2, func(model.Member) error { return stopErr }); !errors.Is(err, stopErr) {
		t.Fatalf("callback error = %v, want stopErr", err)
	}

	// Search
	if _, err := c.GuildMembersSearch(ctx, 0, model.SearchMembersParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Search(0) = %v", err)
	}
	if _, err := c.GuildMembersSearch(ctx, 100, model.SearchMembersParams{Limit: 101}); err == nil {
		t.Fatal("expected error for search limit > 100")
	}
	if _, err := c.GuildMembersSearch(ctx, 999, model.SearchMembersParams{Query: "a"}); err == nil {
		t.Fatal("expected error for forbidden search")
	}
	sr, err := c.GuildMembersSearch(ctx, 100, model.SearchMembersParams{Query: "ali", Limit: 10})
	if err != nil || sr.TotalResultCount != 1 {
		t.Fatalf("Search = %+v, %v", sr, err)
	}

	// Edit & Timeout
	if _, err := c.GuildMemberEdit(ctx, 0, 200, model.ModifyMemberParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Edit(0) = %v", err)
	}
	if _, err := c.GuildMemberEdit(ctx, 100, 999, model.ModifyMemberParams{}); err == nil {
		t.Fatal("expected error for forbidden edit")
	}
	until := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	if _, err := c.GuildMemberTimeout(ctx, 100, 200, &until, "cooling off"); err != nil {
		t.Fatalf("Timeout set: %v", err)
	}
	if _, err := c.GuildMemberTimeout(ctx, 100, 200, nil, ""); err != nil {
		t.Fatalf("Timeout clear: %v", err)
	}

	// Current member
	if _, err := c.GuildMemberCurrent(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Current(0) = %v", err)
	}
	if _, err := c.GuildMemberCurrent(ctx, 999); err == nil {
		t.Fatal("expected error for unknown current member")
	}
	if cm, err := c.GuildMemberCurrent(ctx, 100); err != nil || cm.User.ID != 1 {
		t.Fatalf("Current = %+v, %v", cm, err)
	}
	if _, err := c.GuildMemberCurrentEdit(ctx, 0, model.ModifyCurrentMemberParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("CurrentEdit(0) = %v", err)
	}
	if _, err := c.GuildMemberCurrentEdit(ctx, 999, model.ModifyCurrentMemberParams{}); err == nil {
		t.Fatal("expected error for forbidden current edit")
	}
	if cm, err := c.GuildMemberCurrentEdit(ctx, 100, model.ModifyCurrentMemberParams{Nick: model.NullableValue("BotNick")}); err != nil || *cm.Nick != "BotNick" {
		t.Fatalf("CurrentEdit = %+v, %v", cm, err)
	}

	// Kick & Roles
	if err := c.GuildMemberDelete(ctx, 0, 200); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Delete(0) = %v", err)
	}
	if err := c.GuildMemberDelete(ctx, 100, 200); err != nil {
		t.Fatalf("Delete = %v", err)
	}
	if err := c.GuildMemberRoleAdd(ctx, 0, 200, 300); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("RoleAdd(0) = %v", err)
	}
	if err := c.GuildMemberRoleAdd(ctx, 100, 200, 300); err != nil {
		t.Fatalf("RoleAdd = %v", err)
	}
	if err := c.GuildMemberRoleRemove(ctx, 0, 200, 300); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("RoleRemove(0) = %v", err)
	}
	if err := c.GuildMemberRoleRemove(ctx, 100, 200, 300); err != nil {
		t.Fatalf("RoleRemove = %v", err)
	}
}
