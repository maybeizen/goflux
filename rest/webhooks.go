package rest

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/maybeizen/goflux/discovery"
	"github.com/maybeizen/goflux/model"
)

var (
	// ErrInvalidWebhookToken is returned when a webhook token is empty or
	// contains unsafe path or control characters.
	ErrInvalidWebhookToken = errors.New("rest: invalid webhook token")

	// ErrInvalidWebhookURL is returned by ParseWebhookURL when a webhook URL is
	// malformed, uses a disallowed scheme, or does not match Fluxer's webhook
	// endpoint structure.
	ErrInvalidWebhookURL = errors.New("rest: invalid webhook URL")
)

// ParsedWebhookURL holds the validated components extracted from a Fluxer
// webhook URL without performing network I/O.
type ParsedWebhookURL struct {
	APIBaseURL string
	WebhookID  model.Snowflake
	Token      string
}

// String formats ParsedWebhookURL while redacting Token.
func (p ParsedWebhookURL) String() string {
	return fmt.Sprintf("%s/webhooks/%s/[REDACTED]", p.APIBaseURL, p.WebhookID)
}

// GoString formats ParsedWebhookURL for %#v diagnostics while redacting Token.
func (p ParsedWebhookURL) GoString() string {
	return p.String()
}

// ParseWebhookURL validates rawURL and extracts its normalized Fluxer
// APIBaseURL, WebhookID, and Token. It supports both hosted and self-hosted
// Fluxer instances and requires https:// unless allowInsecure is true.
func ParseWebhookURL(rawURL string, allowInsecure bool) (*ParsedWebhookURL, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return nil, fmt.Errorf("%w: empty URL", ErrInvalidWebhookURL)
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Scheme == "" || u.Host == "" || u.User != nil || u.Fragment != "" {
		return nil, fmt.Errorf("%w: malformed URL", ErrInvalidWebhookURL)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && (scheme != "http" || !allowInsecure) {
		return nil, fmt.Errorf("%w: disallowed scheme %q", ErrInvalidWebhookURL, u.Scheme)
	}

	rawPath := strings.TrimRight(u.Path, "/")
	segments := strings.Split(strings.TrimLeft(rawPath, "/"), "/")
	if len(segments) < 3 {
		return nil, fmt.Errorf("%w: missing webhook path segments", ErrInvalidWebhookURL)
	}
	n := len(segments)
	if segments[n-3] != "webhooks" {
		return nil, fmt.Errorf("%w: expected /webhooks/{id}/{token}", ErrInvalidWebhookURL)
	}

	webhookID, err := model.ParseSnowflake(segments[n-2])
	if err != nil || webhookID == 0 {
		return nil, fmt.Errorf("%w: invalid webhook ID", ErrInvalidWebhookURL)
	}

	token := segments[n-1]
	if validateWebhookToken(token) != nil {
		return nil, fmt.Errorf("%w: invalid webhook token", ErrInvalidWebhookURL)
	}

	prefixPath := ""
	if n > 3 {
		for _, seg := range segments[:n-3] {
			if seg == "" || seg == "." || seg == ".." || strings.ContainsAny(seg, "/\\?#") || hasDisallowedTokenChar(seg) {
				return nil, fmt.Errorf("%w: invalid prefix path segment", ErrInvalidWebhookURL)
			}
		}
		prefixPath = "/" + strings.Join(segments[:n-3], "/")
	}
	baseRaw := fmt.Sprintf("%s://%s%s", scheme, u.Host, prefixPath)
	// scheme, host, userinfo, and fragment are already validated above.
	apiBase, _ := discovery.NormalizeAPIBaseURL(baseRaw, discovery.DefaultAPIVersion, allowInsecure)

	return &ParsedWebhookURL{
		APIBaseURL: apiBase,
		WebhookID:  webhookID,
		Token:      token,
	}, nil
}

func validateWebhookToken(token string) error {
	if token == "" || token == "." || token == ".." || strings.ContainsAny(token, "/\\?#") || hasDisallowedTokenChar(token) {
		return ErrInvalidWebhookToken
	}
	return nil
}

// ChannelWebhooks lists webhooks in channelID via
// GET /v1/channels/{channel_id}/webhooks (bot-authenticated).
func (c *Client) ChannelWebhooks(ctx context.Context, channelID model.Snowflake) ([]model.Webhook, error) {
	if channelID == 0 {
		return nil, ErrInvalidID
	}
	var out []model.Webhook
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/channels/{channel_id}/webhooks",
		"/channels/"+channelID.String()+"/webhooks",
		channelID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// WebhookCreate creates a webhook in channelID via
// POST /v1/channels/{channel_id}/webhooks (bot-authenticated).
func (c *Client) WebhookCreate(ctx context.Context, channelID model.Snowflake, params model.CreateWebhookParams) (*model.Webhook, error) {
	if channelID == 0 {
		return nil, ErrInvalidID
	}
	if strings.TrimSpace(params.Name) == "" {
		return nil, fmt.Errorf("rest: webhook name is required")
	}
	var out model.Webhook
	err := c.doJSON(
		ctx,
		http.MethodPost,
		"/channels/{channel_id}/webhooks",
		"/channels/"+channelID.String()+"/webhooks",
		channelID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// GuildWebhooks lists all webhooks in guildID via
// GET /v1/guilds/{guild_id}/webhooks (bot-authenticated).
func (c *Client) GuildWebhooks(ctx context.Context, guildID model.Snowflake) ([]model.Webhook, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	var out []model.Webhook
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/webhooks",
		"/guilds/"+guildID.String()+"/webhooks",
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Webhook retrieves a webhook by ID via GET /v1/webhooks/{webhook_id}
// (bot-authenticated).
func (c *Client) Webhook(ctx context.Context, webhookID model.Snowflake) (*model.Webhook, error) {
	if webhookID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Webhook
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/webhooks/{webhook_id}",
		"/webhooks/"+webhookID.String(),
		webhookID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// WebhookEdit modifies a webhook via PATCH /v1/webhooks/{webhook_id}
// (bot-authenticated).
func (c *Client) WebhookEdit(ctx context.Context, webhookID model.Snowflake, params model.ModifyWebhookParams) (*model.Webhook, error) {
	if webhookID == 0 {
		return nil, ErrInvalidID
	}
	var out model.Webhook
	err := c.doJSON(
		ctx,
		http.MethodPatch,
		"/webhooks/{webhook_id}",
		"/webhooks/"+webhookID.String(),
		webhookID.String(),
		params,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// WebhookDelete deletes a webhook via DELETE /v1/webhooks/{webhook_id}
// (bot-authenticated).
func (c *Client) WebhookDelete(ctx context.Context, webhookID model.Snowflake) error {
	if webhookID == 0 {
		return ErrInvalidID
	}
	return c.doJSON(
		ctx,
		http.MethodDelete,
		"/webhooks/{webhook_id}",
		"/webhooks/"+webhookID.String(),
		webhookID.String(),
		nil,
		nil,
	)
}

// WebhookWithToken retrieves a webhook using webhook-token authentication via
// GET /v1/webhooks/{webhook_id}/{token}. No Bot Authorization header is sent.
func (c *Client) WebhookWithToken(ctx context.Context, webhookID model.Snowflake, token string) (*model.Webhook, error) {
	if webhookID == 0 {
		return nil, ErrInvalidID
	}
	if err := validateWebhookToken(token); err != nil {
		return nil, err
	}
	var out model.Webhook
	err := c.doJSONWithAuth(
		ctx,
		http.MethodGet,
		"/webhooks/{webhook_id}/{token}",
		"/webhooks/"+webhookID.String()+"/"+url.PathEscape(token),
		webhookID.String(),
		nil,
		&out,
		requestAuth{mode: authWebhookToken, redactSecret: token},
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// WebhookEditWithToken modifies a webhook using webhook-token authentication
// via PATCH /v1/webhooks/{webhook_id}/{token}. No Bot Authorization header is sent.
func (c *Client) WebhookEditWithToken(ctx context.Context, webhookID model.Snowflake, token string, params model.ModifyWebhookTokenParams) (*model.Webhook, error) {
	if webhookID == 0 {
		return nil, ErrInvalidID
	}
	if err := validateWebhookToken(token); err != nil {
		return nil, err
	}
	var out model.Webhook
	err := c.doJSONWithAuth(
		ctx,
		http.MethodPatch,
		"/webhooks/{webhook_id}/{token}",
		"/webhooks/"+webhookID.String()+"/"+url.PathEscape(token),
		webhookID.String(),
		params,
		&out,
		requestAuth{mode: authWebhookToken, redactSecret: token},
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// WebhookDeleteWithToken deletes a webhook using webhook-token authentication
// via DELETE /v1/webhooks/{webhook_id}/{token}. No Bot Authorization header is sent.
func (c *Client) WebhookDeleteWithToken(ctx context.Context, webhookID model.Snowflake, token string) error {
	if webhookID == 0 {
		return ErrInvalidID
	}
	if err := validateWebhookToken(token); err != nil {
		return err
	}
	return c.doJSONWithAuth(
		ctx,
		http.MethodDelete,
		"/webhooks/{webhook_id}/{token}",
		"/webhooks/"+webhookID.String()+"/"+url.PathEscape(token),
		webhookID.String(),
		nil,
		nil,
		requestAuth{mode: authWebhookToken, redactSecret: token},
	)
}

func webhookExecutePath(webhookID model.Snowflake, token string, wait bool, threadID model.Snowflake) string {
	q := url.Values{}
	if wait {
		q.Set("wait", "true")
	}
	if threadID != 0 {
		q.Set("thread_id", threadID.String())
	}
	path := "/webhooks/" + webhookID.String() + "/" + url.PathEscape(token)
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	return path
}

// WebhookExecute sends a message through a webhook via
// POST /v1/webhooks/{webhook_id}/{token} using webhook-token authentication.
//
// When params.Wait is true, Fluxer returns the created *model.Message.
// When params.Wait is false, Fluxer returns an empty response and WebhookExecute
// returns (nil, nil). No Bot Authorization header is sent, and ambiguous
// transport errors are never automatically retried.
func (c *Client) WebhookExecute(ctx context.Context, webhookID model.Snowflake, token string, params model.ExecuteWebhookParams) (*model.Message, error) {
	if webhookID == 0 {
		return nil, ErrInvalidID
	}
	if err := validateWebhookToken(token); err != nil {
		return nil, err
	}
	var out model.Message
	var dst any
	if params.Wait {
		dst = &out
	}
	err := c.doJSONWithAuth(
		ctx,
		http.MethodPost,
		"/webhooks/{webhook_id}/{token}",
		webhookExecutePath(webhookID, token, params.Wait, params.ThreadID),
		webhookID.String(),
		params,
		dst,
		requestAuth{mode: authWebhookToken, redactSecret: token},
	)
	if err != nil {
		return nil, err
	}
	if !params.Wait {
		return nil, nil
	}
	return &out, nil
}

// WebhookExecuteWithFiles executes a webhook with streamed multipart file
// attachments via POST /v1/webhooks/{webhook_id}/{token}. If files is empty,
// it delegates to WebhookExecute.
func (c *Client) WebhookExecuteWithFiles(ctx context.Context, webhookID model.Snowflake, token string, params model.ExecuteWebhookParams, files []File) (*model.Message, error) {
	if len(files) == 0 {
		return c.WebhookExecute(ctx, webhookID, token, params)
	}
	if webhookID == 0 {
		return nil, ErrInvalidID
	}
	if err := validateWebhookToken(token); err != nil {
		return nil, err
	}
	if len(params.Attachments) == 0 {
		params.Attachments = buildAttachmentMetadata(files)
	}
	var out model.Message
	var dst any
	if params.Wait {
		dst = &out
	}
	err := c.doMultipartWithAuth(
		ctx,
		http.MethodPost,
		"/webhooks/{webhook_id}/{token}",
		webhookExecutePath(webhookID, token, params.Wait, params.ThreadID),
		webhookID.String(),
		params,
		files,
		dst,
		requestAuth{mode: authWebhookToken, redactSecret: token},
	)
	if err != nil {
		return nil, err
	}
	if !params.Wait {
		return nil, nil
	}
	return &out, nil
}

func webhookMessagePath(webhookID model.Snowflake, token string, messageID, threadID model.Snowflake) string {
	path := "/webhooks/" + webhookID.String() + "/" + url.PathEscape(token) + "/messages/" + messageID.String()
	if threadID != 0 {
		path += "?thread_id=" + threadID.String()
	}
	return path
}

// WebhookMessage retrieves a message previously created by a webhook via
// GET /v1/webhooks/{webhook_id}/{token}/messages/{message_id}.
func (c *Client) WebhookMessage(ctx context.Context, webhookID model.Snowflake, token string, messageID, threadID model.Snowflake) (*model.Message, error) {
	if webhookID == 0 || messageID == 0 {
		return nil, ErrInvalidID
	}
	if err := validateWebhookToken(token); err != nil {
		return nil, err
	}
	var out model.Message
	err := c.doJSONWithAuth(
		ctx,
		http.MethodGet,
		"/webhooks/{webhook_id}/{token}/messages/{message_id}",
		webhookMessagePath(webhookID, token, messageID, threadID),
		webhookID.String(),
		nil,
		&out,
		requestAuth{mode: authWebhookToken, redactSecret: token},
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// WebhookMessageEdit edits a message previously created by a webhook via
// PATCH /v1/webhooks/{webhook_id}/{token}/messages/{message_id}.
func (c *Client) WebhookMessageEdit(ctx context.Context, webhookID model.Snowflake, token string, messageID model.Snowflake, params model.EditWebhookMessageParams) (*model.Message, error) {
	if webhookID == 0 || messageID == 0 {
		return nil, ErrInvalidID
	}
	if err := validateWebhookToken(token); err != nil {
		return nil, err
	}
	var out model.Message
	err := c.doJSONWithAuth(
		ctx,
		http.MethodPatch,
		"/webhooks/{webhook_id}/{token}/messages/{message_id}",
		webhookMessagePath(webhookID, token, messageID, params.ThreadID),
		webhookID.String(),
		params,
		&out,
		requestAuth{mode: authWebhookToken, redactSecret: token},
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// WebhookMessageDelete deletes a message previously created by a webhook via
// DELETE /v1/webhooks/{webhook_id}/{token}/messages/{message_id}.
func (c *Client) WebhookMessageDelete(ctx context.Context, webhookID model.Snowflake, token string, messageID, threadID model.Snowflake) error {
	if webhookID == 0 || messageID == 0 {
		return ErrInvalidID
	}
	if err := validateWebhookToken(token); err != nil {
		return err
	}
	return c.doJSONWithAuth(
		ctx,
		http.MethodDelete,
		"/webhooks/{webhook_id}/{token}/messages/{message_id}",
		webhookMessagePath(webhookID, token, messageID, threadID),
		webhookID.String(),
		nil,
		nil,
		requestAuth{mode: authWebhookToken, redactSecret: token},
	)
}
