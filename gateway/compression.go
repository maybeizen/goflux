package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/klauspost/compress/zstd"
)

// DefaultMaxDecompressedBytes caps decompressed Gateway payloads to protect
// against decompression bombs (16 MiB).
const DefaultMaxDecompressedBytes = 16 << 20

type frameSourceReader struct {
	ctx       context.Context
	readFrame func(context.Context) ([]byte, error)
	buf       []byte
}

func (r *frameSourceReader) Read(p []byte) (int, error) {
	for len(r.buf) == 0 {
		frame, err := r.readFrame(r.ctx)
		if err != nil {
			return 0, err
		}
		r.buf = frame
	}
	n := copy(p, r.buf)
	r.buf = r.buf[n:]
	return n, nil
}

type boundedReader struct {
	r         io.Reader
	remaining int
	exceeded  bool
}

func (b *boundedReader) Read(p []byte) (int, error) {
	if b.remaining <= 0 {
		b.exceeded = true
		return 0, ErrDecompressedTooLarge
	}
	if len(p) > b.remaining {
		p = p[:b.remaining]
	}
	n, err := b.r.Read(p)
	b.remaining -= n
	return n, err
}

// ZstdStreamCodec implements Fluxer's continuous connection-scoped Zstandard
// compression (`compress=zstd-stream&stream=1`). One codec instance must be
// created per WebSocket connection and closed/replaced on reconnect.
//
// NextPayload and Compress are synchronous and allocation-bounded; the Gateway
// reader exclusively calls NextPayload and the serialized writer exclusively
// calls Compress.
type ZstdStreamCodec struct {
	src                  *frameSourceReader
	dec                  *zstd.Decoder
	bounded              *boundedReader
	jsonDec              *json.Decoder
	maxDecompressedBytes int

	encBuf bytes.Buffer
	enc    *zstd.Encoder
}

// NewZstdStreamCodec initializes a persistent connection-scoped Zstandard
// stream encoder and decoder bounded by maxDecompressedBytes per JSON payload.
func NewZstdStreamCodec(maxDecompressedBytes int) *ZstdStreamCodec {
	if maxDecompressedBytes <= 0 {
		maxDecompressedBytes = DefaultMaxDecompressedBytes
	}
	src := &frameSourceReader{}
	// Options are fixed valid constants so NewReader/NewWriter cannot fail.
	dec, _ := zstd.NewReader(
		src,
		zstd.WithDecoderConcurrency(1),
		zstd.WithDecoderMaxWindow(8<<20),
	)
	bounded := &boundedReader{r: dec, remaining: maxDecompressedBytes}
	c := &ZstdStreamCodec{
		src:                  src,
		dec:                  dec,
		bounded:              bounded,
		jsonDec:              json.NewDecoder(bounded),
		maxDecompressedBytes: maxDecompressedBytes,
	}
	c.enc, _ = zstd.NewWriter(
		&c.encBuf,
		zstd.WithEncoderConcurrency(1),
		zstd.WithEncoderLevel(zstd.SpeedDefault),
	)
	return c
}

// NextPayload reads one complete JSON payload from the persistent Zstandard
// stream, pulling as many compressed binary frames from readFrame as needed
// (transparently reassembling fragmented frames) while enforcing
// maxDecompressedBytes.
func (c *ZstdStreamCodec) NextPayload(ctx context.Context, readFrame func(context.Context) ([]byte, error)) ([]byte, error) {
	c.src.ctx = ctx
	c.src.readFrame = readFrame
	c.bounded.remaining = c.maxDecompressedBytes
	c.bounded.exceeded = false

	var raw json.RawMessage
	if err := c.jsonDec.Decode(&raw); err != nil {
		if c.bounded.exceeded || errors.Is(err, ErrDecompressedTooLarge) {
			return nil, fmt.Errorf("%w (%d bytes)", ErrDecompressedTooLarge, c.maxDecompressedBytes)
		}
		var ce *CloseError
		if errors.As(err, &ce) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, err
		}
		return nil, fmt.Errorf("gateway: zstd decompress: %w", err)
	}
	return []byte(raw), nil
}

// Compress encodes and flushes one client-to-server JSON payload on the
// persistent Zstandard stream, enforcing Fluxer's 16,384-byte client frame cap.
func (c *ZstdStreamCodec) Compress(plain []byte) ([]byte, error) {
	if len(plain) > MaxClientFrameBytes {
		return nil, fmt.Errorf("%w: %d bytes exceeds %d", ErrFrameTooLarge, len(plain), MaxClientFrameBytes)
	}
	c.encBuf.Reset()
	_, err := c.enc.Write(plain)
	if err == nil {
		err = c.enc.Flush()
	}
	if err != nil {
		return nil, fmt.Errorf("gateway: zstd compress: %w", err)
	}
	if c.encBuf.Len() > MaxClientFrameBytes {
		return nil, fmt.Errorf("%w: compressed %d bytes exceeds %d", ErrFrameTooLarge, c.encBuf.Len(), MaxClientFrameBytes)
	}
	out := make([]byte, c.encBuf.Len())
	copy(out, c.encBuf.Bytes())
	return out, nil
}

// Close releases the underlying Zstandard encoder and decoder resources.
func (c *ZstdStreamCodec) Close() {
	c.dec.Close()
	_ = c.enc.Close()
}
