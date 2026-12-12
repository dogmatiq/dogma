# 23. Message order guarantees

Date: 2025-06-14

## Status

Accepted

- References [22. Remove CRUD application support](0022-remove-crud-application-support.md)
- Referenced by [30. Observe command outcomes via events](0030-observe-command-outcomes-via-events.md)
- Referenced by [38. Sequential event observers](0038-sequential-event-observers.md)

## Context

Now that Dogma no longer supports CRUD applications, we can make more specific
guarantees about the order in which an engine delivers messages to an
application's handlers.

## Decision

We will update the API documentation to describe engine behavior under the
following guarantees:

1. Commands have **no defined order**.
2. Events from the same aggregate instance preserve their **recorded order**.
3. Events from the same scope preserve their **recorded order**.
4. Otherwise, events from different scopes have **no defined order** relative to
   each other.
5. Timeouts from the same process instance follow a weak total order by
   "scheduled for" time.
6. Timeouts from different instances of the same process type, or from different
   process types, have **no defined order** relative to each other.

These rules define the **observable ordering semantics** that the engine must
exhibit. They don't imply any specific behavior around concurrency, retry
semantics, or other implementation details.

## Consequences

The guarantees around command and timeout ordering haven't changed, so they
should pose no issues for existing applications.

In practice, engines attempt to handle commands immediately, providing an
approximate chronological order. However, they're free to defer and retry
commands as necessary.

Because timeouts follow a weak total order, timeouts with the same "scheduled
for" time explicitly have no defined order relative to each other. This matches
the behavior of current engine implementations. Previously, the documentation
didn't specify this ordering.

This ADR strengthens the guarantees around event ordering. Previously, there
were no guarantees about the order of events, regardless of their source. Where
handlers now observe events in recorded order, their "recorded at" times still
aren't necessarily monotonic, because each one is the time on the system clock
when the handler recorded the event.

Even where the behavior hasn't changed in practice, these rules let us document
the guarantees more explicitly. This makes it clearer to application developers
that they must design handler logic around these constraints.
