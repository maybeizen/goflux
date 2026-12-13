package gateway

import (
	"sync"
	"time"
)

// State represents the explicit lifecycle state of a Gateway Client.
type State int

const (
	StateDisconnected State = iota
	StateConnecting
	StateHandshaking
	StateIdentifying
	StateResuming
	StateReady
	StateReconnecting
	StateClosing
)

// String returns a human-readable name for the lifecycle state.
func (s State) String() string {
	switch s {
	case StateDisconnected:
		return "disconnected"
	case StateConnecting:
		return "connecting"
	case StateHandshaking:
		return "handshaking"
	case StateIdentifying:
		return "identifying"
	case StateResuming:
		return "resuming"
	case StateReady:
		return "ready"
	case StateReconnecting:
		return "reconnecting"
	case StateClosing:
		return "closing"
	default:
		return "unknown"
	}
}

// SessionSnapshot is an immutable, concurrency-safe point-in-time view of the
// Gateway client's connection and session state.
type SessionSnapshot struct {
	State            State
	SessionID        string
	ResumeGatewayURL string
	Sequence         int64
	HasSequence      bool
	Generation       uint64
	HeartbeatLatency time.Duration
	LastHeartbeatACK time.Time
}

// sessionState synchronizes Gateway lifecycle and sequence metadata across
// reader, heartbeat, dispatch, and caller goroutines.
type sessionState struct {
	mu               sync.RWMutex
	state            State
	sessionID        string
	resumeGatewayURL string
	// ackedSeq is the last sequence processed/handed off to the dispatch queue;
	// Fluxer prunes its server replay buffer up to the sequence sent in Heartbeat.
	ackedSeq         int64
	hasSeq           bool
	generation       uint64
	lastHeartbeatSnt time.Time
	lastHeartbeatACK time.Time
	heartbeatLatency time.Duration
	awaitingACK      bool
}

func (s *sessionState) snapshot() SessionSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return SessionSnapshot{
		State:            s.state,
		SessionID:        s.sessionID,
		ResumeGatewayURL: s.resumeGatewayURL,
		Sequence:         s.ackedSeq,
		HasSequence:      s.hasSeq,
		Generation:       s.generation,
		HeartbeatLatency: s.heartbeatLatency,
		LastHeartbeatACK: s.lastHeartbeatACK,
	}
}

func (s *sessionState) setState(st State) {
	s.mu.Lock()
	s.state = st
	s.mu.Unlock()
}

func (s *sessionState) nextGeneration() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.generation++
	s.awaitingACK = false
	return s.generation
}

func (s *sessionState) setReady(sessionID, resumeURL string) {
	s.mu.Lock()
	s.sessionID = sessionID
	s.resumeGatewayURL = resumeURL
	s.state = StateReady
	s.mu.Unlock()
}

func (s *sessionState) clearSession() {
	s.mu.Lock()
	s.sessionID = ""
	s.resumeGatewayURL = ""
	s.ackedSeq = 0
	s.hasSeq = false
	s.awaitingACK = false
	s.mu.Unlock()
}

// advanceSeq records a newly processed Dispatch sequence number for the active
// session. Nil, non-advancing, or stale-session values never overwrite the
// current session's acknowledged sequence.
func (s *sessionState) advanceSeq(sessionID string, seq *int64) {
	if seq == nil {
		return
	}
	s.mu.Lock()
	if (sessionID == "" || s.sessionID == sessionID) && (!s.hasSeq || *seq > s.ackedSeq) {
		s.ackedSeq = *seq
		s.hasSeq = true
	}
	s.mu.Unlock()
}

func (s *sessionState) heartbeatSeq() any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.hasSeq {
		return nil
	}
	return s.ackedSeq
}

func (s *sessionState) resumeInfo() (sessionID, resumeURL string, seq int64, canResume bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.sessionID == "" || !s.hasSeq {
		return "", "", 0, false
	}
	return s.sessionID, s.resumeGatewayURL, s.ackedSeq, true
}

// markHeartbeatSent records a heartbeat send timestamp. It returns false if a
// previous heartbeat has not yet been acknowledged (indicating a missed ACK).
func (s *sessionState) markHeartbeatSent(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.awaitingACK {
		return false
	}
	s.awaitingACK = true
	s.lastHeartbeatSnt = now
	return true
}

func (s *sessionState) markHeartbeatACK(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.awaitingACK && !s.lastHeartbeatSnt.IsZero() {
		if lat := now.Sub(s.lastHeartbeatSnt); lat >= 0 {
			s.heartbeatLatency = lat
		}
	}
	s.awaitingACK = false
	s.lastHeartbeatACK = now
}
