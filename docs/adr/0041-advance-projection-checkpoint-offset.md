# 41. Advancing projection checkpoint offsets

Date: 2026-12-02

## Status

Accepted

- References [26. Event-stream based projection OCC][ADR-26]

## Context

A projection's checkpoint offset records how far through a stream it has got.
The offset only moves when the projection handles an event.

If the most recent events in a stream are ones the projection doesn't handle,
the engine reads past them, but the projection's offset stays where it was. Next
time the engine starts reading that stream, such as after a restart, it reads
the same events again. If a projection handles no events from a stream at all,
the engine reads the whole stream every time.

This wastes work, but doesn't produce wrong results.

## Decision

We will add an `AdvanceCheckpointOffset()` method to `ProjectionMessageHandler`.
The engine calls it after reading past events that the projection doesn't
handle, so that the projection can record that progress.

Advancing the offset follows the same OCC rules as handling an event. The
projection only records the new offset if its checkpoint offset matches the one
that the engine expects. Otherwise, it records nothing and returns its actual
checkpoint offset to the engine.

The offset only moves forward.

The engine also passes the time at which the last skipped event occurred, so the
projection can track how current its data is, even while it isn't handling
events.

A projection may choose not to support this. The engine then stops calling
`AdvanceCheckpointOffset()` for that projection, and reads the skipped events
again as it does today.

### Dismissed alternatives

We considered letting a projection opt out by silently ignoring the request, as
`NoCompactBehavior` does for compaction. That doesn't work, because the
projection then has to return either a conflict that didn't happen or progress
that it didn't record.

We considered letting the engine move the offset backwards. Doing so without
also undoing the projection's data applies events twice. `Reset()` already
covers moving backwards, by clearing the data at the same time.

## Consequences

Engines no longer need to read the same events again each time they start
reading a stream. Engines aren't required to use the new method.

Every projection needs to implement the new method or explicitly opt out.
[projectionkit]'s adapters can support it using the same storage they use to
track offsets today.

[enginekit] and [testkit] need to support the new method.

<!-- references -->

[ADR-26]: 0026-event-stream-based-projection-occ.md
[enginekit]: https://github.com/dogmatiq/enginekit
[projectionkit]: https://github.com/dogmatiq/projectionkit
[testkit]: https://github.com/dogmatiq/testkit
