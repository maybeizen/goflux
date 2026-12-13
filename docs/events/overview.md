# GoFlux Event System & High-Level `goflux.Client`

GoFlux separates low-level protocol packages (`discovery`, `rest`, `gateway`) from typed event decoding/dispatching (`events`) and the unified root facade (`goflux.Client`).

## Naming Convention (ADR 0007)

GoFlux intentionally names its primary high-level abstraction **`goflux.Client`** (constructed via `goflux.New(token, opts...)`) rather than `Session`. Protocol-level Fluxer Gateway session concepts (`SessionID`, session resumption, `SessionInvalidated`) retain the term "session".

## Architecture

```text
Developer Application
        |
        v
   goflux.Client
   ├── rest.Client          (HTTP API v1, rate limits, multipart uploads)
   ├── gateway.Client       (WebSocket v1, heartbeats, zstd-stream, reconnect/resume)
   ├── events.Registry      (dispatch name -> typed Go struct + RawEvent snapshot)
   └── events.Dispatcher    (bounded queue, worker pool, backpressure, panic recovery)
```

Dependency direction is strictly acyclic: `model` -> `events` -> root `goflux`. Neither `rest`, `gateway`, nor `events` imports root `goflux`.

## Gateway vs. Local Lifecycle Events

Every event implements `events.Event`:
- `EventType() string`
- `IsLocal() bool`

| Category | `IsLocal()` | Examples |
| --- | --- | --- |
| Fluxer Gateway Dispatches | `false` | `*events.Ready`, `*events.Resumed`, `*events.MessageCreate`, `*events.MessageUpdate`, `*events.MessageDelete`, `*events.MessageDeleteBulk`, `*events.ChannelCreate/Update/Delete`, `*events.ChannelPinsUpdate`, `*events.GuildCreate/Update/Delete`, `*events.GuildMemberAdd/Update/Remove`, `*events.GuildRoleCreate/Update/Delete`, `*events.MessageReactionAdd/Remove/RemoveAll/RemoveEmoji`, `*events.UserUpdate`, `*events.PresenceUpdate`, `*events.TypingStart` |
| Raw / Unknown Dispatches | `false` | `*events.RawEvent` (`Unknown: true` for unrecognized future Fluxer events) |
| Local Client Lifecycle | `true` | `*events.Connected`, `*events.Disconnected`, `*events.Reconnecting`, `*events.SessionInvalidated`, `*events.ClientClosed`, `*events.TerminalError` |

## Handler Registration

Two complementary APIs share the same bounded dispatcher:

1. **DiscordGo-style dynamic registration** (validated once at registration time):
   - `client.AddHandler(func(c *goflux.Client, e *events.MessageCreate) { ... })`
   - `client.AddHandler(func(ctx context.Context, c *goflux.Client, e *events.MessageCreate) { ... })`
   - `client.AddHandlerOnce(...)`
2. **Compile-time generic registration** (zero reflection overhead):
   - `goflux.AddHandler(client, func(c *goflux.Client, e *events.MessageCreate) { ... })`
   - `goflux.AddHandlerOnce(client, func(c *goflux.Client, e *events.Ready) { ... })`

Every registration returns an idempotent `func()` removal closure that is safe to call multiple times, concurrently, or from inside a handler.

## Ordering, Concurrency, Backpressure & Panic Recovery

- **Ordering:** `events.DefaultWorkers = 1` preserves strict arrival order across handlers. Setting `DispatcherConfig.Workers > 1` enables concurrent dispatch across events.
- **One-time handlers:** Guarded by an atomic compare-and-swap so concurrent matching events invoke a one-time handler at most once.
- **Lock safety:** Subscriptions are snapshotted under an `RWMutex` and released before any user callback runs.
- **Backpressure:** Bounded queue (`DefaultQueueSize = 256`). Default `BackpressureBlock` applies backpressure while respecting context cancellation and shutdown; `BackpressureDropNewest` drops excess events immediately and reports `events.ErrQueueFull` to `ErrorHandler`.
- **Panic recovery:** Enabled by default. Panics are recovered, wrapped in `*events.PanicError` (matching `events.ErrHandlerPanic`) with stack trace, and forwarded to `ErrorHandler` without crashing the Gateway connection or blocking sibling handlers.
- **Malformed & unknown events:** Unknown event names are delivered as `*events.RawEvent{Unknown: true}` with zero errors. Malformed JSON for known events reports `*events.DecodeError` (matching `events.ErrDecodeEvent`) to `ErrorHandler` and still delivers `*events.RawEvent` without terminating the Gateway connection.
