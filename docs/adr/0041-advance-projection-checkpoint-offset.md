# 41. Advance a projection checkpoint offset without handling an event

Date: 2026-12-02

## Status

Accepted

- References [26. Event-stream based projection OCC][ADR-26]

## Context

A projection's checkpoint offset for a stream only advances when the engine
calls `ProjectionMessageHandler.HandleEvent()`.

Streams often contain events that a projection doesn't consume, and the engine
doesn't deliver those events to the handler. When the engine delivers the next
event that the handler does consume, `ProjectionEventScope.CheckpointOffset()`
is lower than that event's offset. The handler stores a checkpoint offset one
greater than the event's offset, which moves it past the skipped events in a
single step.

This only happens when there's a consumed event to deliver. Skipped events after
the last consumed event aren't reflected in the checkpoint offset, so when the
engine resumes consuming the stream, it reads them again. This happens on every
restart and every ownership change. In the worst case, a stream contains no
events that the projection consumes, its checkpoint offset stays at zero, and
the engine rescans the whole stream every time it resumes.

This is an optimization gap, not a correctness gap. The engine never delivers an
event the handler hasn't consumed, and OCC still guarantees that each event is
applied once.

## Decision

We will add an `AdvanceCheckpointOffset()` method to `ProjectionMessageHandler`,
which accepts a new `ProjectionAdvanceCheckpointOffsetScope`. The scope has the
same methods as `ProjectionEventScope`, except those that describe the event
itself:

- `RecordedAt()` returns the time at which the last skipped event occurred
- `StreamID()` returns the stream's ID
- `Offset()` returns the offset of the last skipped event
- `CheckpointOffset()` returns the checkpoint offset that the engine expects

The OCC semantics match `HandleEvent()`. If the engine and handler agree on
`CheckpointOffset()`, the handler atomically stores `Offset() + 1`. Otherwise,
it modifies nothing. Either way, it returns its checkpoint offset for the
stream, and a value other than `Offset() + 1` indicates an OCC conflict.

The engine guarantees that `Offset()` is never lower than `CheckpointOffset()`,
so this method only moves a checkpoint offset forward.

We will add a `NoAdvanceCheckpointOffsetBehavior` type that handlers can embed
when they don't support this method. Its implementation returns
`ErrNotSupported`, and the engine must not call the method again for a handler
that returns `ErrNotSupported`.

### Dismissed alternatives

We considered making `NoAdvanceCheckpointOffsetBehavior` a no-op, like
`NoCompactBehavior`. A handler that stores nothing can't satisfy the contract:
returning `CheckpointOffset()` reports an OCC conflict, and returning
`Offset() + 1` reports a write that never happened.

We considered allowing the engine to move a checkpoint offset backwards. Doing
so without changing the projection's data would apply events twice.
`Reset()` already moves offsets backwards, and clears the data at the same time.

## Consequences

Engines can record progress past events that a projection doesn't consume, so
they no longer read the same events again on restart and ownership change.
Engines aren't required to call the method.

A projection can use `RecordedAt()` to keep an "up to date as of" timestamp
current while the engine skips events.

Every existing projection implementation now requires an additional method.
[projectionkit]'s adaptors must implement it using the same OCC store as
`HandleEvent()`. Other handlers can embed `NoAdvanceCheckpointOffsetBehavior`.

[enginekit] and [testkit] need to support the new method, and engines that call
it must implement the new scope.

<!-- references -->

[ADR-26]: 0026-event-stream-based-projection-occ.md
[enginekit]: https://github.com/dogmatiq/enginekit
[projectionkit]: https://github.com/dogmatiq/projectionkit
[testkit]: https://github.com/dogmatiq/testkit
