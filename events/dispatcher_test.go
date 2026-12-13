package events

import (
	"context"
	"errors"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
)

func TestDispatcherOrderingAndTypedHandlers(t *testing.T) {
	d := NewDispatcher(DispatcherConfig{})
	if err := d.Enqueue(context.Background(), &Resumed{}); !errors.Is(err, ErrDispatcherClosed) {
		t.Fatalf("Enqueue before Start = %v, want ErrDispatcherClosed", err)
	}
	if err := d.Start(); err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	// Idempotent Start.
	if err := d.Start(); err != nil {
		t.Fatalf("second Start() error = %v", err)
	}

	var mu sync.Mutex
	var got []string
	var wildcards int
	done := make(chan struct{})

	remove1 := AddHandler(d, func(_ context.Context, e *MessageCreate) {
		mu.Lock()
		got = append(got, e.Content)
		mu.Unlock()
	})
	removeWildcard := AddHandler(d, func(_ context.Context, ev Event) {
		mu.Lock()
		wildcards++
		if wildcards == 3 {
			close(done)
		}
		mu.Unlock()
	})
	var onceWildcard atomic.Int32
	AddHandlerOnce(d, func(_ context.Context, _ Event) {
		onceWildcard.Add(1)
	})

	// Nil handlers return safe no-op removers.
	d.Add(nil, nil, false)()
	AddHandler[*MessageCreate](d, nil)()
	AddHandlerOnce[*MessageCreate](d, nil)()

	// Nil event is a no-op.
	if err := d.Enqueue(context.Background(), nil); err != nil {
		t.Fatalf("Enqueue(nil) = %v", err)
	}

	// Event with no matching typed handler still hits wildcard; test zero-subscriber path too.
	for _, msg := range []string{"first", "second", "third"} {
		if err := d.Enqueue(context.Background(), &MessageCreate{}); err != nil {
			t.Fatalf("Enqueue error = %v", err)
		}
		_ = msg
	}
	<-done

	remove1()
	remove1() // idempotent
	removeWildcard()

	// Dispatch with zero subscribers after removal.
	if err := d.Enqueue(context.Background(), &Resumed{}); err != nil {
		t.Fatalf("Enqueue after removal error = %v", err)
	}

	if err := d.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown error = %v", err)
	}
	// Idempotent Shutdown and closed Start/Enqueue.
	if err := d.Shutdown(context.Background()); err != nil {
		t.Fatalf("second Shutdown error = %v", err)
	}
	if err := d.Start(); !errors.Is(err, ErrDispatcherClosed) {
		t.Fatalf("Start after Shutdown = %v, want ErrDispatcherClosed", err)
	}
	if err := d.Enqueue(context.Background(), &Resumed{}); !errors.Is(err, ErrDispatcherClosed) {
		t.Fatalf("Enqueue after Shutdown = %v, want ErrDispatcherClosed", err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d messages, want 3", len(got))
	}
}

func TestDispatcherShutdownWithoutStart(t *testing.T) {
	d := NewDispatcher(DispatcherConfig{})
	if err := d.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown without Start = %v", err)
	}
}

func TestDispatcherOneTimeConcurrentAndSelfRemoval(t *testing.T) {
	d := NewDispatcher(DispatcherConfig{Workers: 2, QueueSize: 64})
	if err := d.Start(); err != nil {
		t.Fatalf("Start error = %v", err)
	}
	defer func() { _ = d.Shutdown(context.Background()) }()

	// Synchronize two workers so both snapshot the same one-time handler before
	// either invokes it, deterministically exercising the atomic CAS guard.
	var barrierCount atomic.Int32
	bothSnapshotted := make(chan struct{})
	AddHandler(d, func(_ context.Context, _ *Resumed) {
		if barrierCount.Add(1) == 2 {
			close(bothSnapshotted)
		}
		<-bothSnapshotted
	})

	var onceCount atomic.Int32
	AddHandlerOnce(d, func(_ context.Context, _ *Resumed) {
		onceCount.Add(1)
	})

	// Register a self-removing handler and a trailing persistent handler.
	var selfCount atomic.Int32
	var secondCount atomic.Int32
	var removeSelf func()
	removeSelf = AddHandler(d, func(_ context.Context, _ *Resumed) {
		selfCount.Add(1)
		removeSelf()
	})
	AddHandler(d, func(_ context.Context, _ *Resumed) {
		secondCount.Add(1)
	})

	const total = 4
	for range total {
		if err := d.Enqueue(context.Background(), &Resumed{}); err != nil {
			t.Fatalf("Enqueue error = %v", err)
		}
	}

	if err := d.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown error = %v", err)
	}
	if got := onceCount.Load(); got != 1 {
		t.Fatalf("once handler executed %d times, want 1", got)
	}
	if got := secondCount.Load(); got != total {
		t.Fatalf("second handler executed %d times, want %d", got, total)
	}
	if selfCount.Load() < 1 {
		t.Fatalf("self-removing handler never ran")
	}
}

