# 41. Advance a projection checkpoint offset without handling an event

Date: 2026-12-02

## Status

Accepted

- References [26. Event-stream based projection OCC][ADR-26]

## Context

A projection's checkpoint offset for a stream only advances when the engine
calls `ProjectionMessageHandler.HandleEvent()`. The engine has no way to tell
the handler to advance its offset past events that the handler doesn't consume.

When the engine calls `HandleEvent()`, it can already skip over events that the
handler doesn't consume, because `ProjectionEventScope.CheckpointOffset()` may
be lower than the offset of the event being handled. But nothing records that
the engine skipped the events after the last one the handler consumed. The
handler's stored offset stays just past that event, so when the engine resumes
consuming the stream, it reads the same irrelevant events again. This happens on
every restart and every ownership change. In the worst case, a stream contains
no events that the projection handles, its checkpoint offset stays at zero, and
the engine rescans the whole stream every time it resumes.

This is an optimization gap, not a correctness gap. The engine never delivers
an event the handler hasn't consumed, and OCC still guarantees that each event
is applied once.

Adding a method to `ProjectionMessageHandler` after 1.0.0 would break every
implementation, so the decision needs to be made before 1.0.0.

## Decision

Add a required `AdvanceCheckpointOffset()` method to `ProjectionMessageHandler`:

```go
AdvanceCheckpointOffset(
    ctx context.Context,
    s ProjectionAdvanceCheckpointOffsetScope,
) (cp uint64, err error)
```

`ProjectionAdvanceCheckpointOffsetScope` exposes `RecordedAt()`, `StreamID()`,
`Offset()` and `CheckpointOffset()`, in addition to `HandlerScope`. It mirrors
`ProjectionEventScope`, without the event itself: `Offset()` and `RecordedAt()`
describe the last event that the engine skipped.

The engine guarantees that `Offset()` is never lower than `CheckpointOffset()`,
so the checkpoint offset only moves forward. Moving a checkpoint offset
backwards without changing the projection's data would apply events twice, and
`HandleEvent()` already only moves the offset forward. `Reset()` remains the way
to move an offset backwards, because it clears the data at the same time.

The OCC semantics match `HandleEvent()`. If the engine and handler agree on
`CheckpointOffset()`, the handler atomically stores `Offset() + 1`.
Otherwise, it modifies nothing. Either way, it returns its checkpoint offset
for the stream, and a value other than `Offset() + 1` signals an OCC
conflict. An error indicates some other problem.

`RecordedAt()` returns the time at which the last skipped event occurred, so a
projection can keep an "up to date as of" timestamp current while the engine
skips events.

Handlers that can't advance an offset this way embed
`NoAdvanceCheckpointOffsetBehavior`, whose method returns `ErrNotSupported`, as
`NoResetBehavior` does for `Reset()`. When the method returns
`ErrNotSupported`, the engine must not call it again for that handler. A helper
that silently does nothing can't satisfy the contract: returning
`CheckpointOffset()` reports an OCC conflict, and returning
`Offset() + 1` reports a write that never happened.

## Consequences

Engines can persist progress past events that a projection doesn't consume,
which removes redundant reads of event streams on restart and ownership change.
Engines aren't required to call the method.

Every `ProjectionMessageHandler` implementation must implement the method or
embed `NoAdvanceCheckpointOffsetBehavior`.
Handlers built on [projectionkit]'s adaptors get an implementation from the
adaptor, since advancing the offset uses the same OCC store as `HandleEvent()`.

The scope is an interface rather than plain arguments, so methods can be added
to it after 1.0.0 without breaking handlers. A candidate is whether the engine
has reached the head of the stream.

The name says that the offset only moves forward, and pairs with the existing
`CheckpointOffset()` getter. The scope is named after its method, following
`ProjectionCompactScope` and `ProjectionResetScope`.

<!-- references -->

[ADR-26]: 0026-event-stream-based-projection-occ.md
[projectionkit]: https://github.com/dogmatiq/projectionkit
