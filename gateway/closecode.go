package gateway

// CloseCode is a WebSocket or Fluxer Gateway close status code.
type CloseCode int

// Documented Fluxer Gateway v1 close codes
// (https://docs.fluxer.com/gateway/opcodes-and-close-codes/).
const (
	CloseNormal               CloseCode = 1000
	CloseGoingAway            CloseCode = 1001
	CloseUnknownError         CloseCode = 4000
	CloseUnknownOpcode        CloseCode = 4001
	CloseDecodeError          CloseCode = 4002
	CloseNotAuthenticated     CloseCode = 4003
	CloseAuthenticationFailed CloseCode = 4004
	CloseAlreadyAuthenticated CloseCode = 4005
	CloseInvalidSequence      CloseCode = 4007
	CloseRateLimited          CloseCode = 4008
	CloseSessionTimeout       CloseCode = 4009
	CloseInvalidShard         CloseCode = 4010
	CloseShardingRequired     CloseCode = 4011
	CloseInvalidAPIVersion    CloseCode = 4012
	CloseAckBackpressure      CloseCode = 4013
)

// RecoveryAction classifies how the Gateway client should respond to a close
// code or connection failure.
type RecoveryAction int

const (
	// ActionResume reconnects and attempts OpcodeResume if session state exists.
	ActionResume RecoveryAction = iota
	// ActionReidentify clears session state, reconnects, and sends fresh Identify.
	ActionReidentify
	// ActionBackoffResume backs off before reconnecting/resuming (e.g. 4008).
	ActionBackoffResume
	// ActionFatal stops reconnecting and surfaces the error to the caller.
	ActionFatal
)

// ClassifyCloseCode returns the verified Fluxer recovery policy for code.
// Unknown close codes default conservatively to ActionResume with backoff.
func ClassifyCloseCode(code CloseCode) RecoveryAction {
	switch code {
	case CloseAuthenticationFailed,
		CloseInvalidShard,
		CloseShardingRequired,
		CloseInvalidAPIVersion,
		CloseUnknownOpcode,
		CloseDecodeError:
		return ActionFatal
	case CloseNormal,
		CloseGoingAway,
		CloseNotAuthenticated,
		CloseAlreadyAuthenticated,
		CloseInvalidSequence:
		return ActionReidentify
	case CloseRateLimited:
		return ActionBackoffResume
	case CloseUnknownError,
		CloseSessionTimeout,
		CloseAckBackpressure:
		return ActionResume
	default:
		return ActionResume
	}
}
