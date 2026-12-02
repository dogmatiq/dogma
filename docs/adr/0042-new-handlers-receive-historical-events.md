# 42. New handlers receive historical events

Date: 2026-12-02

## Status

Accepted

- References [26. Event-stream based projection OCC][ADR-26]
- References [41. Advancing projection checkpoint offsets][ADR-41]

## Context

Process and projection message handlers consume events from event streams. When
a handler is first deployed, its application has usually recorded events
already. The API documentation doesn't consistently say whether the handler
receives them.

The `ProcessMessageHandler` documentation implies that a new process does
receive them: it says that to see the complete event history, a process should
be deployed as a new handler with a new identity. The `ProjectionMessageHandler`
documentation says only that `Reset()` rebuilds a projection from the complete
event history.

In practice, engines treat both handler types the same way. A handler with a new
identity has no checkpoint offsets, so the engine consumes each stream from
offset zero. For projections, this relies on the handler's `CheckpointOffset()`
method returning zero for a stream it has no record of, which the documentation
doesn't require.

Adding an event route to an existing handler is a different matter. The handler
already has checkpoint offsets, and whether it receives historical events of the
new type depends on how far the engine has consumed each stream. The
documentation already says that some, all, or none of them may be delivered.

## Decision

We will document that when a process or projection message handler is first
deployed with a given identity key, the engine delivers every historical event
of the types that it routes, from every stream that it consumes.

We will require `ProjectionMessageHandler.CheckpointOffset()` to return zero for
a stream that the handler has no checkpoint offset for.

We won't add a guarantee about historical events of a type that's routed to an
existing handler. The documentation will continue to say that some, all, or none
of them may be delivered.

We will add an explanation of which historical events a handler receives, and
why, to the documentation in `docs/`.

## Consequences

Process and projection message handlers have the same semantics for historical
events, and application developers can rely on them.

A new process handles every historical event of the types that it routes, so it
may execute commands and schedule deadlines in response to events that occurred
before it existed. Application developers must design new processes with this in
mind.

Engines must consume each stream from offset zero for a handler that has no
checkpoint offset. Existing engines already do so.

Projection implementations must return zero from `CheckpointOffset()` for an
unknown stream. [projectionkit]'s adaptors already do so.

<!-- references -->

[ADR-26]: 0026-event-stream-based-projection-occ.md
[ADR-41]: 0041-advance-projection-checkpoint-offset.md
[projectionkit]: https://github.com/dogmatiq/projectionkit
