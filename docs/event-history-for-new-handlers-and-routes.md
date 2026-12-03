# Event history for new handlers and routes

Events are the primary source of truth in a Dogma application. Once recorded, an
event stays in the application's history permanently. [Process message handlers]
and [projection message handlers] consume these events. However, a handler isn't
always part of the application from the start. As your application evolves, you
add new handlers, and add routes to existing ones. By then, the application has
usually recorded events that the handler hasn't seen.

This document explains which of those historical events a handler receives, and
why, in each of these cases:

- You deploy a new process or projection.
- You add an event route to an existing process or projection.
- You reset a projection by calling [`ProjectionMessageHandler.Reset()`].

In the first and last cases, the handler receives every historical event of the
types that it routes. The second case is less predictable, and is the focus of
most of this document. The explanation is in terms of [event streams],
[offsets], and [checkpoint offsets].

## Streams, offsets, and checkpoints

The [engine] appends each event that your application records to an event
stream — an immutable, ordered sequence of events. An event's offset is its
zero-based position within that stream. An application has many streams, and a
handler may also consume events from streams that belong to other applications.

A handler consumes each stream in order. To know where to continue, it has a
checkpoint offset for each stream: the offset of the next event it expects to
consume. A projection stores its own checkpoint offsets, and the engine reads
them using [`ProjectionMessageHandler.CheckpointOffset()`]. The engine keeps the
checkpoint offsets of a process itself.

Two properties of checkpoint offsets explain everything that follows:

- **A checkpoint offset belongs to a handler's [identity].** It's associated
  with the handler's identity key, not with its Go type or its routes.

- **A checkpoint offset is a position in a stream, not a record of which event
  types the handler has seen.** As the engine reads a stream, it moves the
  handler's checkpoint offset past every event it reads, including events of
  types that the handler doesn't route. Events at offsets below the checkpoint
  offset are behind the handler, whatever their type.

## A new handler

A handler that you deploy with a new identity key has no checkpoint offsets. The
engine consumes each stream from the beginning, so the handler receives every
historical event of the types that it routes, as well as new events.

For a projection, this builds its data from the complete event history.

A process handles historical events like any other, so it executes commands and
schedules deadlines in response to them. For example, a new process that sends a
welcome email when a customer signs up acts on every sign-up that occurred
before the process existed.

## Adding a route to an existing handler

When you add an event route to a handler that's already running, the handler
keeps its checkpoint offsets. Changing its routes doesn't move them. On each
stream, the engine delivers events of the new type only from the handler's
checkpoint offset onward.

```text
offset:   0   1   2   3   4   5   6
type:     A   B   A   B   A   B   A       A = existing route, B = new route
                      ^
                      checkpoint offset = 3

delivered once B is routed:  3 (B), 4 (A), 5 (B), 6 (A), then new events
never delivered:             1 (B)
```

The event at offset 1 is behind the checkpoint offset. The engine moved past it
when the handler didn't route its type, and it doesn't go back.

### Some, all, or none

Which historical events of the new type the handler receives depends on where
its checkpoint offset is on each stream when the new route takes effect:

- **The handler has caught up.** Its checkpoint offset is at the end of the
  stream, so every historical event of the new type is behind it. The handler
  receives **none** of them. This is the usual case for a handler that's kept up
  with its streams.

- **The handler is behind.** Its checkpoint offset is part-way along the stream.
  The handler receives the historical events of the new type at or after its
  checkpoint offset, but not those before it: **some** of them.

- **The handler has no checkpoint offset for the stream.** The engine hasn't
  consumed this stream for the handler before, so it starts from the beginning,
  and the handler receives **all** of them. Whether this happens depends on the
  engine. For example, an engine might consume another application's stream only
  once a handler routes an event type that appears on it.

A handler has a separate checkpoint offset for each stream, so the result can
differ from one stream to the next. This is why the API documentation says that
some, all, or none of the historical events of a new type may be delivered.

### Why the engine doesn't go back

To deliver the events of the new type that are behind the checkpoint offset, the
engine would have to move the checkpoint offset backwards. The handler would
then handle the events of its existing types a second time, and apply them
twice. A checkpoint offset therefore only moves forward. Starting again from the
beginning takes an explicit step, as described in
[Getting the complete history](#getting-the-complete-history).

### Pitfalls

- **The handler's position depends on timing.** Whether a handler is caught up
  or behind when the new route takes effect depends on how busy the application
  is and how quickly the handler keeps up, not on anything in your code. Don't
  rely on receiving some of the historical events because a handler is usually
  behind.

- **Removing and restoring a route loses events.** If you remove a route and add
  it back later, the handler doesn't receive the events of that type that the
  engine read while the route was missing.

- **Old and new versions can overlap.** If the engine runs the previous version
  of a handler alongside the new one, such as during a rolling deployment, the
  previous version can move the checkpoint offset past events of the new type
  before the new version sees them. This applies even to an event type that's
  new to the application, if the code that records it is deployed at the same
  time.

## Getting the complete history

To give a handler every historical event of a new route, its checkpoint offsets
must start again from the beginning:

- For a projection, call [`ProjectionMessageHandler.Reset()`], described in
  [After resetting a projection](#after-resetting-a-projection).

- For a process, deploy it as a new handler with a new identity key. The new
  handler has none of the old handler's process instances or state, and as
  described in [A new handler](#a-new-handler), it acts on every historical
  event of the types that it routes.

## After resetting a projection

[`ProjectionMessageHandler.Reset()`] clears all the projection's data and all
its checkpoint offsets. The projection keeps its identity, but is otherwise in
the same position as a new handler: the engine consumes each stream from the
beginning, and the projection rebuilds its data from every historical event of
the types that it routes, including any routes you've added since the last
reset.

A projection that embeds [`NoResetBehavior`] can't be reset. There's no
equivalent operation for processes.

## Summary

| Situation                     | Starting point on each stream  | Historical events received |
| ----------------------------- | ------------------------------ | -------------------------- |
| New handler                   | Offset zero                    | All                        |
| New route on existing handler | The existing checkpoint offset | Some, all, or none         |
| Projection after `Reset()`    | Offset zero                    | All                        |

> [!NOTE]
> This document assumes that the engine moves a projection's checkpoint offset
> past events that the projection doesn't route, using
> [`ProjectionMessageHandler.AdvanceCheckpointOffset()`]. If the engine doesn't
> call that method, or the projection embeds
> [`NoAdvanceCheckpointOffsetBehavior`], the checkpoint offset stays immediately
> after the last event that the projection handled. A projection that has
> caught up can then still receive the historical events of a new type that
> were recorded after the last event it handled.

<!-- other documentation -->

[checkpoint offsets]: glossary.md#checkpoint-offset
[engine]: concepts.md#engines
[event streams]: glossary.md#event-stream
[identity]: glossary.md#identity
[offsets]: glossary.md#offset
[process message handlers]: glossary.md#process-message-handler
[projection message handlers]: glossary.md#projection-message-handler

<!-- API references -->

[`NoAdvanceCheckpointOffsetBehavior`]: https://pkg.go.dev/github.com/dogmatiq/dogma#NoAdvanceCheckpointOffsetBehavior
[`NoResetBehavior`]: https://pkg.go.dev/github.com/dogmatiq/dogma#NoResetBehavior
[`ProjectionMessageHandler.AdvanceCheckpointOffset()`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProjectionMessageHandler
[`ProjectionMessageHandler.CheckpointOffset()`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProjectionMessageHandler
[`ProjectionMessageHandler.Reset()`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProjectionMessageHandler
