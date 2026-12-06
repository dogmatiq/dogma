# Historical event delivery

Events are the primary source of truth in a Dogma application. [Process message
handlers] and [projection message handlers] consume these events. As your
application evolves, you might add a new handler, or add a route to an existing
one. Does the handler then receive the events that were recorded before the
change?

For a new handler, the answer is yes. A new process or projection receives every
historical event that matches its routes. So does a projection that you reset by
calling [`ProjectionMessageHandler.Reset()`].

> [!IMPORTANT]
> A new process handles historical events like any other event, so it may
> execute commands and schedule deadlines in response to events that occurred
> before it existed.

When you add a [`HandlesEvent()`] route to an existing process or projection,
the answer depends on how the engine tracks the handler's progress through each
event stream. The rest of this document explains the possible outcomes, and
strategies for migrating a handler that needs the history.

If you're new to Dogma, read about the key [concepts] first.

## Streams, offsets, and checkpoints

The [engine] appends each event that your application records to an [event
stream] — an ordered sequence in which existing events never change. An event's
[offset] is its zero-based position within that stream. An application can have
many streams, and a handler may also consume events from streams that belong to
other applications.

The engine reads each stream in order for each handler, but not in one
uninterrupted pass. It pauses at the end of a stream, or when it restarts, and
resumes later. So that it can resume from the right place, the engine tracks a
[checkpoint offset] for each handler on each stream: the offset of the next
event to read for that handler. The engine stores the checkpoint offsets for
processes. Projections store their own, and report them to the engine through
their [`CheckpointOffset()`] method.

The engine moves the handler's checkpoint offset past every event that it reads,
including events whose type doesn't match any of the handler's routes.

<picture>
  <source
    media="(prefers-color-scheme: dark)"
    srcset="images/checkpoint-offset-dark.svg"
  />
  <img
    src="images/checkpoint-offset-light.svg"
    alt="A stream of events alternating between type A, which the handler
    consumes, and type B, which it doesn't. The checkpoint offset is 3. The
    engine has read the events at offsets 0 to 2: the handler handled the A
    events, and the engine skipped the B event. The events from offset 3 onward
    haven't been read yet. The B events at offsets 3 and 5 are marked as to be
    skipped."
  />
</picture>

## The effect of a new route

When you add a `HandlesEvent()` route to an existing handler, the engine doesn't
move the handler's checkpoint offsets back. On each stream, the handler receives
events of the new type only from its checkpoint offset onward.

For example, suppose a handler has a route for `A` but not for `B`, and its
checkpoint offset on a stream is `3`. You then add a route for `B`:

<picture>
  <source
    media="(prefers-color-scheme: dark)"
    srcset="images/new-route-checkpoint-offset-dark.svg"
  />
  <img
    src="images/new-route-checkpoint-offset-light.svg"
    alt="The same stream after a route for B is added. The checkpoint offset is
    still 3. The events at offsets 0 to 2 were already read: the handler handled
    the A events, and the engine skipped the B event. The events from offset 3
    onward haven't been read yet. The B events at offsets 3 and 5 are marked as
    to be handled."
  />
</picture>

The handler receives the `B` events at offsets `3` and `5`, but not the one at
offset `1`, which the engine skipped before the handler had a route for `B`.
Delivering it would mean moving the checkpoint offset back, and the handler
would receive the `A` events at offsets `0` and `2` a second time.

The outcome depends on where the handler's checkpoint offset is on each stream
when the route takes effect:

- **At the end of the stream.** The handler has caught up, so it receives
  **none** of the historical events of the new type. This is the usual case.

- **Part-way along the stream.** The handler receives **some** of them: those at
  or after its checkpoint offset.

- **No checkpoint offset.** The engine hasn't read the stream for the handler
  before, so it starts from the beginning, and the handler receives **all** of
  them.

These cases are why the API documentation says that a handler may receive some,
all, or none of the historical events of a new type.

## Pitfalls

