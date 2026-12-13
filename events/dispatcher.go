package events

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"runtime/debug"
	"sync"
	"sync/atomic"
)

const (
	// DefaultQueueSize is the default bounded event queue capacity.
	DefaultQueueSize = 256

	// DefaultWorkers is the default worker count (1 preserves strict arrival
	// order across handlers).
	DefaultWorkers = 1
)

// BackpressurePolicy controls how Dispatcher.Enqueue behaves when the bounded
// event queue is full.
type BackpressurePolicy int

const (
	// BackpressureBlock waits until queue space is available, ctx is cancelled,
	// or the dispatcher shuts down.
	BackpressureBlock BackpressurePolicy = iota

	// BackpressureDropNewest drops the incoming event immediately and returns
	// ErrQueueFull when the queue is full.
	BackpressureDropNewest
)

var (
	// ErrQueueFull is returned by Enqueue under BackpressureDropNewest when the
	// bounded queue has no available capacity.
	ErrQueueFull = errors.New("events: dispatcher queue full")

	// ErrDispatcherClosed is returned by Enqueue or Start when the dispatcher is
	// not running or has been shut down.
	ErrDispatcherClosed = errors.New("events: dispatcher closed")

	// ErrHandlerPanic is matched by errors.Is on *PanicError.
	ErrHandlerPanic = errors.New("events: handler panic")
)

// PanicError describes a recovered panic from a user event handler.
type PanicError struct {
	EventType string
	Value     any
	Stack     []byte
}

// Error returns a concise summary of the recovered panic.
func (e *PanicError) Error() string {
	return fmt.Sprintf("events: panic in %s handler: %v", e.EventType, e.Value)
}

// Is reports whether target matches ErrHandlerPanic.
func (e *PanicError) Is(target error) bool { return target == ErrHandlerPanic }

// ErrorHandler receives asynchronous dispatcher errors such as recovered
// handler panics.
type ErrorHandler func(err error)

// HandlerFunc is the low-level event callback executed by Dispatcher.
type HandlerFunc func(ctx context.Context, ev Event)

// DispatcherConfig configures a Dispatcher instance.
type DispatcherConfig struct {
	QueueSize            int
	Workers              int
	Backpressure         BackpressurePolicy
	DisablePanicRecovery bool
	ErrorHandler         ErrorHandler
}

type subscription struct {
	id    uint64
	fn    HandlerFunc
	once  bool
	fired atomic.Bool
}

// Dispatcher delivers decoded Event values to registered handlers using a
// bounded queue and configurable worker pool.
//
// Dispatcher is safe for concurrent registration, removal, enqueueing, and
// shutdown. Locks are never held while invoking user callbacks.
type Dispatcher struct {
	cfg DispatcherConfig

	subMu  sync.RWMutex
	nextID uint64
	subs   map[reflect.Type][]*subscription

	stateMu   sync.RWMutex
	started   bool
	closed    bool
	queue     chan Event
	stopCh    chan struct{}
	runCtx    context.Context
	runCancel context.CancelFunc
	wg        sync.WaitGroup
}

// NewDispatcher constructs a stopped Dispatcher with validated defaults.
// Call Start before Enqueue to begin processing events.
func NewDispatcher(cfg DispatcherConfig) *Dispatcher {
	if cfg.QueueSize <= 0 {
		cfg.QueueSize = DefaultQueueSize
	}
	if cfg.Workers <= 0 {
		cfg.Workers = DefaultWorkers
	}
	return &Dispatcher{
		cfg:   cfg,
		subs:  make(map[reflect.Type][]*subscription),
		queue: make(chan Event, cfg.QueueSize),
	}
}

// Start launches the dispatcher's worker goroutines. Calling Start on an
// already running dispatcher is a no-op. Calling Start after Shutdown returns
// ErrDispatcherClosed.
func (d *Dispatcher) Start() error {
	d.stateMu.Lock()
	defer d.stateMu.Unlock()
	if d.closed {
		return ErrDispatcherClosed
	}
	if d.started {
		return nil
	}
	d.started = true
	d.stopCh = make(chan struct{})
	d.runCtx, d.runCancel = context.WithCancel(context.Background())
	for range d.cfg.Workers {
		d.wg.Add(1)
		go d.worker()
	}
	return nil
}

// Shutdown stops accepting new events, drains queued events, and waits for
// active workers to exit or for ctx to expire. Shutdown is idempotent.
func (d *Dispatcher) Shutdown(ctx context.Context) error {
	d.stateMu.Lock()
	if d.closed {
		d.stateMu.Unlock()
		return nil
	}
	d.closed = true
	wasStarted := d.started
	if wasStarted {
		close(d.stopCh)
	}
	d.stateMu.Unlock()

	if !wasStarted {
		return nil
	}

	done := make(chan struct{})
	go func() {
		d.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		d.runCancel()
		return nil
	case <-ctx.Done():
		d.runCancel()
		return ctx.Err()
	}
}