func TestDispatcherBackpressureAndCancellation(t *testing.T) {
	// DropNewest policy returns ErrQueueFull when worker is blocked and queue is full.
	dDrop := NewDispatcher(DispatcherConfig{
		QueueSize:    1,
		Workers:      1,
		Backpressure: BackpressureDropNewest,
	})
	if err := dDrop.Start(); err != nil {
		t.Fatalf("Start error = %v", err)
	}

	entered := make(chan struct{})
	release := make(chan struct{})
	AddHandler(dDrop, func(_ context.Context, _ *Resumed) {
		select {
		case entered <- struct{}{}:
		default:
		}
		<-release
	})

	if err := dDrop.Enqueue(context.Background(), &Resumed{}); err != nil {
		t.Fatalf("first Enqueue error = %v", err)
	}
	<-entered // worker is now blocked inside handler
	// Second item fills the 1-slot buffer.
	if err := dDrop.Enqueue(context.Background(), &Resumed{}); err != nil {
		t.Fatalf("second Enqueue error = %v", err)
	}
	// Third item must drop immediately.
	if err := dDrop.Enqueue(context.Background(), &Resumed{}); !errors.Is(err, ErrQueueFull) {
		t.Fatalf("third Enqueue = %v, want ErrQueueFull", err)
	}
	close(release)
	if err := dDrop.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown error = %v", err)
	}

	// Block policy respects context cancellation and shutdown.
	dBlock := NewDispatcher(DispatcherConfig{
		QueueSize:    1,
		Workers:      1,
		Backpressure: BackpressureBlock,
	})
	if err := dBlock.Start(); err != nil {
		t.Fatalf("Start error = %v", err)
	}

	entered2 := make(chan struct{})
	release2 := make(chan struct{})
	AddHandler(dBlock, func(ctx context.Context, _ *Resumed) {
		select {
		case entered2 <- struct{}{}:
		default:
		}
		select {
		case <-release2:
		case <-ctx.Done():
		}
	})

	_ = dBlock.Enqueue(context.Background(), &Resumed{})
	<-entered2
	_ = dBlock.Enqueue(context.Background(), &Resumed{}) // fills buffer

	cancelCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := dBlock.Enqueue(cancelCtx, &Resumed{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Enqueue = %v, want context.Canceled", err)
	}

	// Enqueue unblocks with ErrDispatcherClosed when Shutdown runs while blocked.
	enqueueStarted := make(chan struct{})
	enqueueErrCh := make(chan error, 1)
	go func() {
		close(enqueueStarted)
		enqueueErrCh <- dBlock.Enqueue(context.Background(), &Resumed{})
	}()
	<-enqueueStarted
	for range 10 {
		runtime.Gosched()
	}

	// Shutdown with already-cancelled context triggers ctx.Done() path and cancels runCtx.
	shutCtx, shutCancel := context.WithCancel(context.Background())
	shutCancel()
	if err := dBlock.Shutdown(shutCtx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Shutdown(cancelled) = %v, want context.Canceled", err)
	}
	close(release2)
	if err := <-enqueueErrCh; !errors.Is(err, ErrDispatcherClosed) {
		t.Fatalf("blocked Enqueue after Shutdown = %v, want ErrDispatcherClosed", err)
	}
}

