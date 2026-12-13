package model

import "time"

// EmbedAuthor represents the author block of a Fluxer message embed.
type EmbedAuthor struct {
	Name         string  `json:"name"`
	URL          *string `json:"url,omitempty"`
	IconURL      *string `json:"icon_url,omitempty"`
	ProxyIconURL *string `json:"proxy_icon_url,omitempty"`
}

// EmbedFooter represents the footer block of a Fluxer message embed.
type EmbedFooter struct {
	Text         string  `json:"text"`
	IconURL      *string `json:"icon_url,omitempty"`
	ProxyIconURL *string `json:"proxy_icon_url,omitempty"`
}

// EmbedField represents a single field in a Fluxer message embed.
type EmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

// EmbedMedia represents an image, thumbnail, video, or audio resource in an embed.
type EmbedMedia struct {
	URL         string  `json:"url"`
	ProxyURL    *string `json:"proxy_url,omitempty"`
	ContentType *string `json:"content_type,omitempty"`
	Width       *int32  `json:"width,omitempty"`
	Height      *int32  `json:"height,omitempty"`
}

// Embed represents a Fluxer message embed (both RichEmbedRequest and
// MessageEmbedResponse).
type Embed struct {
	Type        string       `json:"type,omitempty"`
	URL         *string      `json:"url,omitempty"`
	Title       *string      `json:"title,omitempty"`
	Description *string      `json:"description,omitempty"`
	Color       *int32       `json:"color,omitempty"`
	Timestamp   *time.Time   `json:"timestamp,omitempty"`
	Author      *EmbedAuthor `json:"author,omitempty"`
	Footer      *EmbedFooter `json:"footer,omitempty"`
	Image       *EmbedMedia  `json:"image,omitempty"`
	Thumbnail   *EmbedMedia  `json:"thumbnail,omitempty"`
	Fields      []EmbedField `json:"fields,omitempty"`
}
