# 41. Advance a projection checkpoint offset without handling an event

Date: 2026-12-02

## Status

Accepted

- References [26. Event-stream based projection OCC][ADR-26]

## Context

A projection's checkpoint offset records how far through a stream it has got.
The offset only moves when the projection handles an event.

If the most recent events in a stream are ones the projection doesn't handle,
the engine reads past them, but the projection's offset stays where it was.
Next time the engine starts reading that stream, such as after a restart, it
reads the same events again. If a projection handles no events from a stream at
all, the engine reads the whole stream every time.

This wastes work, but doesn't produce wrong results.

## Decision

We will add an `AdvanceCheckpointOffset()` method to `ProjectionMessageHandler`.
The engine calls it to move the projection's offset past events that the
projection doesn't handle.

The method accepts a new `ProjectionAdvanceCheckpointOffsetScope`, which has the
same methods as `ProjectionEventScope` except `MessageID()`. `RecordedAt()` and
`Offset()` describe the last event that the engine skipped:

- `RecordedAt()` returns the time at which the last skipped event occurred
- `StreamID()` returns the stream's ID
- `Offset()` returns the offset of the last skipped event
- `CheckpointOffset()` returns the offset that the engine expects the projection
  to have stored

It works like `HandleEvent()`. If the projection's stored offset matches
`CheckpointOffset()`, the projection stores `Offset() + 1`. Otherwise, it
changes nothing. Either way, it returns its stored offset, and the engine
treats any value other than `Offset() + 1` as an OCC conflict.

`Offset()` is never lower than `CheckpointOffset()`, so the offset only ever
moves forward.

We will add a `NoAdvanceCheckpointOffsetBehavior` type for projections that
don't support this method. It returns `ErrNotSupported`, and the engine must
not call the method again for a projection that returns `ErrNotSupported`.

### Dismissed alternatives

We considered making `NoAdvanceCheckpointOffsetBehavior` do nothing, like
`NoCompactBehavior`. That can't work. Returning `CheckpointOffset()` reports a
conflict, and returning `Offset() + 1` claims a change that never happened.

We considered letting the engine move the offset backwards. Moving it backwards
without changing the projection's data would apply events twice. `Reset()`
already moves offsets backwards, and clears the data at the same time.

## Consequences

Engines don't need to read the same events again each time they start reading a
stream. Calling the method is optional.

A projection can use `RecordedAt()` to keep an "up to date as of" time current,
even when it isn't handling events.

Every projection needs the new method. [projectionkit]'s adaptors must implement
it, and other projections can embed `NoAdvanceCheckpointOffsetBehavior`.

[enginekit] and [testkit] need to support the new method, and engines that call
it must implement the new scope.

<!-- references -->

[ADR-26]: 0026-event-stream-based-projection-occ.md
[enginekit]: https://github.com/dogmatiq/enginekit
[projectionkit]: https://github.com/dogmatiq/projectionkit
[testkit]: https://github.com/dogmatiq/testkit
