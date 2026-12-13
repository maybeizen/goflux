package model

import (
	"encoding/json"
	"fmt"
)

// FieldError describes a single validation error in Fluxer's flat `errors`
// array returned on HTTP 400 INVALID_FORM_BODY responses.
type FieldError struct {
	Path    string `json:"path"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// APIError represents a structured HTTP error returned by a Fluxer instance.
// Fluxer error codes are stable strings (for example, "MISSING_PERMISSIONS" or
// "INVALID_FORM_BODY"), not Discord numeric error codes.
type APIError struct {
	StatusCode int          `json:"-"`
	Code       string       `json:"code"`
	Message    string       `json:"message"`
	Errors     []FieldError `json:"errors,omitempty"`
	RetryAfter *float64     `json:"retry_after,omitempty"`
	Global     bool         `json:"global,omitempty"`
}

// Error implements the error interface without exposing credentials or raw
// response bodies.
func (e *APIError) Error() string {
	code := e.Code
	if code == "" {
		code = "UNKNOWN_ERROR"
	}
	if len(e.Errors) > 0 {
		return fmt.Sprintf("fluxer api error %d (%s): %s (%d field errors)", e.StatusCode, code, e.Message, len(e.Errors))
	}
	if e.Message != "" {
		return fmt.Sprintf("fluxer api error %d (%s): %s", e.StatusCode, code, e.Message)
	}
	return fmt.Sprintf("fluxer api error %d (%s)", e.StatusCode, code)
}

// Is allows errors.Is matching against another *APIError by non-empty Code
// and/or non-zero StatusCode.
func (e *APIError) Is(target error) bool {
	t, ok := target.(*APIError)
	if !ok || t == nil {
		return false
	}
	if t.Code != "" && e.Code != t.Code {
		return false
	}
	if t.StatusCode != 0 && e.StatusCode != t.StatusCode {
		return false
	}
	return t.Code != "" || t.StatusCode != 0
}

// DecodeAPIError parses a Fluxer HTTP error response body into an *APIError.
// If body is empty or not valid JSON, it returns an *APIError populated with
// statusCode and Code "UNKNOWN_ERROR".
func DecodeAPIError(statusCode int, body []byte) *APIError {
	apiErr := &APIError{StatusCode: statusCode}
	if len(body) > 0 {
		_ = json.Unmarshal(body, apiErr)
	}
	if apiErr.Code == "" {
		apiErr.Code = "UNKNOWN_ERROR"
	}
	return apiErr
}
