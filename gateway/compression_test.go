package gateway_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/maybeizen/goflux/gateway"
)

func TestZstdStreamCodecContinuousAndFragmented(t *testing.T) {
	serverCodec := gateway.NewZstdStreamCodec(0)
	defer serverCodec.Close()

	// Limit 100 bytes exercises boundedReader slicing and decompression-bomb rejection.
	clientCodec := gateway.NewZstdStreamCodec(100)
	defer clientCodec.Close()

	msgs := []string{
		`{"op":10,"d":{"heartbeat_interval":41250}}`,
		`{"op":0,"s":1,"t":"READY","d":{"session_id":"sess-1"}}`,
		`{"op":11}`,
	}

	var frames [][]byte
	for i, m := range msgs {
		compressed, err := serverCodec.Compress([]byte(m))
		if err != nil {
			t.Fatalf("Compress[%d]: %v", i, err)
		}
		if i == 1 && len(compressed) > 4 {
			mid := len(compressed) / 2
			frames = append(frames, compressed[:mid], compressed[mid:])
		} else {
			frames = append(frames, compressed)
		}
	}

	idx := 0
	readFrame := func(context.Context) ([]byte, error) {
		if idx >= len(frames) {
			return nil, io.EOF
		}
		f := frames[idx]
		idx++
		return f, nil
	}

	for i, want := range msgs {
		got, err := clientCodec.NextPayload(context.Background(), readFrame)
		if err != nil || string(got) != want {
			t.Fatalf("NextPayload[%d] = (%q, %v), want %q", i, got, err, want)
		}
	}

	// Decompression bomb protection (small compressed payload expanding > 128 bytes).
	bigJSON := `{"d":"` + strings.Repeat("A", 2000) + `"}`
	bomb, err := serverCodec.Compress([]byte(bigJSON))
	if err != nil {
		t.Fatalf("Compress bomb: %v", err)
	}
	frames = [][]byte{bomb}
	idx = 0
	if _, err := clientCodec.NextPayload(context.Background(), readFrame); !errors.Is(err, gateway.ErrDecompressedTooLarge) {
		t.Fatalf("bomb err = %v, want ErrDecompressedTooLarge", err)
	}

	// CloseError passthrough from underlying transport.
	closeCodec := gateway.NewZstdStreamCodec(1024)
	defer closeCodec.Close()
	if _, err := closeCodec.NextPayload(context.Background(), func(context.Context) ([]byte, error) {
		return nil, &gateway.CloseError{Code: gateway.CloseSessionTimeout}
	}); !errors.Is(err, &gateway.CloseError{Code: gateway.CloseSessionTimeout}) {
		t.Fatalf("close passthrough err = %v", err)
	}

	// Malformed zstd bytes return error on a fresh decoder.
	badCodec := gateway.NewZstdStreamCodec(1024)
	defer badCodec.Close()
	sentBad := false
	if _, err := badCodec.NextPayload(context.Background(), func(context.Context) ([]byte, error) {
		if sentBad {
			return nil, io.EOF
		}
		sentBad = true
		return []byte{0xff, 0x00, 0xde, 0xad, 0xbe, 0xef}, nil
	}); err == nil {
		t.Fatal("expected error for malformed zstd frame")
	}

	// Compress oversized plaintext rejected.
	if _, err := clientCodec.Compress(bytes.Repeat([]byte("x"), gateway.MaxClientFrameBytes+1)); !errors.Is(err, gateway.ErrFrameTooLarge) {
		t.Fatalf("oversized compress err = %v, want ErrFrameTooLarge", err)
	}

	// Incompressible 16,384-byte payload expands past MaxClientFrameBytes on wire.
	incompressible := make([]byte, gateway.MaxClientFrameBytes)
	_, _ = rand.Read(incompressible)
	if _, err := serverCodec.Compress(incompressible); !errors.Is(err, gateway.ErrFrameTooLarge) {
		t.Fatalf("incompressible frame err = %v, want ErrFrameTooLarge", err)
	}

	// Compressing after Close returns error.
	closedCodec := gateway.NewZstdStreamCodec(1024)
	closedCodec.Close()
	if _, err := closedCodec.Compress([]byte(`{"op":1,"d":null}`)); err == nil {
		t.Fatal("expected error compressing on closed codec")
	}
}

func FuzzZstdDecompress(f *testing.F) {
	f.Add([]byte{0x28, 0xb5, 0x2f, 0xfd})
	f.Add([]byte("not-zstd"))
	f.Fuzz(func(t *testing.T, frame []byte) {
		codec := gateway.NewZstdStreamCodec(4096)
		defer codec.Close()
		done := false
		_, _ = codec.NextPayload(context.Background(), func(context.Context) ([]byte, error) {
			if done {
				return nil, io.EOF
			}
			done = true
			return frame, nil
		})
	})
}
