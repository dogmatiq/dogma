# 25. Prevent reverting ended processes

Date: 2025-06-24

## Status

Accepted

- Amends [19. Automatic process creation](0019-automatic-process-creation.md)

## Context

Calling `ExecuteCommand()` or `ScheduleTimeout()` after calling `End()` on the
same `Process[Event|Timeout]Scope` instance causes the `End()` call to be
"reverted" or "negated" — having no effect.

[ADR-24] changed the semantics of `End()` so that it takes effect permanently.
Engines no longer route any events to an ended instance, which matches how they
already treated timeout messages. Given this change, it's misleading if `End()`
can sometimes be "undone".

## Decision

We will change the specification such that the engine must panic if the user
calls `ExecuteCommand()` or `ScheduleTimeout()` (or any future similar "write"
operation) after calling `End()` on the same `Process[Event|Timeout]Scope`
instance.

## Consequences

Calling `End()` is now always final. After a handler calls `End()` on a scope,
the scope can't perform any more operations. Engines ignore any later messages
for the ended process instance.

Engines will need to keep track of ended processes indefinitely, presenting an
additional data management concern.

<!-- references -->

[ADR-24]: 0024-permanently-end-processes.md