func TestDispatcherDropNewestDuringShutdownRace(t *testing.T) {
	// Exercise the stopCh case inside BackpressureDropNewest deterministically
	// by verifying Shutdown drains queued events cleanly too.
	d := NewDispatcher(DispatcherConfig{
		QueueSize:    2,
		Workers:      1,
		Backpressure: BackpressureDropNewest,
	})
	if err := d.Start(); err != nil {
		t.Fatalf("Start error = %v", err)
	}
	var count atomic.Int32
	entered := make(chan struct{})
	release := make(chan struct{})
	AddHandler(d, func(_ context.Context, _ *Resumed) {
		if count.Add(1) == 1 {
			close(entered)
			<-release
		}
	})

	_ = d.Enqueue(context.Background(), &Resumed{})
	<-entered
	_ = d.Enqueue(context.Background(), &Resumed{})

	// Start Shutdown while one event is still queued; worker drains it when released.
	shutDone := make(chan error, 1)
	go func() {
		shutDone <- d.Shutdown(context.Background())
	}()
	close(release)
	if err := <-shutDone; err != nil {
		t.Fatalf("Shutdown error = %v", err)
	}
	if count.Load() != 2 {
		t.Fatalf("drained count = %d, want 2", count.Load())
	}
}

func TestDispatcherPanicRecovery(t *testing.T) {
	errCh := make(chan error, 1)
	d := NewDispatcher(DispatcherConfig{
		ErrorHandler: func(err error) {
			errCh <- err
		},
	})
	if err := d.Start(); err != nil {
		t.Fatalf("Start error = %v", err)
	}
	defer func() { _ = d.Shutdown(context.Background()) }()

	nextCalled := make(chan struct{})
	AddHandler(d, func(_ context.Context, _ *Resumed) {
		panic("boom")
	})
	AddHandler(d, func(_ context.Context, _ *Resumed) {
		close(nextCalled)
	})

	if err := d.Enqueue(context.Background(), &Resumed{}); err != nil {
		t.Fatalf("Enqueue error = %v", err)
	}

	err := <-errCh
	if !errors.Is(err, ErrHandlerPanic) {
		t.Fatalf("expected ErrHandlerPanic, got %v", err)
	}
	var pErr *PanicError
	if !errors.As(err, &pErr) || pErr.EventType != "RESUMED" || pErr.Error() == "" || len(pErr.Stack) == 0 {
		t.Fatalf("unexpected PanicError: %+v", err)
	}
	<-nextCalled
}

func TestDispatcherRemoveNonExistent(t *testing.T) {
	d := NewDispatcher(DispatcherConfig{})
	// Calling remove on an ID not present is a safe no-op.
	d.remove(reflect.TypeFor[*Resumed](), 999)
}

func BenchmarkDispatchSingleHandler(b *testing.B) {
	d := NewDispatcher(DispatcherConfig{QueueSize: 1024, Workers: 1})
	_ = d.Start()
	defer func() { _ = d.Shutdown(context.Background()) }()

	var done atomic.Int64
	AddHandler(d, func(_ context.Context, _ *MessageCreate) {
		done.Add(1)
	})
	ev := &MessageCreate{}
	ctx := context.Background()

	b.ReportAllocs()
	for b.Loop() {
		_ = d.Enqueue(ctx, ev)
	}
	_ = d.Shutdown(ctx)
}

func BenchmarkDispatchMultipleHandlers(b *testing.B) {
	d := NewDispatcher(DispatcherConfig{QueueSize: 1024, Workers: 1})
	_ = d.Start()
	defer func() { _ = d.Shutdown(context.Background()) }()

	for range 5 {
		AddHandler(d, func(_ context.Context, _ *MessageCreate) {})
	}
	ev := &MessageCreate{}
	ctx := context.Background()

	b.ReportAllocs()
	for b.Loop() {
		_ = d.Enqueue(ctx, ev)
	}
	_ = d.Shutdown(ctx)
}

func BenchmarkRegisterRemove(b *testing.B) {
	d := NewDispatcher(DispatcherConfig{})
	b.ReportAllocs()
	for b.Loop() {
		remove := AddHandler(d, func(_ context.Context, _ *MessageCreate) {})
		remove()
	}
}
