package assets

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// DefaultMaxImageBytes bounds memory usage when encoding images into Fluxer
// Base64ImageType data URIs (8 MiB).
const DefaultMaxImageBytes int64 = 8 << 20

var (
	// ErrImageTooLarge is returned when an image exceeds the configured byte limit.
	ErrImageTooLarge = errors.New("assets: image exceeds maximum byte limit")

	// ErrUnsupportedImageFormat is returned when an image is not a supported
	// Fluxer format (PNG, JPEG, GIF, or WebP).
	ErrUnsupportedImageFormat = errors.New("assets: unsupported image MIME type")
)

// EncodeDataURI reads up to maxBytes (defaulting to DefaultMaxImageBytes when
// <= 0) from r, sniffs the image content type (PNG, JPEG, GIF, WebP), and
// returns a Fluxer-compatible `data:<mime>;base64,<data>` URI string.
//
// The caller retains ownership of r and is responsible for closing it if it
// implements io.Closer.
func EncodeDataURI(r io.Reader, maxBytes int64) (string, error) {
	if r == nil {
		return "", fmt.Errorf("%w: nil reader", ErrUnsupportedImageFormat)
	}
	if maxBytes <= 0 {
		maxBytes = DefaultMaxImageBytes
	}
	data, err := io.ReadAll(io.LimitReader(r, maxBytes+1))
	if err != nil {
		return "", fmt.Errorf("assets: read image: %w", err)
	}
	if len(data) == 0 {
		return "", fmt.Errorf("%w: empty image", ErrUnsupportedImageFormat)
	}
	if int64(len(data)) > maxBytes {
		return "", fmt.Errorf("%w: limit %d bytes", ErrImageTooLarge, maxBytes)
	}

	mimeType := http.DetectContentType(data)
	switch mimeType {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
	default:
		return "", fmt.Errorf("%w: %s", ErrUnsupportedImageFormat, mimeType)
	}

	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(data), nil
}
