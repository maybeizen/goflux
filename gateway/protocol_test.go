package gateway_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/maybeizen/goflux/gateway"
)

func TestEnvelopeDecodeAndEncodeCommand(t *testing.T) {
	// Valid dispatch envelope with sequence and type.
	env, err := gateway.DecodeEnvelope([]byte(`{"op":0,"s":42,"t":"MESSAGE_CREATE","d":{"id":"1"}}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope error: %v", err)
	}
	if env.Op != gateway.OpcodeDispatch || env.Seq == nil || *env.Seq != 42 || env.Type != "MESSAGE_CREATE" {
		t.Fatalf("unexpected envelope: %+v", env)
	}

	// Missing op field fails.
	if _, err := gateway.DecodeEnvelope([]byte(`{"t":"READY"}`)); !errors.Is(err, gateway.ErrInvalidPayload) {
		t.Fatalf("missing op err = %v, want ErrInvalidPayload", err)
	}
	// Malformed JSON fails.
	if _, err := gateway.DecodeEnvelope([]byte(`{bad`)); !errors.Is(err, gateway.ErrInvalidPayload) {
		t.Fatalf("bad json err = %v, want ErrInvalidPayload", err)
	}

	// EncodeCommand with nil data (heartbeat null seq).
	hb, err := gateway.EncodeCommand(gateway.OpcodeHeartbeat, nil)
	if err != nil {
		t.Fatalf("EncodeCommand(nil) error: %v", err)
	}
	if string(hb) != `{"op":1,"d":null}` {
		t.Fatalf("heartbeat = %s, want {\"op\":1,\"d\":null}", hb)
	}

	// EncodeCommand with struct data.
	seq := int64(7)
	hbSeq, err := gateway.EncodeCommand(gateway.OpcodeHeartbeat, seq)
	if err != nil || string(hbSeq) != `{"op":1,"d":7}` {
		t.Fatalf("heartbeat seq = %s, %v", hbSeq, err)
	}

	// Unmarshalable data fails.
	if _, err := gateway.EncodeCommand(gateway.OpcodeIdentify, make(chan int)); err == nil {
		t.Fatal("expected marshal error for chan")
	}

	// Frame exceeding 16,384 bytes fails with ErrFrameTooLarge.
	huge := strings.Repeat("a", gateway.MaxClientFrameBytes)
	if _, err := gateway.EncodeCommand(gateway.OpcodePresenceUpdate, map[string]string{"status": huge}); !errors.Is(err, gateway.ErrFrameTooLarge) {
		t.Fatalf("huge frame err = %v, want ErrFrameTooLarge", err)
	}
}

func TestCloseCodeClassificationAndCloseError(t *testing.T) {
	cases := []struct {
		code gateway.CloseCode
		want gateway.RecoveryAction
	}{
		{gateway.CloseAuthenticationFailed, gateway.ActionFatal},
		{gateway.CloseInvalidShard, gateway.ActionFatal},
		{gateway.CloseShardingRequired, gateway.ActionFatal},
		{gateway.CloseInvalidAPIVersion, gateway.ActionFatal},
		{gateway.CloseUnknownOpcode, gateway.ActionFatal},
		{gateway.CloseDecodeError, gateway.ActionFatal},
		{gateway.CloseNormal, gateway.ActionReidentify},
		{gateway.CloseGoingAway, gateway.ActionReidentify},
		{gateway.CloseNotAuthenticated, gateway.ActionReidentify},
		{gateway.CloseAlreadyAuthenticated, gateway.ActionReidentify},
		{gateway.CloseInvalidSequence, gateway.ActionReidentify},
		{gateway.CloseRateLimited, gateway.ActionBackoffResume},
		{gateway.CloseUnknownError, gateway.ActionResume},
		{gateway.CloseSessionTimeout, gateway.ActionResume},
		{gateway.CloseAckBackpressure, gateway.ActionResume},
		{gateway.CloseCode(4999), gateway.ActionResume},
	}
	for _, tc := range cases {
		if got := gateway.ClassifyCloseCode(tc.code); got != tc.want {
			t.Fatalf("ClassifyCloseCode(%d) = %v, want %v", tc.code, got, tc.want)
		}
	}

	ce := &gateway.CloseError{Code: gateway.CloseAuthenticationFailed, Reason: "bad token"}
	if ce.Error() != "gateway: closed with code 4004: bad token" {
		t.Fatalf("CloseError.Error() = %q", ce.Error())
	}
	ceNoReason := &gateway.CloseError{Code: gateway.CloseSessionTimeout}
	if ceNoReason.Error() != "gateway: closed with code 4009" {
		t.Fatalf("CloseError(no reason) = %q", ceNoReason.Error())
	}
	if !errors.Is(ce, &gateway.CloseError{Code: gateway.CloseAuthenticationFailed}) {
		t.Fatal("expected errors.Is match by CloseCode")
	}
	if errors.Is(ce, &gateway.CloseError{Code: gateway.CloseUnknownError}) {
		t.Fatal("unexpected errors.Is match for different CloseCode")
	}
	if errors.Is(ce, errors.New("other")) {
		t.Fatal("unexpected errors.Is match for non-CloseError")
	}
}

func FuzzDecodeEnvelope(f *testing.F) {
	f.Add([]byte(`{"op":10,"d":{"heartbeat_interval":41250}}`))
	f.Add([]byte(`{"op":0,"s":1,"t":"READY","d":{}}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`not-json`))

	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = gateway.DecodeEnvelope(data)
	})
}
