package goflux

import (
	"context"
	"fmt"
	"reflect"

	"github.com/maybeizen/goflux/events"
)

var (
	clientPtrType = reflect.TypeFor[*Client]()
	contextType   = reflect.TypeFor[context.Context]()
	eventIface    = reflect.TypeFor[events.Event]()
)

// AddHandler registers a persistent event handler on Client and returns an
// idempotent removal closure.
//
// Supported handler signatures are:
//   - func(*goflux.Client, *events.<T>)
//   - func(context.Context, *goflux.Client, *events.<T>)
//   - func(*goflux.Client, events.Event)
//   - func(context.Context, *goflux.Client, events.Event)
//
// Handler signatures are validated once at registration time. Passing an
// unsupported value returns ErrInvalidHandler.
func (c *Client) AddHandler(fn any) (func(), error) {
	return c.registerDynamic(fn, false)
}

// AddHandlerOnce registers a one-time event handler on Client that executes at
// most once even under concurrent event delivery. It returns an idempotent
// removal closure.
func (c *Client) AddHandlerOnce(fn any) (func(), error) {
	return c.registerDynamic(fn, true)
}

// AddHandler registers a compile-time typed persistent event handler with zero
// reflection overhead during dispatch.
func AddHandler[E events.Event](c *Client, fn func(*Client, E)) func() {
	if fn == nil {
		return func() {}
	}
	target := reflect.TypeFor[E]()
	if target == eventIface {
		target = nil
	}
	return c.dispatcher.Add(target, func(_ context.Context, ev events.Event) {
		fn(c, ev.(E))
	}, false)
}

// AddHandlerOnce registers a compile-time typed one-time event handler with
// zero reflection overhead during dispatch.
func AddHandlerOnce[E events.Event](c *Client, fn func(*Client, E)) func() {
	if fn == nil {
		return func() {}
	}
	target := reflect.TypeFor[E]()
	if target == eventIface {
		target = nil
	}
	return c.dispatcher.Add(target, func(_ context.Context, ev events.Event) {
		fn(c, ev.(E))
	}, true)
}

func (c *Client) registerDynamic(fn any, once bool) (func(), error) {
	if fn == nil {
		return nil, fmt.Errorf("%w: handler is nil", ErrInvalidHandler)
	}
	rv := reflect.ValueOf(fn)
	rt := rv.Type()
	if rt.Kind() != reflect.Func || rv.IsNil() || rt.NumOut() != 0 {
		return nil, fmt.Errorf("%w: expected non-nil func with no return values, got %T", ErrInvalidHandler, fn)
	}

	var (
		hasCtx    bool
		eventType reflect.Type
	)
	switch rt.NumIn() {
	case 2:
		if rt.In(0) != clientPtrType {
			return nil, fmt.Errorf("%w: first parameter must be *goflux.Client, got %s", ErrInvalidHandler, rt.In(0))
		}
		eventType = rt.In(1)
	case 3:
		if rt.In(0) != contextType || rt.In(1) != clientPtrType {
			return nil, fmt.Errorf("%w: expected (context.Context, *goflux.Client, Event), got (%s, %s, %s)", ErrInvalidHandler, rt.In(0), rt.In(1), rt.In(2))
		}
		hasCtx = true
		eventType = rt.In(2)
	default:
		return nil, fmt.Errorf("%w: expected 2 or 3 parameters, got %d", ErrInvalidHandler, rt.NumIn())
	}

	if !eventType.Implements(eventIface) {
		return nil, fmt.Errorf("%w: event parameter %s does not implement events.Event", ErrInvalidHandler, eventType)
	}

	targetKey := eventType
	if eventType == eventIface {
		targetKey = nil
	}

	clientVal := reflect.ValueOf(c)
	wrapped := func(ctx context.Context, ev events.Event) {
		if hasCtx {
			rv.Call([]reflect.Value{reflect.ValueOf(ctx), clientVal, reflect.ValueOf(ev)})
			return
		}
		rv.Call([]reflect.Value{clientVal, reflect.ValueOf(ev)})
	}
	return c.dispatcher.Add(targetKey, wrapped, once), nil
}
