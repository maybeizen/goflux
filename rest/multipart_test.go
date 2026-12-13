package rest

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maybeizen/goflux/internal/testkit"
	"github.com/maybeizen/goflux/model"
)

type failReader struct{ err error }

func (f failReader) Read([]byte) (int, error) { return 0, f.err }

type failSeeker struct {
	*bytes.Reader
	failCurrent bool
	failStart   bool
}

func (f *failSeeker) Seek(offset int64, whence int) (int64, error) {
	if whence == io.SeekCurrent && f.failCurrent {
		return 0, errors.New("seek current failed")
	}
	if whence == io.SeekStart && f.failStart {
		return 0, errors.New("seek start failed")
	}
	return f.Reader.Seek(offset, whence)
}

func TestValidateFilesAndMultipartStreaming(t *testing.T) {
	// Validation edge cases.
	if err := validateFiles(make([]File, MaxMultipartFiles+1)); !errors.Is(err, ErrInvalidFile) {
		t.Fatalf("too many files err = %v, want ErrInvalidFile", err)
	}
	if err := validateFiles([]File{{Name: "a.txt", Reader: nil}}); !errors.Is(err, ErrInvalidFile) {
		t.Fatalf("nil reader err = %v, want ErrInvalidFile", err)
	}
	if err := validateFiles([]File{{Name: "../evil.txt", Reader: strings.NewReader("x")}}); !errors.Is(err, ErrInvalidFile) {
		t.Fatalf("slash filename err = %v, want ErrInvalidFile", err)
	}
	if err := validateFiles([]File{{Name: "nul\x00.txt", Reader: strings.NewReader("x")}}); !errors.Is(err, ErrInvalidFile) {
		t.Fatalf("nul filename err = %v, want ErrInvalidFile", err)
	}
	if err := validateFiles([]File{{Name: "a.txt", ContentType: "text/plain\r\nX-Inject: 1", Reader: strings.NewReader("x")}}); !errors.Is(err, ErrInvalidFile) {
		t.Fatalf("crlf content-type err = %v, want ErrInvalidFile", err)
	}
	if err := validateFiles([]File{{Name: "a.txt", ContentType: "text/plain\x00", Reader: strings.NewReader("x")}}); !errors.Is(err, ErrInvalidFile) {
		t.Fatalf("nul content-type err = %v, want ErrInvalidFile", err)
	}

	// Spoiler prefix & flags metadata.
	meta := buildAttachmentMetadata([]File{
		{Name: "secret.png", Spoiler: true, ContentType: "image/png", Reader: strings.NewReader("img")},
		{Name: "plain.bin", Reader: strings.NewReader("bin")},
	})
	if meta[0].Filename != "SPOILER_secret.png" || !meta[0].Flags.Has(model.AttachmentFlagIsSpoiler) {
		t.Fatalf("unexpected spoiler metadata: %+v", meta[0])
	}
	if meta[1].ContentType != "application/octet-stream" {
		t.Fatalf("default content type = %q", meta[1].ContentType)
	}

	// Full multipart streaming test against httptest server.
	var gotPayload string
	var gotFiles []string
	var gotFileNames []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || mediaType != "multipart/form-data" {
			t.Errorf("unexpected Content-Type: %q", r.Header.Get("Content-Type"))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mr := multipart.NewReader(r.Body, params["boundary"])
		for {
			part, err := mr.NextPart()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				t.Errorf("NextPart: %v", err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			b, _ := io.ReadAll(part)
			if part.FormName() == "payload_json" {
				gotPayload = string(b)
			} else {
				gotFiles = append(gotFiles, string(b))
				gotFileNames = append(gotFileNames, part.FileName())
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c, err := New(Config{
		Token:             "tok",
		APIBaseURL:        srv.URL,
		AllowInsecureHTTP: true,
		HTTPClient:        srv.Client(),
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var out struct {
		OK bool `json:"ok"`
	}
	err = c.doMultipart(context.Background(), http.MethodPost, "/channels/{id}/messages", "/channels/1/messages", "1",
		map[string]string{"content": "with files"},
		[]File{
			{Name: "one.txt", ContentType: "text/plain", Reader: strings.NewReader("first")},
			{Name: "two.txt", Spoiler: true, Reader: strings.NewReader("second")},
		},
		&out,
	)
	if err != nil || !out.OK {
		t.Fatalf("doMultipart = %v, out=%+v", err, out)
	}
	if !strings.Contains(gotPayload, `"content":"with files"`) {
		t.Fatalf("gotPayload = %q", gotPayload)
	}
	if len(gotFiles) != 2 || gotFiles[0] != "first" || gotFiles[1] != "second" {
		t.Fatalf("gotFiles = %v", gotFiles)
	}
	if gotFileNames[0] != "one.txt" || gotFileNames[1] != "SPOILER_two.txt" {
		t.Fatalf("gotFileNames = %v", gotFileNames)
	}
}

func TestDoMultipartRetriesAndErrorPaths(t *testing.T) {
	clk := testkit.NewFakeClock(time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC))

	t.Run("seekable file retries on 429 and rewinds cleanly", func(t *testing.T) {
		var attempts atomic.Int32
		var bodies []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := attempts.Add(1)
			raw, _ := io.ReadAll(r.Body)
			bodies = append(bodies, string(raw))
			if n == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"code":"RATE_LIMITED","retry_after":0.2}`))
				return
			}
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))
		defer srv.Close()

		c, _ := New(Config{
			Token:             "tok",
			APIBaseURL:        srv.URL,
			AllowInsecureHTTP: true,
			HTTPClient:        srv.Client(),
			Clock:             clk,
		})
		var out struct{ OK bool }
		done := make(chan error, 1)
		go func() {
			done <- c.doMultipart(context.Background(), http.MethodPost, "/up", "/up", "1",
				map[string]string{"a": "b"},
				[]File{{Name: "f.txt", Reader: bytes.NewReader([]byte("hello-seek"))}},
				&out,
			)
		}()
		<-clk.WaitNotifications()
		clk.Advance(200 * time.Millisecond)
		if err := <-done; err != nil || !out.OK {
			t.Fatalf("seekable 429 retry failed: err=%v out=%+v", err, out)
		}
		if attempts.Load() != 2 || !strings.Contains(bodies[1], "hello-seek") {
			t.Fatalf("attempts=%d second body missing rewound content", attempts.Load())
		}
	})

	t.Run("non-seekable stream is NOT retried on 429", func(t *testing.T) {
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"code":"RATE_LIMITED","retry_after":0.1}`))
		}))
		defer srv.Close()

		c, _ := New(Config{
			Token:             "tok",
			APIBaseURL:        srv.URL,
			AllowInsecureHTTP: true,
			HTTPClient:        srv.Client(),
			Clock:             clk,
		})
		nonSeekable := io.NopCloser(strings.NewReader("stream-only"))
		err := c.doMultipart(context.Background(), http.MethodPost, "/up2", "/up2", "2",
			map[string]string{"a": "b"},
			[]File{{Name: "f.txt", Reader: nonSeekable}},
			nil,
		)
		if !errors.Is(err, &model.APIError{StatusCode: 429, Code: "RATE_LIMITED"}) {
			t.Fatalf("err = %v, want 429 APIError", err)
		}
		if attempts.Load() != 1 {
			t.Fatalf("non-seekable attempts = %d, want 1", attempts.Load())
		}
	})

	t.Run("rewind failure on 429 retry surfaces error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"code":"RATE_LIMITED","retry_after":0.1}`))
		}))
		defer srv.Close()

		c, _ := New(Config{
			Token:             "tok",
			APIBaseURL:        srv.URL,
			AllowInsecureHTTP: true,
			HTTPClient:        srv.Client(),
			Clock:             clk,
		})
		fs := &failSeeker{Reader: bytes.NewReader([]byte("x")), failStart: true}
		err := c.doMultipart(context.Background(), http.MethodPost, "/up3", "/up3", "3",
			map[string]string{"a": "b"},
			[]File{{Name: "f.txt", Reader: fs}},
			nil,
		)
		if err == nil || !strings.Contains(err.Error(), "seek start failed") {
			t.Fatalf("err = %v, want seek start failed", err)
		}
	})

	t.Run("reader failure, seek-current failure, bad payload, bad status, bad json, big body, canceled", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = io.Copy(io.Discard, r.Body)
			switch r.URL.Path {
			case "/v1/err500":
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"code":"INTERNAL_ERROR"}`))
			case "/v1/badjson":
				_, _ = w.Write([]byte("{bad"))
			case "/v1/big":
				_, _ = w.Write([]byte(strings.Repeat("z", 64)))
			default:
				w.WriteHeader(http.StatusNoContent)
			}
		}))
		defer srv.Close()

		c, _ := New(Config{
			Token:             "secret-tok",
			APIBaseURL:        srv.URL,
			AllowInsecureHTTP: true,
			HTTPClient:        srv.Client(),
			MaxResponseBytes:  32,
		})

		// Invalid file.
		if err := c.doMultipart(context.Background(), http.MethodPost, "/ok", "/ok", "", map[string]string{}, []File{{Name: "", Reader: strings.NewReader("x")}}, nil); !errors.Is(err, ErrInvalidFile) {
			t.Fatalf("invalid file err = %v", err)
		}
		// Unmarshalable payload.
		if err := c.doMultipart(context.Background(), http.MethodPost, "/ok", "/ok", "", make(chan int), []File{{Name: "a.txt", Reader: strings.NewReader("x")}}, nil); err == nil {
			t.Fatal("expected marshal error")
		}
		// Reader failure while streaming.
		if err := c.doMultipart(context.Background(), http.MethodPost, "/ok", "/ok", "", map[string]string{}, []File{{Name: "a.txt", Reader: failReader{err: errors.New("disk read boom")}}}, nil); err == nil || !strings.Contains(err.Error(), "disk read boom") {
			t.Fatalf("reader failure err = %v", err)
		}
		// SeekCurrent failure marks non-replayable and still succeeds once.
		fsCurr := &failSeeker{Reader: bytes.NewReader([]byte("ok")), failCurrent: true}
		if err := c.doMultipart(context.Background(), http.MethodPost, "/ok", "/ok", "", map[string]string{}, []File{{Name: "a.txt", Reader: fsCurr}}, nil); err != nil {
			t.Fatalf("seek current fail should still upload once: %v", err)
		}
		// 500 APIError.
		if err := c.doMultipart(context.Background(), http.MethodPost, "/err500", "/err500", "", map[string]string{}, []File{{Name: "a.txt", Reader: strings.NewReader("x")}}, nil); !errors.Is(err, &model.APIError{StatusCode: 500, Code: "INTERNAL_ERROR"}) {
			t.Fatalf("err500 = %v", err)
		}
		// Bad response JSON.
		var dst map[string]any
		if err := c.doMultipart(context.Background(), http.MethodPost, "/badjson", "/badjson", "", map[string]string{}, []File{{Name: "a.txt", Reader: strings.NewReader("x")}}, &dst); err == nil {
			t.Fatal("expected decode error")
		}
		// Oversized response body.
		if err := c.doMultipart(context.Background(), http.MethodPost, "/big", "/big", "", map[string]string{}, []File{{Name: "a.txt", Reader: strings.NewReader("x")}}, nil); !errors.Is(err, ErrResponseTooLarge) {
			t.Fatalf("big err = %v, want ErrResponseTooLarge", err)
		}
		// Invalid HTTP method.
		if err := c.doMultipart(context.Background(), "BAD METHOD", "/ok", "/ok", "", map[string]string{}, []File{{Name: "a.txt", Reader: strings.NewReader("x")}}, nil); err == nil {
			t.Fatal("expected invalid method error")
		}
		// Canceled context before request.
		cctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := c.doMultipart(cctx, http.MethodPost, "/ok", "/ok", "", map[string]string{}, []File{{Name: "a.txt", Reader: strings.NewReader("x")}}, nil); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled err = %v", err)
		}
		// Canceled context during transport.
		rtCancel := rtFunc(func(r *http.Request) (*http.Response, error) {
			return nil, context.DeadlineExceeded
		})
		cCancel, _ := New(Config{Token: "tok", APIBaseURL: "https://fluxer.com/api", HTTPClient: &http.Client{Transport: rtCancel}})
		if err := cCancel.doMultipart(context.Background(), http.MethodPost, "/ok", "/ok", "", map[string]string{}, []File{{Name: "a.txt", Reader: strings.NewReader("x")}}, nil); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("transport deadline err = %v", err)
		}
		// writeMultipartBody deterministic write failure at each stage.
		for limit := 0; limit < 200; limit += 5 {
			fw := &limitWriter{remaining: limit}
			mw := multipart.NewWriter(fw)
			_ = writeMultipartBody(mw, []byte(`{"content":"abc"}`), []File{{Name: "a.txt", Reader: strings.NewReader("payload")}})
		}
	})
}

type limitWriter struct{ remaining int }

func (l *limitWriter) Write(p []byte) (int, error) {
	if l.remaining <= 0 {
		return 0, errors.New("write limit reached")
	}
	if len(p) > l.remaining {
		n := l.remaining
		l.remaining = 0
		return n, errors.New("write limit reached")
	}
	l.remaining -= len(p)
	return len(p), nil
}
