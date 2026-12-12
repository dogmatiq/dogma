# 19. Automatic process creation

Date: 2021-02-18

## Status

Accepted

## Context

After reviewing and reworking the aggregate API in
[ADR-16](0016-automatic-aggregate-creation.md) and
[ADR-17](0017-recreate-aggregate-after-destruction.md) we have conducted a
similar review of the process API in an effort to both simplify the API and
improve consistency between the aggregate and process APIs.

## Decision

- Remove `ProcessEventScope.Begin()`.
- Remove `Process[Event|Timeout]Scope.HasBegun()`.
- Remove `Process[Event|Timeout]Scope.Root()`.
- Pass the process root directly to
  `ProcessMessageHandler.Handle[Event|Timeout]()`.
- Allow handlers to call `Process[Event|Timeout]Scope.End()` at any time.
- Allow handlers to call `Process[Event|Timeout]Scope.ExecuteCommand()` and
  `ScheduleTimeout()` at any time. Doing so should "negate" any prior call to
  `End()`, as though the handler never made it.
- Routing an event message to a process instance causes that instance to begin.

## Consequences

This should simplify implementations of both `ProcessMessageHandler` by
application developers and `Process[Event|Timeout]Scope` by engine developers.

The removal of `Begin()` does mean that engines no longer get an explicit
request to start a process instance. However, we can avoid starting unwanted
instances by never routing the event to them in the first place.

There could be some confusion if the handler calls `End()`, then subsequently
"undoes" it by executing a command or scheduling a timeout. In this case, any
timeout messages that the handler scheduled before calling `End()` remain
pending.
