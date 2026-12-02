# Historical events

When you add a [message handler] to an application, or add an event route to an
existing handler, the application has usually recorded events already. This
document explains which of those **historical events** the handler receives, and
why, in terms of [event streams], [offsets] and [checkpoint offsets].

It applies to [process message handlers] and [projection message handlers], the
two handler types that consume events. It explains the behavior that the [API
documentation] describes, and doesn't add to it. The doc comments of
[`ProcessMessageHandler`] and [`ProjectionMessageHandler`] remain the
authoritative statement of what an engine guarantees.

> [!TIP]
> Text styled **in bold** introduces a word or phrase with a specific meaning in
> the Dogma ecosystem. See the [glossary] for definitions.

## Streams, offsets and checkpoints

The [engine] appends each event that an application records to an **event
stream** — an immutable, ordered sequence of events. An event's **offset** is
its zero-based position within that stream. An application has many streams, and
a handler may consume events from streams that belong to other applications.

A handler reads each stream in order, from lower offsets to higher ones. To know
where to continue, it has a **checkpoint offset** for each stream: the offset of
the next event it expects to consume from that stream.

- A projection stores its own checkpoint offsets, alongside its data, so that it
  can update both atomically. The engine reads them via
  [`ProjectionMessageHandler.CheckpointOffset()`], and passes the current value
  to the handler with each event via
  [`ProjectionEventScope.CheckpointOffset()`].
- For a process, the engine keeps track of how far the handler has consumed each
  stream itself. The API documentation calls this the engine's "consumption
  tracking". This document describes it as a checkpoint offset too, which is how
  [`dogmatiq/runkit`] implements it, but the process handler never sees it.

Two properties of checkpoint offsets explain everything that follows:

- **A checkpoint offset belongs to a handler's identity.** Checkpoint offsets
  are associated with the handler's [identity] key, not with its Go type or
  routes. A handler with a new identity key has no checkpoint offsets, even if
  its code is otherwise unchanged. For a projection, this depends on how it
  stores its checkpoint offsets — the [`dogmatiq/projectionkit`] adaptors store
  them by the handler's identity key.

- **A checkpoint offset is a position in a stream, not a record of which event
  types the handler has seen.** Events at offsets below the checkpoint offset
  are behind the handler, whatever their type. Changing the handler's routes
  doesn't move its checkpoint offsets.

## A new handler

When you add a handler with a new identity, it has no checkpoint offset for any
stream. The engine consumes each stream from the beginning, offset zero, so the
handler receives every historical event of the types that it routes, in stream
order, before it receives new events.

```text
stream:  [0] [1] [2] [3] [4] [5] [6] ...
          ^
          new handler starts here, on every stream
```

For a projection, this builds the projection's data from the complete event
history.

For a process, it means that the handler sees the complete event history for its
routes. Because a process acts on the events that it handles, it executes
commands and schedules deadlines in response to historical events too. A process
that sends an email when a customer places an order would, as a new handler, act
on every order placed before the handler existed.

## A new route on an existing handler

When you add an event route to a handler that's already running, the handler
keeps the checkpoint offsets that it already has. On each stream, the engine
delivers events of the new type only from the handler's checkpoint offset
onward. Which historical events of the new type the handler receives depends on
where its checkpoint offset is on each stream:

- **The handler has caught up.** Its checkpoint offset is at the end of the
  stream. Every historical event of the new type is behind it, so the handler
  receives **none** of them.

- **The handler is behind.** Its checkpoint offset is part-way along the stream.
  The handler receives the historical events of the new type that are at or
  after its checkpoint offset, but not those before it — **some** of them.

- **The handler has no checkpoint offset for the stream.** It hasn't consumed
  from this stream before. The engine consumes the stream from the beginning, so
  the handler receives **all** of them. Whether this happens depends on the
  engine. For example, an engine might consume another application's stream only
  once a handler routes an event type that appears on it.

```text
stream:  [0] [1] [2] [3] [4] [5] [6]
          A   B   A   B   A   B   A        A = existing route, B = new route
                      ^
                      checkpoint offset = 3

delivered after the change: [3]B [4]A [5]B [6]A ...
not delivered:              [1]B
```

Because a handler has a separate checkpoint offset for each stream, the result
can differ from one stream to the next. That's why the API documentation says
that the engine may deliver some, all, or none of the historical events of a new
type.

Engines also differ in how far a handler's checkpoint offset moves past events
of types that the handler doesn't route. An engine may advance it past such
events, or leave it immediately after the last event the handler handled. Either
way, the checkpoint offset is never before an event that the handler has already
handled, so the result is still some, all, or none.

To give a handler the complete history of a new route, start its checkpoint
offsets again from the beginning:

- For a projection, call [`ProjectionMessageHandler.Reset()`], described in the
  next section.
- For a process, deploy it as a new handler with a new identity, as described in
  [A new handler](#a-new-handler). The new handler has none of the old handler's
  process instances, and it acts on every historical event of the types it
  routes.

## After resetting a projection

[`ProjectionMessageHandler.Reset()`] clears all the projection's data and all
its checkpoint offsets. Afterwards, the handler is in the same position as a new
handler, but keeps its identity: it has no checkpoint offset for any stream, so
the engine consumes each stream from the beginning, and the handler rebuilds its
data from every historical event of the types that it routes, including any
routes you've added since the last reset.

Not every projection supports resetting. A projection that embeds
[`NoResetBehavior`] can't be reset, and there's no equivalent operation for
process handlers.

## Summary

| Situation                     | Starting point on each stream  | Historical events received |
| ----------------------------- | ------------------------------ | -------------------------- |
| New handler (new identity)    | Offset zero                    | All                        |
| New route on existing handler | The existing checkpoint offset | Some, all, or none         |
| Projection after `Reset()`    | Offset zero                    | All                        |

<!-- other documentation -->

[checkpoint offsets]: glossary.md#checkpoint-offset
[engine]: concepts.md#engines
[event streams]: glossary.md#event-stream
[glossary]: glossary.md
[identity]: glossary.md#identity
[message handler]: concepts.md#handlers
[offsets]: glossary.md#offset
[process message handlers]: glossary.md#process-message-handler
[projection message handlers]: glossary.md#projection-message-handler

<!-- go modules -->

[`dogmatiq/projectionkit`]: https://github.com/dogmatiq/projectionkit
[`dogmatiq/runkit`]: https://github.com/dogmatiq/runkit

<!-- API references -->

[api documentation]: https://pkg.go.dev/github.com/dogmatiq/dogma
[`NoResetBehavior`]: https://pkg.go.dev/github.com/dogmatiq/dogma#NoResetBehavior
[`ProcessMessageHandler`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProcessMessageHandler
[`ProjectionEventScope.CheckpointOffset()`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProjectionEventScope
[`ProjectionMessageHandler.CheckpointOffset()`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProjectionMessageHandler
[`ProjectionMessageHandler.Reset()`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProjectionMessageHandler
[`ProjectionMessageHandler`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProjectionMessageHandler
