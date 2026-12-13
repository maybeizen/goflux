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

func TestRoleEndpoints(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/roles":
			_, _ = w.Write([]byte(`[{"id":"300","name":"Mod","position":2,"permissions":"2"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/999/roles":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/guilds/100/roles":
			_, _ = w.Write([]byte(`{"id":"301","name":"Helper","position":1,"permissions":"1024"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/guilds/999/roles":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/roles/301":
			_, _ = w.Write([]byte(`{"id":"301","name":"Senior Helper","position":1,"permissions":"3072"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/roles/999":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/roles/301":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/roles":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPut && r.URL.Path == "/v1/guilds/100/members/@me/roles/301":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/members/@me/roles/301":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := newAdminTestClient(t, srv)
	ctx := context.Background()

	if _, err := c.GuildRoles(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildRoles(0) = %v", err)
	}
	if _, err := c.GuildRoles(ctx, 999); err == nil {
		t.Fatal("expected error for unknown guild roles")
	}
	roles, err := c.GuildRoles(ctx, 100)
	if err != nil || len(roles) != 1 || roles[0].ID != 300 {
		t.Fatalf("GuildRoles = %+v, %v", roles, err)
	}

	if _, err := c.GuildRoleCreate(ctx, 0, model.CreateRoleParams{Name: "x"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildRoleCreate(0) = %v", err)
	}
	if _, err := c.GuildRoleCreate(ctx, 100, model.CreateRoleParams{}); err == nil {
		t.Fatal("expected error for empty role name")
	}
	if _, err := c.GuildRoleCreate(ctx, 999, model.CreateRoleParams{Name: "Helper"}); err == nil {
		t.Fatal("expected error for forbidden create")
	}
	role, err := c.GuildRoleCreate(ctx, 100, model.CreateRoleParams{
		Name:        "Helper",
		Permissions: model.Some(model.PermissionViewChannel),
	})
	if err != nil || role.ID != 301 {
		t.Fatalf("GuildRoleCreate = %+v, %v", role, err)
	}

	if _, err := c.GuildRoleEdit(ctx, 0, 301, model.ModifyRoleParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildRoleEdit(0) = %v", err)
	}
	if _, err := c.GuildRoleEdit(ctx, 100, 999, model.ModifyRoleParams{}); err == nil {
		t.Fatal("expected error for forbidden edit")
	}
	edited, err := c.GuildRoleEdit(ctx, 100, 301, model.ModifyRoleParams{Name: model.Some("Senior Helper")})
	if err != nil || edited.Name != "Senior Helper" {
		t.Fatalf("GuildRoleEdit = %+v, %v", edited, err)
	}

	if err := c.GuildRoleDelete(ctx, 0, 301); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildRoleDelete(0) = %v", err)
	}
	if err := c.GuildRoleDelete(ctx, 100, 301); err != nil {
		t.Fatalf("GuildRoleDelete = %v", err)
	}

	if err := c.GuildRolePositionsEdit(ctx, 0, []model.RolePositionUpdate{{ID: 301}}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildRolePositionsEdit(0) = %v", err)
	}
	if err := c.GuildRolePositionsEdit(ctx, 100, nil); err == nil {
		t.Fatal("expected error for empty positions")
	}
	if err := c.GuildRolePositionsEdit(ctx, 100, []model.RolePositionUpdate{{ID: 0}}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildRolePositionsEdit(roleID=0) = %v", err)
	}
	if err := c.GuildRolePositionsEdit(ctx, 100, []model.RolePositionUpdate{{ID: 301, Position: model.Some(int32(3))}}); err != nil {
		t.Fatalf("GuildRolePositionsEdit = %v", err)
	}

	if err := c.GuildMemberCurrentRoleAdd(ctx, 0, 301); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("CurrentRoleAdd(0) = %v", err)
	}
	if err := c.GuildMemberCurrentRoleAdd(ctx, 100, 301); err != nil {
		t.Fatalf("CurrentRoleAdd = %v", err)
	}
	if err := c.GuildMemberCurrentRoleRemove(ctx, 0, 301); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("CurrentRoleRemove(0) = %v", err)
	}
	if err := c.GuildMemberCurrentRoleRemove(ctx, 100, 301); err != nil {
		t.Fatalf("CurrentRoleRemove = %v", err)
	}
}

func TestBanAndAuditLogEndpoints(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/bans":
			_, _ = w.Write([]byte(`[{"user":{"id":"200","username":"bad"},"reason":"spam","moderator_id":"1"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/999/bans":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/bans/200":
			_, _ = w.Write([]byte(`{"user":{"id":"200","username":"bad"},"reason":"spam","moderator_id":"1"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/bans/999":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPut && r.URL.Path == "/v1/guilds/100/bans/200":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/bans/200":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/audit-logs":
			q := r.URL.Query()
			if q.Get("limit") != "50" || q.Get("before") != "90" || q.Get("after") != "10" || q.Get("user_id") != "1" || q.Get("action_type") != "22" {
				t.Errorf("unexpected audit log query: %s", r.URL.RawQuery)
			}
			_, _ = w.Write([]byte(`{"audit_log_entries":[{"id":"500","action_type":22,"reason":"spam"}],"users":[{"id":"1","username":"mod"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/999/audit-logs":
			w.WriteHeader(http.StatusForbidden)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := newAdminTestClient(t, srv)
	ctx := context.Background()

	// Bans
	if _, err := c.GuildBans(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildBans(0) = %v", err)
	}
	if _, err := c.GuildBans(ctx, 999); err == nil {
		t.Fatal("expected error for forbidden GuildBans")
	}
	bans, err := c.GuildBans(ctx, 100)
	if err != nil || len(bans) != 1 || bans[0].User.ID != 200 {
		t.Fatalf("GuildBans = %+v, %v", bans, err)
	}

	if _, err := c.GuildBan(ctx, 0, 200); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildBan(0) = %v", err)
	}
	if _, err := c.GuildBan(ctx, 100, 999); err == nil {
		t.Fatal("expected error for unknown ban")
	}
	ban, err := c.GuildBan(ctx, 100, 200)
	if err != nil || ban.ModeratorID != 1 {
		t.Fatalf("GuildBan = %+v, %v", ban, err)
	}

	if err := c.GuildBanCreate(ctx, 0, 200, model.CreateBanParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildBanCreate(0) = %v", err)
	}
	if err := c.GuildBanCreate(ctx, 100, 200, model.CreateBanParams{DeleteMessageDays: model.Some(8)}); err == nil {
		t.Fatal("expected error for delete_message_days > 7")
	}
	if err := c.GuildBanCreate(ctx, 100, 200, model.CreateBanParams{DeleteMessageSeconds: model.Some(604801)}); err == nil {
		t.Fatal("expected error for delete_message_seconds > 604800")
	}
	if err := c.GuildBanCreate(ctx, 100, 200, model.CreateBanParams{
		DeleteMessageSeconds: model.Some(3600),
		Reason:               model.NullableValue("spam"),
	}); err != nil {
		t.Fatalf("GuildBanCreate = %v", err)
	}

	if err := c.GuildBanDelete(ctx, 0, 200); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildBanDelete(0) = %v", err)
	}
	if err := c.GuildBanDelete(ctx, 100, 200); err != nil {
		t.Fatalf("GuildBanDelete = %v", err)
	}

	// Audit Logs
	if _, err := c.GuildAuditLogs(ctx, 0, model.ListAuditLogsParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildAuditLogs(0) = %v", err)
	}
	if _, err := c.GuildAuditLogs(ctx, 100, model.ListAuditLogsParams{Limit: 101}); err == nil {
		t.Fatal("expected error for audit log limit > 100")
	}
	if _, err := c.GuildAuditLogs(ctx, 999, model.ListAuditLogsParams{}); err == nil {
		t.Fatal("expected error for forbidden audit logs")
	}
	al, err := c.GuildAuditLogs(ctx, 100, model.ListAuditLogsParams{
		Limit:      50,
		Before:     90,
		After:      10,
		UserID:     1,
		ActionType: model.Some(model.AuditLogActionMemberBanAdd),
	})
	if err != nil || len(al.Entries) != 1 || al.Entries[0].ActionType != model.AuditLogActionMemberBanAdd {
		t.Fatalf("GuildAuditLogs = %+v, %v", al, err)
	}
}
