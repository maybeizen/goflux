package goflux_test

import (
	"context"
	"errors"
	"testing"

	"github.com/maybeizen/goflux"
	"github.com/maybeizen/goflux/events"
)

func TestHandlerValidation(t *testing.T) {
	c, err := goflux.New("test-token")
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var typedNil func(*goflux.Client, *events.Ready)
	invalid := []struct {
		name string
		fn   any
	}{
		{"nil", nil},
		{"typed nil func", typedNil},
		{"not a func", "hello"},
		{"returns value", func(*goflux.Client, *events.Ready) error { return nil }},
		{"wrong arity 1", func(*goflux.Client) {}},
		{"wrong arity 4", func(context.Context, *goflux.Client, *events.Ready, int) {}},
		{"wrong first param (2 args)", func(string, *events.Ready) {}},
		{"wrong first param (3 args)", func(string, *goflux.Client, *events.Ready) {}},
		{"wrong second param (3 args)", func(context.Context, string, *events.Ready) {}},
		{"non-Event param", func(*goflux.Client, string) {}},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := c.AddHandler(tc.fn); !errors.Is(err, goflux.ErrInvalidHandler) {
				t.Fatalf("AddHandler(%s) = %v, want ErrInvalidHandler", tc.name, err)
			}
			if _, err := c.AddHandlerOnce(tc.fn); !errors.Is(err, goflux.ErrInvalidHandler) {
				t.Fatalf("AddHandlerOnce(%s) = %v, want ErrInvalidHandler", tc.name, err)
			}
		})
	}

	// Valid dynamic signatures.
	r1, err := c.AddHandler(func(*goflux.Client, *events.Ready) {})
	if err != nil {
		t.Fatalf("AddHandler(2-arg) error: %v", err)
	}
	r2, err := c.AddHandler(func(context.Context, *goflux.Client, *events.MessageCreate) {})
	if err != nil {
		t.Fatalf("AddHandler(3-arg) error: %v", err)
	}
	r3, err := c.AddHandlerOnce(func(*goflux.Client, events.Event) {})
	if err != nil {
		t.Fatalf("AddHandlerOnce(wildcard) error: %v", err)
	}
	r1()
	r2()
	r3()

	// Compile-time generic registration helpers (including nil and wildcard).
	goflux.AddHandler[*events.Ready](c, nil)()
	goflux.AddHandlerOnce[*events.Ready](c, nil)()
	goflux.AddHandler(c, func(*goflux.Client, events.Event) {})()
	goflux.AddHandlerOnce(c, func(*goflux.Client, events.Event) {})()
	goflux.AddHandler(c, func(*goflux.Client, *events.Ready) {})()
	goflux.AddHandlerOnce(c, func(*goflux.Client, *events.Ready) {})()
}
