// Package gateway implements a standalone, race-safe Fluxer Gateway v1
// WebSocket client with explicit connection lifecycle management, heartbeats,
// sequence tracking, automatic reconnection, session resumption, continuous
// zstd-stream compression, and bounded raw dispatch payload delivery.
//
// Package gateway has no dependency on any high-level bot session facade or
// caching layer and uses Fluxer's verified v1 protocol (no Discord intents).
package gateway