- **The outcome depends on timing.** Whether a handler has caught up when the
  new route takes effect depends on how busy the engine is and when you deploy,
  not on your code. Even if a handler usually lags, don't rely on any particular
  outcome.

- **The engine skips events while a route is removed.** If you remove a route
  and add it back later, the engine doesn't go back for the events of that type
  that it skipped in between.

- **Overlapping deployments leave gaps.** If the engine runs the version of a
  handler without the route alongside the version with it, such as during a
  rolling deployment, the two versions share checkpoint offsets. The version
  without the route skips each event of the new type that it reads. The version
  with the route can handle one event of the new type, miss the next, then
  handle the one after that. These gaps can fall among events recorded after the
  deployment, even for an event type that's new to the application.

## Migration strategies

A handler might need to account for events recorded before its new route took
effect. Delivering those events is one way to do that, but not the only one.

> [!IMPORTANT]
> Several of these strategies rely on a staged deployment: a change split into
> deployments that must happen in a set order. When a stage adds a route, don't
> deploy the next stage until the version of the handler without the route has
> stopped everywhere. Otherwise, the overlapping deployments described under
> [Pitfalls] can leave gaps.

### For any handler

These strategies work for processes and projections alike.

#### New event types

If the route is for an event type that isn't recorded anywhere yet, the handler
can't miss any history. Deploy the route first. Deploy the code that records the
new event type in a later stage, so that the handler receives every event of
that type.

#### Cut-over time

Consider whether the new route reflects a business change with a cut-over time,
such as the date that a promotion starts. If it does, model that time explicitly
in the handler's business logic by comparing the time that each event of the
newly routed type occurred with the cut-over time, and ignoring any that
occurred earlier. Every historical event occurred earlier, so the outcome is the
same whether the handler receives some, all, or none of them.

Deploy the route before the cut-over time, and make sure that the version of the
handler without the route has stopped everywhere by then.

### For projections

Most projections build a [read-model]: data derived entirely from events, which
the projection can rebuild from the history.

#### Reset the projection

[`ProjectionMessageHandler.Reset()`] clears all of the projection's data and
checkpoint offsets. The engine then reads each stream from the beginning, and
the projection rebuilds its data from every event that matches its routes. This
only works if the projection implements `Reset()`.

Deploy the route first, and reset the projection in a later step, once the
version of the projection without the route has stopped everywhere.

Until the projection catches up, its data is incomplete, and queries against it
return partial results.

#### Expand and contract

Instead of resetting the projection, deploy a replacement as a separate
projection, with a new [identity] key and its own storage, such as a separate
set of database tables. The replacement starts without checkpoint offsets, so
the engine reads each stream from the beginning for it. Meanwhile, the original
keeps serving queries.

Once the replacement has caught up, change the application to read from the
replacement's storage instead. Remove the original projection and its data in a
later deployment, once nothing still queries it.

This is an instance of the [expand and contract] pattern, also known as parallel
change. It avoids the period of incomplete data, at the cost of a staged
deployment, and of storing and updating both projections until you remove the
original.

### For processes

A process acts on the events it handles, so delivering the history again repeats
those actions.

#### Replace the process

Processes don't have an equivalent of `Reset()`, but you can replace a process
with a new one, and remove the original. The replacement has the same logic as
the original, plus the new route and a new identity key. It starts without
checkpoint offsets, so the engine reads each stream from the beginning for it.

The replacement builds its own process instances from the history and acts on
every historical event that matches its routes. It executes commands and
schedules deadlines in response to events that the original may have acted on
already. Use this strategy only if the process's commands are safe to execute
again and its deadlines are safe to handle late.

Executing a command again is safe if the command is [idempotent] and later
commands can't reverse its effects. For example, a `ShipOrder` command is safe
to repeat if the aggregate ignores it when the order has already shipped, and a
shipped order never reverts. By contrast, a `HoldOrder` command isn't safe to
repeat, even if it's idempotent, because it can be reversed by a `ReleaseOrder`
command. Repeating `HoldOrder` after the order is released puts it back on hold.

