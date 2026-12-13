package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strconv"
	"strings"

	"github.com/maybeizen/goflux/discovery"
	"github.com/maybeizen/goflux/model"
)

// MaxMultipartFiles is the Fluxer OpenAPI maximum attachments array length.
const MaxMultipartFiles = 100

// ErrInvalidFile is returned when a File upload descriptor is invalid (missing
// name, unsafe characters, nil Reader, or exceeding MaxMultipartFiles).
var ErrInvalidFile = errors.New("rest: invalid file attachment")

// File describes a single file to stream in a `multipart/form-data` request.
//
// Reader ownership: the caller owns Reader and is responsible for closing it
// if it implements io.Closer.
//
// Replayability: if Reader implements io.Seeker, doMultipart records its
// starting offset and can safely replay the upload on a server-confirmed HTTP
// 429 retry. Non-seekable Readers are streamed once and never automatically
// retried.
type File struct {
	Name        string
	ContentType string
	Title       *string
	Description *string
	Spoiler     bool
	Flags       model.AttachmentFlags
	Reader      io.Reader
}

func hasControlChar(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] == 0x7f {
			return true
		}
	}
	return false
}

func validateFiles(files []File) error {
	if len(files) > MaxMultipartFiles {
		return fmt.Errorf("%w: %d files exceeds maximum %d", ErrInvalidFile, len(files), MaxMultipartFiles)
	}
	for i, f := range files {
		if f.Reader == nil {
			return fmt.Errorf("%w: file[%d] reader is nil", ErrInvalidFile, i)
		}
		name := f.effectiveName()
		if len(name) == 0 || len(name) > 255 || strings.ContainsAny(name, "/\\\"") || hasControlChar(name) {
			return fmt.Errorf("%w: file[%d] invalid filename %q", ErrInvalidFile, i, f.Name)
		}
		if hasControlChar(f.ContentType) {
			return fmt.Errorf("%w: file[%d] invalid content type", ErrInvalidFile, i)
		}
	}
	return nil
}

func (f File) effectiveName() string {
	if f.Spoiler && !strings.HasPrefix(f.Name, "SPOILER_") && f.Name != "" {
		return "SPOILER_" + f.Name
	}
	return f.Name
}

func (f File) effectiveContentType() string {
	if f.ContentType != "" {
		return f.ContentType
	}
	return "application/octet-stream"
}

func (f File) effectiveFlags() model.AttachmentFlags {
	flags := f.Flags
	if f.Spoiler {
		flags |= model.AttachmentFlagIsSpoiler
	}
	return flags
}

// buildAttachmentMetadata produces ClientAttachmentRequest entries indexed
// 0..len(files)-1 matching multipart fields `files[0]`..`files[n-1]`.
func buildAttachmentMetadata(files []File) []model.AttachmentMetadata {
	out := make([]model.AttachmentMetadata, len(files))
	for i, f := range files {
		out[i] = model.AttachmentMetadata{
			ID:          i,
			Filename:    f.effectiveName(),
			Title:       f.Title,
			Description: f.Description,
			ContentType: f.effectiveContentType(),
			Flags:       f.effectiveFlags(),
		}
	}
	return out
}

func recordSeekOffsets(files []File) ([]int64, bool) {
	offsets := make([]int64, len(files))
	for i, f := range files {
		s, ok := f.Reader.(io.Seeker)
		if !ok {
			return nil, false
		}
		pos, err := s.Seek(0, io.SeekCurrent)
		if err != nil {
			return nil, false
		}
		offsets[i] = pos
	}
	return offsets, true
}

func rewindFiles(files []File, offsets []int64) error {
	for i, f := range files {
		s := f.Reader.(io.Seeker)
		if _, err := s.Seek(offsets[i], io.SeekStart); err != nil {
			return fmt.Errorf("rest: rewind file[%d]: %w", i, err)
		}
	}
	return nil
}

func writeMultipartBody(mw *multipart.Writer, payload []byte, files []File) error {
	jsonHeader := make(textproto.MIMEHeader)
	jsonHeader.Set("Content-Disposition", `form-data; name="payload_json"`)
	jsonHeader.Set("Content-Type", "application/json")
	part, err := mw.CreatePart(jsonHeader)
	if err != nil {
		return err
	}
	if _, err := part.Write(payload); err != nil {
		return err
	}

	for i, f := range files {
		h := make(textproto.MIMEHeader)
		fieldName := "files[" + strconv.Itoa(i) + "]"
		h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, fieldName, f.effectiveName()))
		h.Set("Content-Type", f.effectiveContentType())
		fp, err := mw.CreatePart(h)
		if err != nil {
			return err
		}
		if _, err := io.Copy(fp, f.Reader); err != nil {
			return fmt.Errorf("rest: stream file[%d]: %w", i, err)
		}
	}
	return mw.Close()
}

// doMultipart streams payload_json and files as multipart/form-data through
// the shared REST client, rate limiter, auth, and bounded response reader.
func (c *Client) doMultipart(
	ctx context.Context,
	method string,
	routeTemplate string,
	resourcePath string,
	majorParam string,
	payloadObj any,
	files []File,
	dst any,
) error {
	return c.doMultipartWithAuth(ctx, method, routeTemplate, resourcePath, majorParam, payloadObj, files, dst, requestAuth{mode: authBot})
}

func (c *Client) doMultipartWithAuth(
	ctx context.Context,
	method string,
	routeTemplate string,
	resourcePath string,
	majorParam string,
	payloadObj any,
	files []File,
	dst any,
	auth requestAuth,
) error {
	if auth.mode == authBot && c.token == "" {
		return ErrEmptyToken
	}
	if err := validateFiles(files); err != nil {
		return err
	}
	payload, err := json.Marshal(payloadObj)
	if err != nil {
		return fmt.Errorf("rest: encode multipart payload: %w", err)
	}

	seekOffsets, replayable := recordSeekOffsets(files)
	routeKey := method + " " + routeTemplate
	fullURL := c.apiBaseURL + resourcePath

	for attempt := 0; ; attempt++ {
		if attempt > 0 {
			if err := rewindFiles(files, seekOffsets); err != nil {
				return err
			}
		}
		if err := c.limiter.Wait(ctx, routeKey, majorParam); err != nil {
			return err
		}

		pr, pw := io.Pipe()
		mw := multipart.NewWriter(pw)
		contentType := mw.FormDataContentType()

		writeDone := make(chan struct{})
		go func() {
			defer close(writeDone)
			_ = pw.CloseWithError(writeMultipartBody(mw, payload, files))
		}()

		req, err := http.NewRequestWithContext(ctx, method, fullURL, pr)
		if err != nil {
			_ = pr.Close()
			<-writeDone
			return fmt.Errorf("rest: build multipart request: %s", c.redactWith(err.Error(), auth.redactSecret))
		}
		if auth.mode == authBot {
			req.Header.Set("Authorization", "Bot "+c.token)
		}
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", c.userAgent)
		req.Header.Set("Content-Type", contentType)

		resp, doErr := c.httpClient.Do(req)
		_ = pr.Close()
		<-writeDone

		if doErr != nil {
			if errors.Is(doErr, context.Canceled) || errors.Is(doErr, context.DeadlineExceeded) || errors.Is(doErr, discovery.ErrInsecureScheme) {
				return c.redactURLError(doErr, auth.redactSecret)
			}
			return fmt.Errorf("rest: %s %s: %s", method, routeTemplate, c.redactWith(doErr.Error(), auth.redactSecret))
		}

		body, readErr := readBoundedBody(resp.Body, c.maxResponseBytes)
		if readErr != nil {
			return readErr
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			apiErr := model.DecodeAPIError(resp.StatusCode, body)
			c.limiter.Update(routeKey, majorParam, resp.StatusCode, resp.Header, apiErr.RetryAfter, apiErr.Global)
			if !replayable || attempt >= c.maxRateLimitRetries {
				return apiErr
			}
			continue
		}

		c.limiter.Update(routeKey, majorParam, resp.StatusCode, resp.Header, nil, false)

		if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
			return model.DecodeAPIError(resp.StatusCode, body)
		}

		if dst != nil && resp.StatusCode != http.StatusNoContent && len(bytes.TrimSpace(body)) > 0 {
			if err := json.Unmarshal(body, dst); err != nil {
				return fmt.Errorf("rest: decode %s %s response: %w", method, routeTemplate, err)
			}
		}
		return nil
	}
}
