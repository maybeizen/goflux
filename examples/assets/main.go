// Command assets demonstrates constructing instance-aware Fluxer CDN asset URLs
// offline without network requests or credentials.
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/maybeizen/goflux/assets"
)

func main() {
	cdnBase := os.Getenv("FLUXER_STATIC_CDN_URL") // defaults to https://fluxerstatic.com when empty
	builder, err := assets.NewBuilder(cdnBase, os.Getenv("FLUXER_ALLOW_INSECURE") == "1")
	if err != nil {
		log.Fatalf("create asset builder: %v", err)
	}

	avatarURL, err := builder.UserAvatarURL(100, "a_animated_hash", assets.URLOptions{Size: 256})
	if err != nil {
		log.Fatalf("avatar URL: %v", err)
	}
	emojiURL, err := builder.EmojiURL(500, false, assets.URLOptions{Format: assets.FormatWEBP, Size: 128})
	if err != nil {
		log.Fatalf("emoji URL: %v", err)
	}
	stickerURL, err := builder.StickerURL(600, false, assets.URLOptions{})
	if err != nil {
		log.Fatalf("sticker URL: %v", err)
	}

	fmt.Println("Avatar: ", avatarURL)
	fmt.Println("Emoji:  ", emojiURL)
	fmt.Println("Sticker:", stickerURL)
}