A deadline scheduled in response to a historical event may already be due.
Suppose the process schedules a `PaymentOverdue` deadline seven days after each
`OrderPlaced` event. For an order placed last year, that time has passed, so the
deadline can arrive before the replacement handler consumes the order's
`PaymentReceived` event. The process then handles the deadline as if the
customer hasn't paid, because its state for that order is incomplete.

#### Expand and contract

Instead of removing the original straight away, deploy the replacement alongside
it, and split the work between them at a [cut-over time]. The replacement is the
same as under [Replace the process].

Choose a cut-over time after the deployment, and add it to the logic of both
handlers. Make sure that the version of the original without that logic has
stopped everywhere before the cut-over.

Both handlers compare the cut-over with the time that each event occurred. The
original executes commands and schedules deadlines only for events that occurred
before the cut-over, and the replacement only for events that occurred after it.
Each handler still updates the state of its instances from every event. Neither
handler repeats the other's actions, however far behind either one falls.

Remove the original in a later deployment, once it has consumed every event
before the cut-over and handled every deadline that it scheduled. If each of
those deadlines schedules another, the original always has a deadline pending
and can never be removed, so this strategy can't be used.

Like the [projection version], this is an instance of the [expand and contract]
pattern. It avoids repeated actions, at the cost of a staged deployment, and of
running both handlers for as long as the process's longest deadline.

## Engine differences

This document describes behavior that engines may implement differently:

- **Streams without a checkpoint offset.** Whether a handler can be without a
  checkpoint offset for a stream depends on the engine. For example, an engine
  might only start reading another application's event streams once one of your
  handlers declares a route for an event type that the other application
  records.

- **Advancing a projection's checkpoint offset.** This document assumes that the
  engine uses [`AdvanceCheckpointOffset()`] to move a projection's checkpoint
  offset past events that it doesn't consume. Otherwise, the checkpoint offset
  stays after the last event that the projection handled, so a projection that
  has caught up can still receive later historical events of a new type.

## See also

- [`ProcessMessageHandler`] and [`ProjectionMessageHandler`] — the API
  documentation, which states what the engine guarantees.
- [Glossary] — definitions of event streams, offsets, and checkpoint offsets.
- [`dogmatiq/projectionkit`] — adaptors that implement checkpoint offsets,
  `Reset()`, and `AdvanceCheckpointOffset()` for popular databases.

<!-- anchors -->

[cut-over time]: #cut-over-time
[pitfalls]: #pitfalls
[projection version]: #expand-and-contract
[replace the process]: #replace-the-process

<!-- other documentation -->

[checkpoint offset]: glossary.md#checkpoint-offset
[concepts]: concepts.md
[engine]: concepts.md#engines
[event stream]: glossary.md#event-stream
[glossary]: glossary.md
[identity]: glossary.md#identity
[idempotent]: glossary.md#idempotent
[offset]: glossary.md#offset
[process message handlers]: glossary.md#process-message-handler
[projection message handlers]: glossary.md#projection-message-handler
[read-model]: glossary.md#projection

<!-- external links -->

[expand and contract]: https://martinfowler.com/bliki/ParallelChange.html

<!-- go modules -->

[`dogmatiq/projectionkit`]: https://github.com/dogmatiq/projectionkit

<!-- API references -->

[`AdvanceCheckpointOffset()`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProjectionMessageHandler
[`CheckpointOffset()`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProjectionMessageHandler
[`HandlesEvent()`]: https://pkg.go.dev/github.com/dogmatiq/dogma#HandlesEvent
[`ProcessMessageHandler`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProcessMessageHandler
[`ProjectionMessageHandler.Reset()`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProjectionMessageHandler
[`ProjectionMessageHandler`]: https://pkg.go.dev/github.com/dogmatiq/dogma#ProjectionMessageHandler
