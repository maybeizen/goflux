package gateway

// Opcode identifies the type of a Fluxer Gateway v1 protocol frame.
// Unknown server opcodes are ignored for forward compatibility.
type Opcode int

// Documented Fluxer Gateway v1 opcodes (https://docs.fluxer.com/gateway/opcodes-and-close-codes/).
const (
	OpcodeDispatch                   Opcode = 0
	OpcodeHeartbeat                  Opcode = 1
	OpcodeIdentify                   Opcode = 2
	OpcodePresenceUpdate             Opcode = 3
	OpcodeVoiceStateUpdate           Opcode = 4
	OpcodeVoiceServerPing            Opcode = 5
	OpcodeResume                     Opcode = 6
	OpcodeReconnect                  Opcode = 7
	OpcodeRequestGuildMembers        Opcode = 8
	OpcodeInvalidSession             Opcode = 9
	OpcodeHello                      Opcode = 10
	OpcodeHeartbeatACK               Opcode = 11
	OpcodeGatewayError               Opcode = 12
	OpcodeVoiceSignal                Opcode = 13
	OpcodeLazyRequest                Opcode = 14
	OpcodeRequestGuildCounts         Opcode = 15
	OpcodeRequestChannelMemberCounts Opcode = 16
	OpcodeRequestForumUnreads        Opcode = 28
)
