package model

// SessionStartLimit contains the session start rate-limit metadata returned by
// GET /v1/gateway/bot (GatewayBotResponse.session_start_limit).
type SessionStartLimit struct {
	Total          int `json:"total"`
	Remaining      int `json:"remaining"`
	ResetAfter     int `json:"reset_after"`
	MaxConcurrency int `json:"max_concurrency"`
}

// GatewayBot represents the response from GET /v1/gateway/bot
// (OpenAPI 3.1.0 GatewayBotResponse).
type GatewayBot struct {
	URL               string            `json:"url"`
	Shards            int               `json:"shards"`
	SessionStartLimit SessionStartLimit `json:"session_start_limit"`
}
