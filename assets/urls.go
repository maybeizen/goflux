// Package assets provides pure, offline, instance-aware Fluxer media/CDN asset
// URL builders and bounded base64 data URI image encoding helpers.
//
// Package assets never performs network requests, never hardcodes Discord CDN
// hosts, and never attaches bot or webhook credentials to asset URLs.
package assets

import (
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/maybeizen/goflux/model"
)

// DefaultStaticCDNURL is Fluxer's hosted static asset origin. Self-hosted
// instances should supply their discovered `static_cdn` endpoint from
// discovery.ResolvedInstance.
const DefaultStaticCDNURL = "https://fluxerstatic.com"

var (
	// ErrInvalidBaseURL is returned when an asset CDN base URL is malformed or
	// uses an insecure scheme without opt-in.
	ErrInvalidBaseURL = errors.New("assets: invalid asset base URL")

	// ErrInvalidAsset is returned when a required resource ID or asset hash is
	// missing or contains path-breaking characters.
	ErrInvalidAsset = errors.New("assets: invalid asset identifier")

	// ErrInvalidFormat is returned when an unsupported image format is requested.
	ErrInvalidFormat = errors.New("assets: unsupported image format")

	// ErrInvalidSize is returned when a requested asset size is not a power of
	// two in [16, 4096].
	ErrInvalidSize = errors.New("assets: image size must be a power of two between 16 and 4096")
)

// Format identifies a supported Fluxer asset file extension.
type Format string

const (
	FormatAuto Format = ""
	FormatPNG  Format = "png"
	FormatJPG  Format = "jpg"
	FormatJPEG Format = "jpeg"
	FormatWEBP Format = "webp"
	FormatGIF  Format = "gif"
)

// URLOptions customizes the requested image format and pixel size.
type URLOptions struct {
	Format Format
	Size   int
}

// Builder constructs instance-scoped Fluxer asset URLs without network I/O.
type Builder struct {
	baseURL string
}

// NewBuilder validates baseURL (defaulting to DefaultStaticCDNURL when empty)
// and returns an immutable asset URL Builder. HTTPS is required unless
// allowInsecure is true.
func NewBuilder(baseURL string, allowInsecure bool) (*Builder, error) {
	raw := strings.TrimSpace(baseURL)
	if raw == "" {
		raw = DefaultStaticCDNURL
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || u.Host == "" || u.User != nil || u.Fragment != "" {
		return nil, fmt.Errorf("%w: %q", ErrInvalidBaseURL, baseURL)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && (scheme != "http" || !allowInsecure) {
		return nil, fmt.Errorf("%w: disallowed scheme %q", ErrInvalidBaseURL, u.Scheme)
	}
	u.Scheme = scheme
	u.RawQuery = ""
	u.ForceQuery = false
	cleaned := strings.TrimRight(u.String(), "/")
	return &Builder{baseURL: cleaned}, nil
}

// BaseURL returns the normalized asset base URL.
func (b *Builder) BaseURL() string { return b.baseURL }

// UserAvatarURL builds the URL for a user's custom avatar hash.
func (b *Builder) UserAvatarURL(userID model.Snowflake, avatarHash string, opts URLOptions) (string, error) {
	if userID == 0 || !isSafeHash(avatarHash) {
		return "", ErrInvalidAsset
	}
	return b.build("/avatars/"+userID.String()+"/"+url.PathEscape(avatarHash), strings.HasPrefix(avatarHash, "a_"), opts)
}

// GuildIconURL builds the URL for a guild's icon hash.
func (b *Builder) GuildIconURL(guildID model.Snowflake, iconHash string, opts URLOptions) (string, error) {
	if guildID == 0 || !isSafeHash(iconHash) {
		return "", ErrInvalidAsset
	}
	return b.build("/icons/"+guildID.String()+"/"+url.PathEscape(iconHash), strings.HasPrefix(iconHash, "a_"), opts)
}

// GuildBannerURL builds the URL for a guild's banner hash.
func (b *Builder) GuildBannerURL(guildID model.Snowflake, bannerHash string, opts URLOptions) (string, error) {
	if guildID == 0 || !isSafeHash(bannerHash) {
		return "", ErrInvalidAsset
	}
	return b.build("/banners/"+guildID.String()+"/"+url.PathEscape(bannerHash), strings.HasPrefix(bannerHash, "a_"), opts)
}

// EmojiURL builds the URL for a custom guild emoji.
func (b *Builder) EmojiURL(emojiID model.Snowflake, animated bool, opts URLOptions) (string, error) {
	if emojiID == 0 {
		return "", ErrInvalidAsset
	}
	return b.build("/emojis/"+emojiID.String(), animated, opts)
}

// StickerURL builds the URL for a custom guild sticker.
func (b *Builder) StickerURL(stickerID model.Snowflake, animated bool, opts URLOptions) (string, error) {
	if stickerID == 0 {
		return "", ErrInvalidAsset
	}
	return b.build("/stickers/"+stickerID.String(), animated, opts)
}

func (b *Builder) build(pathNoExt string, animated bool, opts URLOptions) (string, error) {
	ext := opts.Format
	if ext == FormatAuto {
		if animated {
			ext = FormatGIF
		} else {
			ext = FormatPNG
		}
	}
	switch ext {
	case FormatPNG, FormatJPG, FormatJPEG, FormatWEBP, FormatGIF:
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidFormat, ext)
	}
	if opts.Size != 0 {
		if opts.Size < 16 || opts.Size > 4096 || (opts.Size&(opts.Size-1)) != 0 {
			return "", fmt.Errorf("%w: %d", ErrInvalidSize, opts.Size)
		}
	}
	out := b.baseURL + pathNoExt + "." + string(ext)
	if opts.Size != 0 {
		out += "?size=" + strconv.Itoa(opts.Size)
	}
	return out, nil
}

func isSafeHash(h string) bool {
	if h == "" || h == "." || h == ".." || strings.ContainsAny(h, "/\\?#") {
		return false
	}
	for i := 0; i < len(h); i++ {
		if h[i] <= 0x20 || h[i] == 0x7f {
			return false
		}
	}
	return true
}
