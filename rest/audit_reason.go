package rest

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"unicode/utf8"
)

// MaxAuditLogReasonLength is Fluxer's maximum rune length for X-Audit-Log-Reason.
const MaxAuditLogReasonLength = 512

// ErrInvalidAuditLogReason is returned when an X-Audit-Log-Reason header value
// contains control characters or exceeds MaxAuditLogReasonLength.
var ErrInvalidAuditLogReason = errors.New("rest: invalid audit log reason")

type auditLogReasonKey struct{}

// WithAuditLogReason returns a derived context carrying reason for Fluxer's
// X-Audit-Log-Reason HTTP header on write requests (POST/PUT/PATCH/DELETE).
// An empty reason clears any previously attached reason.
func WithAuditLogReason(ctx context.Context, reason string) context.Context {
	return context.WithValue(ctx, auditLogReasonKey{}, reason)
}

// AuditLogReasonFromContext extracts an audit log reason attached via
// WithAuditLogReason.
func AuditLogReasonFromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	v, ok := ctx.Value(auditLogReasonKey{}).(string)
	if !ok || v == "" {
		return "", false
	}
	return v, true
}

func encodeAuditLogReason(reason string) (string, error) {
	if utf8.RuneCountInString(reason) > MaxAuditLogReasonLength {
		return "", fmt.Errorf("%w: exceeds %d characters", ErrInvalidAuditLogReason, MaxAuditLogReasonLength)
	}
	for i := 0; i < len(reason); i++ {
		if reason[i] < 0x20 || reason[i] == 0x7f {
			return "", fmt.Errorf("%w: contains control character", ErrInvalidAuditLogReason)
		}
	}
	return url.PathEscape(reason), nil
}
