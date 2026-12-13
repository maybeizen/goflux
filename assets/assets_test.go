package assets_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/maybeizen/goflux/assets"
)

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("disk read failed") }

func TestAssetBuilderURLs(t *testing.T) {
	// Default hosted builder.
	b, err := assets.NewBuilder("", false)
	if err != nil || b.BaseURL() != assets.DefaultStaticCDNURL {
		t.Fatalf("NewBuilder default = %v, %v", b, err)
	}

	// Custom self-hosted builder with http opt-in.
	custom, err := assets.NewBuilder("http://localhost:9000/cdn/", true)
	if err != nil || custom.BaseURL() != "http://localhost:9000/cdn" {
		t.Fatalf("NewBuilder custom = %v, %v", custom, err)
	}

	// Invalid base URLs rejected.
	for _, raw := range []string{"://bad", "https://user:pass@cdn.example", "https://cdn.example#frag", "http://cdn.example"} {
		if _, err := assets.NewBuilder(raw, false); !errors.Is(err, assets.ErrInvalidBaseURL) {
			t.Fatalf("NewBuilder(%q) = %v, want ErrInvalidBaseURL", raw, err)
		}
	}

	// User avatar (static + animated + explicit size).
	u1, err := b.UserAvatarURL(100, "hash123", assets.URLOptions{Format: assets.FormatWEBP, Size: 256})
	if err != nil || u1 != assets.DefaultStaticCDNURL+"/avatars/100/hash123.webp?size=256" {
		t.Fatalf("UserAvatarURL = %q, %v", u1, err)
	}
	u2, err := b.UserAvatarURL(100, "a_anim", assets.URLOptions{})
	if err != nil || u2 != assets.DefaultStaticCDNURL+"/avatars/100/a_anim.gif" {
		t.Fatalf("animated UserAvatarURL = %q, %v", u2, err)
	}
	if _, err := b.UserAvatarURL(0, "hash", assets.URLOptions{}); !errors.Is(err, assets.ErrInvalidAsset) {
		t.Fatalf("UserAvatarURL(0) = %v", err)
	}
	if _, err := b.UserAvatarURL(100, "bad\nhash", assets.URLOptions{}); !errors.Is(err, assets.ErrInvalidAsset) {
		t.Fatalf("UserAvatarURL(ctrl) = %v", err)
	}

	// Guild icon & banner.
	if u, err := custom.GuildIconURL(200, "icon1", assets.URLOptions{}); err != nil || u != "http://localhost:9000/cdn/icons/200/icon1.png" {
		t.Fatalf("GuildIconURL = %q, %v", u, err)
	}
	if _, err := custom.GuildIconURL(200, "../evil", assets.URLOptions{}); !errors.Is(err, assets.ErrInvalidAsset) {
		t.Fatalf("GuildIconURL(traversal) = %v", err)
	}
	if u, err := custom.GuildBannerURL(200, "ban1", assets.URLOptions{Format: assets.FormatJPG}); err != nil || u != "http://localhost:9000/cdn/banners/200/ban1.jpg" {
		t.Fatalf("GuildBannerURL = %q, %v", u, err)
	}
	if _, err := custom.GuildBannerURL(0, "ban1", assets.URLOptions{}); !errors.Is(err, assets.ErrInvalidAsset) {
		t.Fatalf("GuildBannerURL(0) = %v", err)
	}

	// Emoji & sticker.
	if u, err := b.EmojiURL(300, true, assets.URLOptions{}); err != nil || u != assets.DefaultStaticCDNURL+"/emojis/300.gif" {
		t.Fatalf("EmojiURL = %q, %v", u, err)
	}
	if _, err := b.EmojiURL(0, false, assets.URLOptions{}); !errors.Is(err, assets.ErrInvalidAsset) {
		t.Fatalf("EmojiURL(0) = %v", err)
	}
	if u, err := b.StickerURL(400, false, assets.URLOptions{Size: 128}); err != nil || u != assets.DefaultStaticCDNURL+"/stickers/400.png?size=128" {
		t.Fatalf("StickerURL = %q, %v", u, err)
	}
	if _, err := b.StickerURL(0, false, assets.URLOptions{}); !errors.Is(err, assets.ErrInvalidAsset) {
		t.Fatalf("StickerURL(0) = %v", err)
	}

	// Invalid format and invalid non-power-of-two size.
	if _, err := b.EmojiURL(300, false, assets.URLOptions{Format: "bmp"}); !errors.Is(err, assets.ErrInvalidFormat) {
		t.Fatalf("invalid format = %v", err)
	}
	if _, err := b.EmojiURL(300, false, assets.URLOptions{Size: 100}); !errors.Is(err, assets.ErrInvalidSize) {
		t.Fatalf("invalid size = %v", err)
	}
}

func TestEncodeDataURI(t *testing.T) {
	// Minimal valid PNG header (8-byte PNG signature).
	pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 0}
	uri, err := assets.EncodeDataURI(bytes.NewReader(pngBytes), 0)
	if err != nil || !strings.HasPrefix(uri, "data:image/png;base64,") {
		t.Fatalf("EncodeDataURI(png) = %q, %v", uri, err)
	}

	// Reject nil, empty, reader error, oversized, and unsupported format.
	if _, err := assets.EncodeDataURI(nil, 1024); !errors.Is(err, assets.ErrUnsupportedImageFormat) {
		t.Fatalf("nil reader = %v", err)
	}
	if _, err := assets.EncodeDataURI(bytes.NewReader(nil), 1024); !errors.Is(err, assets.ErrUnsupportedImageFormat) {
		t.Fatalf("empty reader = %v", err)
	}
	if _, err := assets.EncodeDataURI(errReader{}, 1024); err == nil {
		t.Fatal("expected error from failing reader")
	}
	if _, err := assets.EncodeDataURI(bytes.NewReader(pngBytes), 4); !errors.Is(err, assets.ErrImageTooLarge) {
		t.Fatalf("oversized image = %v, want ErrImageTooLarge", err)
	}
	if _, err := assets.EncodeDataURI(strings.NewReader("plain text not an image"), 1024); !errors.Is(err, assets.ErrUnsupportedImageFormat) {
		t.Fatalf("unsupported format = %v, want ErrUnsupportedImageFormat", err)
	}
}
