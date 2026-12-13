package rest

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/maybeizen/goflux/model"
)

// GuildAuditLogs retrieves guild audit log entries via
// GET /v1/guilds/{guild_id}/audit-logs.
func (c *Client) GuildAuditLogs(ctx context.Context, guildID model.Snowflake, params model.ListAuditLogsParams) (*model.AuditLog, error) {
	if guildID == 0 {
		return nil, ErrInvalidID
	}
	if params.Limit < 0 || params.Limit > 100 {
		return nil, fmt.Errorf("rest: audit log limit %d out of range [1, 100]", params.Limit)
	}
	q := url.Values{}
	if params.Limit > 0 {
		q.Set("limit", strconv.Itoa(params.Limit))
	}
	if params.Before != 0 {
		q.Set("before", params.Before.String())
	}
	if params.After != 0 {
		q.Set("after", params.After.String())
	}
	if params.UserID != 0 {
		q.Set("user_id", params.UserID.String())
	}
	if actionType, ok := params.ActionType.Value(); ok {
		q.Set("action_type", strconv.FormatInt(int64(actionType), 10))
	}
	path := "/guilds/" + guildID.String() + "/audit-logs"
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var out model.AuditLog
	err := c.doJSON(
		ctx,
		http.MethodGet,
		"/guilds/{guild_id}/audit-logs",
		path,
		guildID.String(),
		nil,
		&out,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}
