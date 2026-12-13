package rest_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/maybeizen/goflux/model"
	"github.com/maybeizen/goflux/rest"
)

func TestUsersApplicationsPollsStagesAndDiscovery(t *testing.T) {
	var oauthCall atomic.Int32
	var appFail atomic.Bool
	var chanFail atomic.Bool
	var catFail atomic.Bool
	var discFail atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/users/200":
			_, _ = w.Write([]byte(`{"id":"200","username":"alice"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/users/999":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/users/200/profile":
			_, _ = w.Write([]byte(`{"user":{"id":"200","username":"alice"},"premium_type":0}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/users/999/profile":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/users/@me/channels":
			if chanFail.Load() {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte(`[{"id":"50","type":1}]`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/users/@me/channels":
			if chanFail.Load() {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			_, _ = w.Write([]byte(`{"id":"50","type":1}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/applications/@me":
			if appFail.Load() {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"id":"1","name":"GoFluxBot","bot_public":true,"bot_require_code_grant":false}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/oauth2/applications/@me":
			switch oauthCall.Add(1) {
			case 1:
				_, _ = w.Write([]byte(`{"id":"1","name":"GoFluxBot"}`))
			case 2:
				_, _ = w.Write([]byte(`[{"id":"1","name":"GoFluxBot"}]`))
			case 3:
				_, _ = w.Write([]byte(`[{"id":true}]`))
			case 4:
				_, _ = w.Write([]byte(`{"id":true}`))
			default:
				w.WriteHeader(http.StatusUnauthorized)
			}
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/10/polls/20/answers/1":
			_, _ = w.Write([]byte(`{"users":[{"id":"200","username":"alice"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/999/polls/20/answers/1":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/10/polls/20/expire":
			_, _ = w.Write([]byte(`{"id":"20","channel_id":"10","content":"ended"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/999/polls/20/expire":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/10/followers":
			_, _ = w.Write([]byte(`{"channel_id":"10","webhook_id":"77"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/channels/999/followers":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/10/follower-stats":
			_, _ = w.Write([]byte(`{"channel_count":5,"guild_count":3}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/999/follower-stats":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/channels/10/messages/20/attachments/30":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/attachments/refresh-urls":
			if appFail.Load() {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			_, _ = w.Write([]byte(`{"refreshed_urls":[{"original":"https://a","refreshed":"https://b"}]}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/10/slowmode":
			_, _ = w.Write([]byte(`{"rate_limit_per_user":5,"retry_after_ms":0,"can_bypass":true}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/channels/999/slowmode":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/stage-instances":
			if appFail.Load() {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			_, _ = w.Write([]byte(`{"id":"80","guild_id":"100","channel_id":"10","topic":"Town Hall","privacy_level":2}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/stage-instances/10":
			_, _ = w.Write([]byte(`{"id":"80","guild_id":"100","channel_id":"10","topic":"Town Hall","privacy_level":2}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/stage-instances/999":
			w.WriteHeader(http.StatusNotFound)
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/stage-instances/10":
			_, _ = w.Write([]byte(`{"id":"80","guild_id":"100","channel_id":"10","topic":"Updated","privacy_level":2}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/v1/stage-instances/999":
			w.WriteHeader(http.StatusForbidden)
		case r.Method == http.MethodDelete && r.URL.Path == "/v1/stage-instances/10":
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodGet && r.URL.Path == "/v1/discovery/categories":
			if catFail.Load() {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte(`[{"id":1,"name":"Gaming"}]`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/discovery/guilds":
			if discFail.Load() {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte(`{"guilds":[{"id":"100","name":"Fluxer"}],"total":1}`))
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := newAdminTestClient(t, srv)
	ctx := context.Background()

	// Users & Applications
	if _, err := c.User(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("User(0) = %v", err)
	}
	if _, err := c.User(ctx, 999); err == nil {
		t.Fatal("expected 404 User")
	}
	if u, err := c.User(ctx, 200); err != nil || u.Username != "alice" {
		t.Fatalf("User = %+v, %v", u, err)
	}
	if _, err := c.UserProfile(ctx, 0, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("UserProfile(0) = %v", err)
	}
	if _, err := c.UserProfile(ctx, 999, 0); err == nil {
		t.Fatal("expected 404 UserProfile")
	}
	if up, err := c.UserProfile(ctx, 200, 100); err != nil || up.User.ID != 200 {
		t.Fatalf("UserProfile = %+v, %v", up, err)
	}
	if chs, err := c.UserChannels(ctx); err != nil || len(chs) != 1 {
		t.Fatalf("UserChannels = %+v, %v", chs, err)
	}
	if _, err := c.UserChannelCreate(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("UserChannelCreate(0) = %v", err)
	}
	if ch, err := c.UserChannelCreate(ctx, 200); err != nil || ch.ID != 50 {
		t.Fatalf("UserChannelCreate = %+v, %v", ch, err)
	}
	chanFail.Store(true)
	if _, err := c.UserChannels(ctx); err == nil {
		t.Fatal("expected error for failing UserChannels")
	}
	if _, err := c.UserChannelCreate(ctx, 200); err == nil {
		t.Fatal("expected error for failing UserChannelCreate")
	}
	chanFail.Store(false)

	if app, err := c.CurrentApplication(ctx); err != nil || app.Name != "GoFluxBot" {
		t.Fatalf("CurrentApplication = %+v, %v", app, err)
	}
	if apps, err := c.CurrentOAuth2Applications(ctx); err != nil || len(apps) != 1 {
		t.Fatalf("CurrentOAuth2Applications(single) = %+v, %v", apps, err)
	}
	if apps, err := c.CurrentOAuth2Applications(ctx); err != nil || len(apps) != 1 {
		t.Fatalf("CurrentOAuth2Applications(array) = %+v, %v", apps, err)
	}
	if _, err := c.CurrentOAuth2Applications(ctx); err == nil {
		t.Fatal("expected decode error for malformed array")
	}
	if _, err := c.CurrentOAuth2Applications(ctx); err == nil {
		t.Fatal("expected decode error for malformed single object")
	}
	if _, err := c.CurrentOAuth2Applications(ctx); err == nil {
		t.Fatal("expected 401 for CurrentOAuth2Applications")
	}

	// Polls & Channel extras
	if _, err := c.PollAnswerVoters(ctx, 0, 20, 1, model.ListPollVotersParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("PollAnswerVoters(0) = %v", err)
	}
	if _, err := c.PollAnswerVoters(ctx, 10, 20, 0, model.ListPollVotersParams{}); err == nil {
		t.Fatal("expected error for answerID <= 0")
	}
	if _, err := c.PollAnswerVoters(ctx, 999, 20, 1, model.ListPollVotersParams{}); err == nil {
		t.Fatal("expected 404 PollAnswerVoters")
	}
	if v, err := c.PollAnswerVoters(ctx, 10, 20, 1, model.ListPollVotersParams{Limit: 10, After: 5}); err != nil || len(v.Users) != 1 {
		t.Fatalf("PollAnswerVoters = %+v, %v", v, err)
	}
	if _, err := c.PollExpire(ctx, 0, 20); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("PollExpire(0) = %v", err)
	}
	if _, err := c.PollExpire(ctx, 999, 20); err == nil {
		t.Fatal("expected 403 PollExpire")
	}
	if m, err := c.PollExpire(ctx, 10, 20); err != nil || m.ID != 20 {
		t.Fatalf("PollExpire = %+v, %v", m, err)
	}
	if _, err := c.ChannelFollow(ctx, 0, 11); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ChannelFollow(0) = %v", err)
	}
	if _, err := c.ChannelFollow(ctx, 999, 11); err == nil {
		t.Fatal("expected 403 ChannelFollow")
	}
	if f, err := c.ChannelFollow(ctx, 10, 11); err != nil || f.WebhookID != 77 {
		t.Fatalf("ChannelFollow = %+v, %v", f, err)
	}
	if _, err := c.ChannelFollowerStats(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ChannelFollowerStats(0) = %v", err)
	}
	if _, err := c.ChannelFollowerStats(ctx, 999); err == nil {
		t.Fatal("expected 403 ChannelFollowerStats")
	}
	if st, err := c.ChannelFollowerStats(ctx, 10); err != nil || st.GuildCount != 3 {
		t.Fatalf("ChannelFollowerStats = %+v, %v", st, err)
	}
	if err := c.ChannelMessageAttachmentDelete(ctx, 0, 20, 30); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("AttachmentDelete(0) = %v", err)
	}
	if err := c.ChannelMessageAttachmentDelete(ctx, 10, 20, 30); err != nil {
		t.Fatalf("AttachmentDelete = %v", err)
	}
	if _, err := c.AttachmentsRefreshURLs(ctx, nil); err == nil {
		t.Fatal("expected error for empty URLs")
	}
	if rs, err := c.AttachmentsRefreshURLs(ctx, []string{"https://a"}); err != nil || len(rs) != 1 {
		t.Fatalf("AttachmentsRefreshURLs = %+v, %v", rs, err)
	}
	if _, err := c.ChannelSlowmode(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("ChannelSlowmode(0) = %v", err)
	}
	if _, err := c.ChannelSlowmode(ctx, 999); err == nil {
		t.Fatal("expected 404 ChannelSlowmode")
	}
	if sm, err := c.ChannelSlowmode(ctx, 10); err != nil || !sm.CanBypass {
		t.Fatalf("ChannelSlowmode = %+v, %v", sm, err)
	}

	// Stage instances & Discovery
	if _, err := c.StageInstanceCreate(ctx, model.CreateStageInstanceParams{Topic: "t"}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("StageInstanceCreate(0) = %v", err)
	}
	if _, err := c.StageInstanceCreate(ctx, model.CreateStageInstanceParams{ChannelID: 10}); err == nil {
		t.Fatal("expected error for empty topic")
	}
	if si, err := c.StageInstanceCreate(ctx, model.CreateStageInstanceParams{ChannelID: 10, Topic: "Town Hall"}); err != nil || si.ID != 80 {
		t.Fatalf("StageInstanceCreate = %+v, %v", si, err)
	}
	if _, err := c.StageInstance(ctx, 0); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("StageInstance(0) = %v", err)
	}
	if _, err := c.StageInstance(ctx, 999); err == nil {
		t.Fatal("expected 404 StageInstance")
	}
	if si, err := c.StageInstance(ctx, 10); err != nil || si.Topic != "Town Hall" {
		t.Fatalf("StageInstance = %+v, %v", si, err)
	}
	if _, err := c.StageInstanceEdit(ctx, 0, model.ModifyStageInstanceParams{}); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("StageInstanceEdit(0) = %v", err)
	}
	if _, err := c.StageInstanceEdit(ctx, 999, model.ModifyStageInstanceParams{}); err == nil {
		t.Fatal("expected 403 StageInstanceEdit")
	}
	if si, err := c.StageInstanceEdit(ctx, 10, model.ModifyStageInstanceParams{Topic: model.Some("Updated")}); err != nil || si.Topic != "Updated" {
		t.Fatalf("StageInstanceEdit = %+v, %v", si, err)
	}
	if err := c.StageInstanceDelete(ctx, 0, false); !errors.Is(err, rest.ErrInvalidID) {
		t.Fatalf("StageInstanceDelete(0) = %v", err)
	}
	if err := c.StageInstanceDelete(ctx, 10, true); err != nil {
		t.Fatalf("StageInstanceDelete = %v", err)
	}

	appFail.Store(true)
	if _, err := c.CurrentApplication(ctx); err == nil {
		t.Fatal("expected 401 CurrentApplication")
	}
	if _, err := c.AttachmentsRefreshURLs(ctx, []string{"https://a"}); err == nil {
		t.Fatal("expected 400 AttachmentsRefreshURLs")
	}
	if _, err := c.StageInstanceCreate(ctx, model.CreateStageInstanceParams{ChannelID: 10, Topic: "Town Hall"}); err == nil {
		t.Fatal("expected 403 StageInstanceCreate")
	}
	appFail.Store(false)

	if cats, err := c.DiscoveryCategories(ctx); err != nil || len(cats) != 1 {
		t.Fatalf("DiscoveryCategories = %+v, %v", cats, err)
	}
	catFail.Store(true)
	if _, err := c.DiscoveryCategories(ctx); err == nil {
		t.Fatal("expected 500 DiscoveryCategories")
	}
	catFail.Store(false)

	if page, err := c.DiscoveryGuildsSearch(ctx, model.SearchDiscoveryGuildsParams{
		Query: "flux", Category: 1, Language: "en", Tag: "dev", SortBy: "members", Limit: 10, Offset: 1,
	}); err != nil || page.Total != 1 {
		t.Fatalf("DiscoveryGuildsSearch = %+v, %v", page, err)
	}
	discFail.Store(true)
	if _, err := c.DiscoveryGuildsSearch(ctx, model.SearchDiscoveryGuildsParams{}); err == nil {
		t.Fatal("expected 500 DiscoveryGuildsSearch")
	}
}