// Add subscribes fn for events matching targetType (or all events when
// targetType is nil). When once is true, fn executes at most once even under
// concurrent event delivery. The returned closure removes the subscription and
// is safe to call multiple times or from inside a handler.
func (d *Dispatcher) Add(targetType reflect.Type, fn HandlerFunc, once bool) func() {
	if fn == nil {
		return func() {}
	}
	d.subMu.Lock()
	d.nextID++
	id := d.nextID
	sub := &subscription{id: id, fn: fn, once: once}
	d.subs[targetType] = append(d.subs[targetType], sub)
	d.subMu.Unlock()

	var removeOnce sync.Once
	return func() {
		removeOnce.Do(func() {
			d.remove(targetType, id)
		})
	}
}

var eventIface = reflect.TypeFor[Event]()

// AddHandler registers a persistent strongly typed handler for event type E.
// Registering E = Event subscribes to all events.
func AddHandler[E Event](d *Dispatcher, fn func(context.Context, E)) func() {
	if fn == nil {
		return func() {}
	}
	target := reflect.TypeFor[E]()
	if target == eventIface {
		target = nil
	}
	return d.Add(target, func(ctx context.Context, ev Event) {
		fn(ctx, ev.(E))
	}, false)
}

// AddHandlerOnce registers a one-time strongly typed handler for event type E.
// Registering E = Event subscribes to the next event of any type.
func AddHandlerOnce[E Event](d *Dispatcher, fn func(context.Context, E)) func() {
	if fn == nil {
		return func() {}
	}
	target := reflect.TypeFor[E]()
	if target == eventIface {
		target = nil
	}
	return d.Add(target, func(ctx context.Context, ev Event) {
		fn(ctx, ev.(E))
	}, true)
}

// Enqueue submits ev to the bounded dispatcher queue. A nil event is ignored.
func (d *Dispatcher) Enqueue(ctx context.Context, ev Event) error {
	if ev == nil {
		return nil
	}
	d.stateMu.RLock()
	if !d.started || d.closed {
		d.stateMu.RUnlock()
		return ErrDispatcherClosed
	}
	if d.cfg.Backpressure == BackpressureDropNewest {
		select {
		case d.queue <- ev:
			d.stateMu.RUnlock()
			return nil
		default:
			d.stateMu.RUnlock()
			return ErrQueueFull
		}
	}
	stopCh := d.stopCh
	d.stateMu.RUnlock()

	select {
	case <-stopCh:
		return ErrDispatcherClosed
	case <-ctx.Done():
		return ctx.Err()
	case d.queue <- ev:
		return nil
	}
}

func (d *Dispatcher) remove(targetType reflect.Type, id uint64) {
	d.subMu.Lock()
	defer d.subMu.Unlock()
	list := d.subs[targetType]
	for i, s := range list {
		if s.id == id {
			copy(list[i:], list[i+1:])
			list[len(list)-1] = nil
			list = list[:len(list)-1]
			if len(list) == 0 {
				delete(d.subs, targetType)
			} else {
				d.subs[targetType] = list
			}
			return
		}
	}
}

func (d *Dispatcher) worker() {
	defer d.wg.Done()
	for {
		select {
		case ev := <-d.queue:
			d.dispatch(d.runCtx, ev)
		case <-d.stopCh:
			for {
				select {
				case ev := <-d.queue:
					d.dispatch(d.runCtx, ev)
				default:
					return
				}
			}
		}
	}
}

func (d *Dispatcher) dispatch(ctx context.Context, ev Event) {
	evType := reflect.TypeOf(ev)

	d.subMu.RLock()
	exact := d.subs[evType]
	wildcard := d.subs[nil]
	total := len(exact) + len(wildcard)
	if total == 0 {
		d.subMu.RUnlock()
		return
	}
	snapshot := make([]struct {
		key reflect.Type
		sub *subscription
	}, 0, total)
	for _, s := range exact {
		snapshot = append(snapshot, struct {
			key reflect.Type
			sub *subscription
		}{key: evType, sub: s})
	}
	for _, s := range wildcard {
		snapshot = append(snapshot, struct {
			key reflect.Type
			sub *subscription
		}{key: nil, sub: s})
	}
	d.subMu.RUnlock()

	for _, item := range snapshot {
		if item.sub.once {
			if !item.sub.fired.CompareAndSwap(false, true) {
				continue
			}
			d.remove(item.key, item.sub.id)
		}
		d.invoke(ctx, item.sub.fn, ev)
	}
}

func (d *Dispatcher) invoke(ctx context.Context, fn HandlerFunc, ev Event) {
	if !d.cfg.DisablePanicRecovery {
		defer func() {
			if r := recover(); r != nil && d.cfg.ErrorHandler != nil {
				d.cfg.ErrorHandler(&PanicError{
					EventType: ev.EventType(),
					Value:     r,
					Stack:     debug.Stack(),
				})
			}
		}()
	}
	fn(ctx, ev)
}
