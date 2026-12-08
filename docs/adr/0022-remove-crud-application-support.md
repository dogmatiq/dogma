# 22. Remove CRUD application support

Date: 2025-06-13

## Status

Accepted

- Referenced by [23. Message order guarantees](0023-message-order-guarantees.md)
- Referenced by [26. Event-stream based projection OCC](0026-event-stream-based-projection-occ.md)

## Context

Dogma has historically supported both CRUD-style and event-sourced applications.
However, in practice, all commercial use that we're aware of has been
for event-sourced applications.

## Decision

We will remove support for CRUD-style applications, positioning Dogma as an
exclusively event sourcing framework.

Some points in support of this decision:

- There's no official engine implementation that's event-sourced.
- Supporting multiple paradigms weakens the guarantees of the API.
- The maintainers care more about event-sourced applications.

Since the API already supports event-sourced applications well, we can start by
changing only the concepts and the documentation.

## Consequences

- Supporting only event sourcing may mean only one engine implementation.
- Dogma's value proposition becomes more focused and easier to communicate.
- We can design the API specifically for event sourcing, without compromise. For
  example, we can specify behavioral guarantees much more explicitly,
  particularly around message delivery order.

This decision also opens the door to API improvements:

- Removal of `AggregateCommandScope.Destroy()`. The concept of destroying
  something with immutable history has already been confusing in practice, and
  represents an irreversible action that's contrary to the principles of event
  sourcing.
- Simpler projection progress tracking. The `ProjectionMessageHandler` interface
  could replace its "resource versioning system" with event stream offsets.
- Richer control over event consumption. Event-consuming handlers could gain
  options to choose between consuming historical events, which event sourcing
  always keeps, and consuming only new events.

### Migration path

Applications built with CRUD patterns in mind are unlikely to exist in the wild.
Developers will need to refactor any that do exist to use event sourcing
patterns. However, since the current API already supports event sourcing, most
applications should already be compatible, or need only small changes, as this
was the original intent of the abstraction.
