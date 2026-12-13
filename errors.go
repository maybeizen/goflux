// Package goflux provides the high-level Client API for building event-driven
// Fluxer bots in Go.
//
// goflux composes the standalone discovery, rest, gateway, events, and model
// packages into a cohesive client with zero global mutable state. Advanced
// callers may continue importing rest, gateway, or events directly.
package goflux

import "errors"

var (
	// ErrEmptyToken is returned by New when the bot token is empty or contains
	// disallowed whitespace or control characters.
	ErrEmptyToken = errors.New("goflux: bot token must be non-empty and contain no control characters")

	// ErrAlreadyOpen is returned by Open when the client is already open.
	ErrAlreadyOpen = errors.New("goflux: client is already open")

	// ErrInvalidHandler is returned by AddHandler or AddHandlerOnce when the
	// supplied function does not match a supported handler signature.
	ErrInvalidHandler = errors.New("goflux: invalid event handler signature")

	// ErrRESTNotConfigured is returned when a REST convenience method is called
	// before a self-hosted instance has been discovered via Open.
	ErrRESTNotConfigured = errors.New("goflux: REST client not configured yet (call Open first)")
)
