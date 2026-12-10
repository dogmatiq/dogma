# 24. Permanently end processes

Date: 2025-06-15

## Status

Accepted

- Amends [19. Automatic process creation](0019-automatic-process-creation.md)

## Context

Routing an event to a process instance that has already ended causes the process
to be "restarted" with a new `ProcessRoot` instance.

This behavior is surprising because it's not possible to distinguish a
"restarted" process instance from one that has never existed. Even if it were
possible, it's unclear how to handle events within an ended process.

## Decision

We will change the specification such that an engine must not call
`ProcessMessageHandler.HandleEvent()` for a process instance that has ended.

This ADR doesn't propose any changes to the behavior of timeout messages, which
engines already discard when a process ends.

## Consequences

Engines must now track whether a process instance has ended and suppress event
delivery to that instance, whereas current implementations typically discard all
information about the instance when it ends.

Removing the possibility altogether eliminates any ambiguity around how to
handle events for ended processes. Engines now treat events the same way that
they already treat timeouts, which they discard once a process ends.

This change resolves the immediate ambiguity but may not be sufficient in the
long term. In future, it may be necessary for a process to explicitly declare
which event types can start a new instance, or provide some other fine-grained
control over event routing.
