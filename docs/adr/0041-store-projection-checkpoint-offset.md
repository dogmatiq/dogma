# 41. Store a projection checkpoint offset without handling an event

Date: 2026-12-02

## Status

Accepted

- References [26. Event-stream based projection OCC][ADR-26]

## Context

A projection's checkpoint offset for a stream only advances when the engine
calls `ProjectionMessageHandler.HandleEvent()`. The engine has no way to tell
the handler to store an offset beyond events that the handler doesn't consume.

When the engine calls `HandleEvent()`, it can already skip over events that the
handler doesn't consume, because `ProjectionEventScope.CheckpointOffset()` may
be lower than the offset of the event being handled. But nothing records that
the engine skipped the events after the last one the handler consumed. The
handler's stored offset stays just past that event, so when the engine resumes
consuming the stream, it reads the same irrelevant events again. This happens on every restart and
every ownership change. In the worst case, a stream contains no events that the
projection handles, its checkpoint offset stays at zero, and the engine rescans
the whole stream every time it resumes.

This is an optimization gap, not a correctness gap. The engine never delivers
an event the handler hasn't consumed, and OCC still guarantees that each event
is applied once.

Adding a method to `ProjectionMessageHandler` after 1.0.0 would break every
implementation, so the decision needs to be made before 1.0.0.

## Decision

Add a required `StoreCheckpointOffset()` method to `ProjectionMessageHandler`:

```go
StoreCheckpointOffset(
    ctx context.Context,
    s ProjectionStoreCheckpointScope,
) (cp uint64, err error)
```

`ProjectionStoreCheckpointScope` exposes `StreamID()`, `CheckpointOffset()`,
`NewCheckpointOffset()` and `RecordedAt()`, in addition to `HandlerScope`.

The OCC semantics match `HandleEvent()`. If the engine and handler agree on
`CheckpointOffset()`, the handler atomically stores `NewCheckpointOffset()`.
Otherwise, it modifies nothing. Either way, it returns its checkpoint offset
for the stream, and a value other than `NewCheckpointOffset()` signals an OCC
conflict. An error indicates some other problem.

`RecordedAt()` returns the time at which the last skipped event occurred, so a
projection can keep an "up to date as of" timestamp current while the engine
skips events.

Handlers that can't store an offset this way embed
`NoStoreCheckpointOffsetBehavior`, whose method returns `ErrNotSupported`, as
`NoResetBehavior` does for `Reset()`. When the method returns
`ErrNotSupported`, the engine must not call it again for that handler. A helper
that silently does nothing can't satisfy the contract: returning
`CheckpointOffset()` reports an OCC conflict, and returning
`NewCheckpointOffset()` reports a write that never happened.

## Consequences

Engines can persist progress past events that a projection doesn't consume,
which removes redundant reads of event streams on restart and ownership change.
Engines aren't required to call the method.

Every `ProjectionMessageHandler` implementation must implement the method or
embed `NoStoreCheckpointOffsetBehavior`.
Handlers built on [projectionkit]'s adaptors get an implementation from the
adaptor, since storing the offset uses the same OCC store as `HandleEvent()`.

The scope is an interface rather than plain arguments, so methods can be added
to it after 1.0.0 without breaking handlers. A candidate is whether the engine
has reached the head of the stream.

The name pairs with the existing `CheckpointOffset()` getter, and the scope is
named after its method, following `ProjectionCompactScope` and
`ProjectionResetScope`.

<!-- references -->

[ADR-26]: 0026-event-stream-based-projection-occ.md
[projectionkit]: https://github.com/dogmatiq/projectionkit
