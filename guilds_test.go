package goflux_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/maybeizen/goflux"
	"github.com/maybeizen/goflux/model"
)

func TestClientGuildAdministrationConvenienceMethods(t *testing.T) {
	ctx := context.Background()

	// Unopened self-hosted client returns ErrRESTNotConfigured across all methods.
	unopened, err := goflux.New("tok", goflux.WithInstanceURL("https://chat.example.com"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	checkNC := func(name string, err error) {
		t.Helper()
		if !errors.Is(err, goflux.ErrRESTNotConfigured) {
			t.Fatalf("%s = %v, want ErrRESTNotConfigured", name, err)
		}
	}
	_, err = unopened.Guild(ctx, 1)
	checkNC("Guild", err)
	_, err = unopened.GuildEdit(ctx, 1, model.ModifyGuildParams{})
	checkNC("GuildEdit", err)
	_, err = unopened.UserGuilds(ctx, model.ListGuildsParams{})
	checkNC("UserGuilds", err)
	checkNC("GuildLeave", unopened.GuildLeave(ctx, 1))
	_, err = unopened.GuildMember(ctx, 1, 2)
	checkNC("GuildMember", err)
	_, err = unopened.GuildMembers(ctx, 1, model.ListMembersParams{})
	checkNC("GuildMembers", err)
	checkNC("GuildMembersAll", unopened.GuildMembersAll(ctx, 1, 10, func(model.Member) error { return nil }))
	_, err = unopened.GuildMemberEdit(ctx, 1, 2, model.ModifyMemberParams{})
	checkNC("GuildMemberEdit", err)
	_, err = unopened.GuildMemberTimeout(ctx, 1, 2, nil, "")
	checkNC("GuildMemberTimeout", err)
	checkNC("GuildMemberDelete", unopened.GuildMemberDelete(ctx, 1, 2))
	checkNC("GuildMemberRoleAdd", unopened.GuildMemberRoleAdd(ctx, 1, 2, 3))
	checkNC("GuildMemberRoleRemove", unopened.GuildMemberRoleRemove(ctx, 1, 2, 3))
	_, err = unopened.GuildRoles(ctx, 1)
	checkNC("GuildRoles", err)
	_, err = unopened.GuildRoleCreate(ctx, 1, model.CreateRoleParams{Name: "r"})
	checkNC("GuildRoleCreate", err)
	_, err = unopened.GuildRoleEdit(ctx, 1, 3, model.ModifyRoleParams{})
	checkNC("GuildRoleEdit", err)
	checkNC("GuildRoleDelete", unopened.GuildRoleDelete(ctx, 1, 3))
	_, err = unopened.GuildBans(ctx, 1)
	checkNC("GuildBans", err)
	_, err = unopened.GuildBan(ctx, 1, 2)
	checkNC("GuildBan", err)
	checkNC("GuildBanCreate", unopened.GuildBanCreate(ctx, 1, 2, model.CreateBanParams{}))
	checkNC("GuildBanDelete", unopened.GuildBanDelete(ctx, 1, 2))
	_, err = unopened.GuildAuditLogs(ctx, 1, model.ListAuditLogsParams{})
	checkNC("GuildAuditLogs", err)

	// Full delegation against mock HTTP server without opening Gateway.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100":
			_, _ = w.Write([]byte(`{"id":"100","name":"Fluxer"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100":
			_, _ = w.Write([]byte(`{"id":"100","name":"Fluxer2"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/users/@me/guilds":
			_, _ = w.Write([]byte(`[{"id":"100","name":"Fluxer"}]`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/users/@me/guilds/100":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/members/200":
			_, _ = w.Write([]byte(`{"user":{"id":"200","username":"alice"}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/members":
			_, _ = w.Write([]byte(`[{"user":{"id":"200","username":"alice"}}]`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/members/200":
			_, _ = w.Write([]byte(`{"user":{"id":"200","username":"alice"},"nick":"Ali"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/members/200":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPut && r.URL.Path == "/v1/guilds/100/members/200/roles/300":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/members/200/roles/300":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/roles":
			_, _ = w.Write([]byte(`[{"id":"300","name":"Mod"}]`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/guilds/100/roles":
			_, _ = w.Write([]byte(`{"id":"301","name":"Helper"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/100/roles/301":
			_, _ = w.Write([]byte(`{"id":"301","name":"Helper2"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/roles/301":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/bans":
			_, _ = w.Write([]byte(`[{"user":{"id":"200","username":"bad"}}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/bans/200":
			_, _ = w.Write([]byte(`{"user":{"id":"200","username":"bad"}}`))
		case r.Method == http.MethodPut && r.URL.Path == "/v1/guilds/100/bans/200":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/guilds/100/bans/200":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/100/audit-logs":
			_, _ = w.Write([]byte(`{"audit_log_entries":[{"id":"500","action_type":22}],"users":[]}`))
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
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

	if g, err := c.Guild(ctx, 100); err != nil || g.ID != 100 {
		t.Fatalf("Guild: %v %+v", err, g)
	}
	if g, err := c.GuildEdit(ctx, 100, model.ModifyGuildParams{Name: model.Some("Fluxer2")}); err != nil || g.Name != "Fluxer2" {
		t.Fatalf("GuildEdit: %v %+v", err, g)
	}
	if gs, err := c.UserGuilds(ctx, model.ListGuildsParams{Limit: 10}); err != nil || len(gs) != 1 {
		t.Fatalf("UserGuilds: %v %+v", err, gs)
	}
	if err := c.GuildLeave(ctx, 100); err != nil {
		t.Fatalf("GuildLeave: %v", err)
	}
	if m, err := c.GuildMember(ctx, 100, 200); err != nil || m.User.ID != 200 {
		t.Fatalf("GuildMember: %v %+v", err, m)
	}
	if ms, err := c.GuildMembers(ctx, 100, model.ListMembersParams{Limit: 10}); err != nil || len(ms) != 1 {
		t.Fatalf("GuildMembers: %v %+v", err, ms)
	}
	var count int
	if err := c.GuildMembersAll(ctx, 100, 10, func(model.Member) error {
		count++
		return nil
	}); err != nil || count != 1 {
		t.Fatalf("GuildMembersAll: %v count=%d", err, count)
	}
	if m, err := c.GuildMemberEdit(ctx, 100, 200, model.ModifyMemberParams{Nick: model.NullableValue("Ali")}); err != nil || *m.Nick != "Ali" {
		t.Fatalf("GuildMemberEdit: %v %+v", err, m)
	}
	until := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC)
	if _, err := c.GuildMemberTimeout(ctx, 100, 200, &until, "cool down"); err != nil {
		t.Fatalf("GuildMemberTimeout: %v", err)
	}
	if err := c.GuildMemberDelete(ctx, 100, 200); err != nil {
		t.Fatalf("GuildMemberDelete: %v", err)
	}
	if err := c.GuildMemberRoleAdd(ctx, 100, 200, 300); err != nil {
		t.Fatalf("GuildMemberRoleAdd: %v", err)
	}
	if err := c.GuildMemberRoleRemove(ctx, 100, 200, 300); err != nil {
		t.Fatalf("GuildMemberRoleRemove: %v", err)
	}
	if rs, err := c.GuildRoles(ctx, 100); err != nil || len(rs) != 1 {
		t.Fatalf("GuildRoles: %v %+v", err, rs)
	}
	if r, err := c.GuildRoleCreate(ctx, 100, model.CreateRoleParams{Name: "Helper"}); err != nil || r.ID != 301 {
		t.Fatalf("GuildRoleCreate: %v %+v", err, r)
	}
	if r, err := c.GuildRoleEdit(ctx, 100, 301, model.ModifyRoleParams{Name: model.Some("Helper2")}); err != nil || r.Name != "Helper2" {
		t.Fatalf("GuildRoleEdit: %v %+v", err, r)
	}
	if err := c.GuildRoleDelete(ctx, 100, 301); err != nil {
		t.Fatalf("GuildRoleDelete: %v", err)
	}
	if bs, err := c.GuildBans(ctx, 100); err != nil || len(bs) != 1 {
		t.Fatalf("GuildBans: %v %+v", err, bs)
	}
	if b, err := c.GuildBan(ctx, 100, 200); err != nil || b.User.ID != 200 {
		t.Fatalf("GuildBan: %v %+v", err, b)
	}
	if err := c.GuildBanCreate(ctx, 100, 200, model.CreateBanParams{}); err != nil {
		t.Fatalf("GuildBanCreate: %v", err)
	}
	if err := c.GuildBanDelete(ctx, 100, 200); err != nil {
		t.Fatalf("GuildBanDelete: %v", err)
	}
	if al, err := c.GuildAuditLogs(ctx, 100, model.ListAuditLogsParams{Limit: 10}); err != nil || len(al.Entries) != 1 {
		t.Fatalf("GuildAuditLogs: %v %+v", err, al)
	}
}
