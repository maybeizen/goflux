package rest_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

const sampleChannelJSON = `{
	"id": "200",
	"type": 0,
	"guild_id": "300",
	"name": "general",
	"topic": "updated",
	"permission_overwrites": [{"id":"400","type":0,"allow":"2048","deny":"0"}]
}`

const sampleInviteJSON = `{
	"code": "fluxer123",
	"type": 0,
	"uses": 1,
	"max_uses": 10,
	"max_age": 3600,
	"temporary": false
}`

func TestChannelPermissionAndInviteEndpoints(t *testing.T) {
	var lastQuery string
	var lastBody string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastQuery = r.URL.RawQuery
		b, _ := io.ReadAll(r.Body)
		lastBody = string(b)

		switch {
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/channels/200":
			_, _ = w.Write([]byte(sampleChannelJSON))
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/channels/200":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/guilds/300/channels":
			_, _ = w.Write([]byte("[" + sampleChannelJSON + "]"))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/guilds/300/channels":
			_, _ = w.Write([]byte(sampleChannelJSON))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/guilds/300/channels":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPut && r.URL.Path == "/v1/channels/200/permissions/400":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/channels/200/permissions/400":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/200/invites":
			_, _ = w.Write([]byte("[" + sampleInviteJSON + "]"))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/200/invites":
			_, _ = w.Write([]byte(sampleInviteJSON))
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"code":"NOT_FOUND"}`))
		}
	}))
	defer srv.Close()

	c, err := rest.New(rest.Config{
		Token:             "tok",
		APIBaseURL:        srv.URL,
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		t.Fatalf("rest.New: %v", err)
	}

	chID := model.Snowflake(200)
	guildID := model.Snowflake(300)
	owID := model.Snowflake(400)
	badID := model.Snowflake(999)

	// ChannelEdit.
	if _, err := c.ChannelEdit(context.Background(), 0, model.ModifyChannelParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ChannelEdit(0) = %v", err)
	}
	if _, err := c.ChannelEdit(context.Background(), badID, model.ModifyChannelParams{}); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("ChannelEdit(404) = %v", err)
	}
	ch, err := c.ChannelEdit(context.Background(), chID, model.ModifyChannelParams{
		Name:  model.Some("general"),
		Topic: model.Null[string](),
	})
	if err != nil || len(ch.PermissionOverwrites) != 1 || ch.PermissionOverwrites[0].Allow != model.PermissionSendMessages {
		t.Fatalf("ChannelEdit = %+v, %v", ch, err)
	}
	if lastBody != `{"name":"general","topic":null}` {
		t.Fatalf("ChannelEdit body = %s", lastBody)
	}

	// ChannelDelete.
	if err := c.ChannelDelete(context.Background(), 0, model.DeleteChannelParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ChannelDelete(0) = %v", err)
	}
	if err := c.ChannelDelete(context.Background(), chID, model.DeleteChannelParams{
		Silent:         model.Some(true),
		DeleteMessages: model.Some(false),
	}); err != nil {
		t.Fatalf("ChannelDelete = %v", err)
	}
	if !strings.Contains(lastQuery, "silent=true") || !strings.Contains(lastQuery, "delete_messages=false") {
		t.Fatalf("ChannelDelete query = %q", lastQuery)
	}

	// GuildChannels.
	if _, err := c.GuildChannels(context.Background(), 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildChannels(0) = %v", err)
	}
	if _, err := c.GuildChannels(context.Background(), badID); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("GuildChannels(404) = %v", err)
	}
	if chs, err := c.GuildChannels(context.Background(), guildID); err != nil || len(chs) != 1 {
		t.Fatalf("GuildChannels = %d, %v", len(chs), err)
	}

	// GuildChannelCreate.
	if _, err := c.GuildChannelCreate(context.Background(), 0, model.CreateChannelParams{Name: "x"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("GuildChannelCreate(0) = %v", err)
	}
	if _, err := c.GuildChannelCreate(context.Background(), guildID, model.CreateChannelParams{}); !errors.Is(err, rest.ErrEmptyChannelName) {
		t.Fatalf("GuildChannelCreate(empty) = %v", err)
	}
	if _, err := c.GuildChannelCreate(context.Background(), badID, model.CreateChannelParams{Name: "x"}); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("GuildChannelCreate(404) = %v", err)
	}
	if created, err := c.GuildChannelCreate(context.Background(), guildID, model.CreateChannelParams{
		Name: "general",
		Type: model.Some(model.ChannelTypeGuildText),
	}); err != nil || created.ID != chID {
		t.Fatalf("GuildChannelCreate = %+v, %v", created, err)
	}

	// GuildChannelPositionsEdit.
	if err := c.GuildChannelPositionsEdit(context.Background(), 0, []model.ChannelPositionUpdate{{ID: chID}}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("Positions(0 guild) = %v", err)
	}
	if err := c.GuildChannelPositionsEdit(context.Background(), guildID, nil); !errors.Is(err, rest.ErrInvalidChannelPositions) {
		t.Fatalf("Positions(empty) = %v", err)
	}
	if err := c.GuildChannelPositionsEdit(context.Background(), guildID, []model.ChannelPositionUpdate{{ID: 0}}); !errors.Is(err, rest.ErrInvalidChannelPositions) {
		t.Fatalf("Positions(zero ch) = %v", err)
	}
	if err := c.GuildChannelPositionsEdit(context.Background(), guildID, []model.ChannelPositionUpdate{
		{ID: chID, Position: model.Some(int32(2)), ParentID: model.Null[model.Snowflake]()},
	}); err != nil {
		t.Fatalf("Positions = %v", err)
	}
	if lastBody != `[{"id":"200","position":2,"parent_id":null}]` {
		t.Fatalf("Positions body = %s", lastBody)
	}

	// Permission overwrites.
	if err := c.ChannelPermissionSet(context.Background(), 0, owID, model.SetPermissionOverwriteParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("PermissionSet(0) = %v", err)
	}
	if err := c.ChannelPermissionSet(context.Background(), chID, owID, model.SetPermissionOverwriteParams{
		Type:  model.PermissionOverwriteTypeRole,
		Allow: model.NullableValue(model.PermissionSendMessages),
		Deny:  model.NullableValue(model.Permissions(0)),
	}); err != nil {
		t.Fatalf("PermissionSet = %v", err)
	}
	if lastBody != `{"type":0,"allow":"2048","deny":"0"}` {
		t.Fatalf("PermissionSet body = %s", lastBody)
	}
	if err := c.ChannelPermissionDelete(context.Background(), 0, owID); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("PermissionDelete(0) = %v", err)
	}
	if err := c.ChannelPermissionDelete(context.Background(), chID, owID); err != nil {
		t.Fatalf("PermissionDelete = %v", err)
	}

	// Invites.
	if _, err := c.ChannelInvites(context.Background(), 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ChannelInvites(0) = %v", err)
	}
	if _, err := c.ChannelInvites(context.Background(), badID); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("ChannelInvites(404) = %v", err)
	}
	if invs, err := c.ChannelInvites(context.Background(), chID); err != nil || len(invs) != 1 || invs[0].Code != "fluxer123" {
		t.Fatalf("ChannelInvites = %+v, %v", invs, err)
	}
	if _, err := c.ChannelInviteCreate(context.Background(), 0, model.CreateInviteParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ChannelInviteCreate(0) = %v", err)
	}
	if _, err := c.ChannelInviteCreate(context.Background(), badID, model.CreateInviteParams{}); !errors.Is(err, &model.APIError{StatusCode: 404}) {
		t.Fatalf("ChannelInviteCreate(404) = %v", err)
	}
	if inv, err := c.ChannelInviteCreate(context.Background(), chID, model.CreateInviteParams{
		MaxUses: model.NullableValue(int32(5)),
		Unique:  model.NullableValue(true),
	}); err != nil || inv.Code != "fluxer123" {
		t.Fatalf("ChannelInviteCreate = %+v, %v", inv, err)
	}
}
