# 38. Sequential event observers

Date: 2026-12-01

## Status

Proposed

- References [23. Message order guarantees][ADR-23]
- References [30. Observe command outcomes via events][ADR-30]

> [!NOTE]
> This decision has not yet been accepted and is subject to change.

## Context

[ADR-30] added `WithEventObserver()`, which makes
`CommandExecutor.ExecuteCommand()` block until an event observer is satisfied.
An event observer is a function that the caller passes to `ExecuteCommand()`,
and that the engine calls with each relevant event recorded as a result of the
command. A caller may pass several observers to the same call.

The API documentation doesn't say whether the engine may call observers
concurrently. This matters because observers often write to variables that the
caller reads once `ExecuteCommand()` returns. If observers can run concurrently,
or still be running when `ExecuteCommand()` returns, the caller needs a mutex
or atomic operations to read those variables safely.

The engine records events in event streams, and each event has an offset — its
position within its stream. [ADR-23] guarantees the order of events from the
same aggregate instance or scope, but not the order in which observers see
events from different streams.

[runkit] and [testkit] both call observers one at a time today.

## Decision

We will require engines to call event observers sequentially. Within a single
`ExecuteCommand()` call:

- The engine never calls two observers at the same time, including two calls to
  the same observer.
- Every call to an observer returns before `ExecuteCommand()` returns, and the
  engine doesn't call any observer after `ExecuteCommand()` returns.
- The engine passes events from the same stream to observers in stream order,
  that is, in order of their offsets. It doesn't guarantee any order between
  events from different streams.
- For each event, the engine calls the observers in the order they were passed
  to `ExecuteCommand()`.
- Once an observer returns `satisfied == true` or a non-nil error, the engine
  calls no further observers.

We will document these guarantees on `WithEventObserver()`.

We chose this because it's the simplest model for callers. Observers passed to
the same call may share state without any synchronization, and anything they
write is safe to read once `ExecuteCommand()` returns. It's also what [runkit]
and [testkit] already do, so neither needs to change.

The cost to engines is low. Observers are typically small functions that check
an event's type or fields, so running them one at a time is unlikely to be the
slowest part of `ExecuteCommand()`. An engine is still free to load and
unmarshal events concurrently, as long as it calls the observers themselves one
at a time.

### Dismissed alternatives

We considered allowing concurrent calls with no further guarantees. This gives
engines the most freedom, but every caller whose observers share state would
need to synchronize it, and an observer could still be running when
`ExecuteCommand()` returns. That's an easy mistake to make and hard to catch in
tests.

We also considered allowing concurrent calls, but requiring every call to return
before `ExecuteCommand()` returns. State written by observers would then be safe
to read afterwards, but observers that share state would still need to
synchronize with each other while they run. Neither [runkit] nor [testkit] calls
observers concurrently, so engines gain little from this freedom.

## Consequences

Callers can write observers that share plain variables, and read those
variables once `ExecuteCommand()` returns, without a mutex or atomic operations.

Engines must not call observers concurrently within a single `ExecuteCommand()`
call, and must wait for any observer call in progress to return before
`ExecuteCommand()` returns, including when the caller's context ends. [runkit]
and [testkit] already behave this way.

A slow observer delays the observers after it, and delays `ExecuteCommand()`
from returning. An observer that blocks indefinitely blocks `ExecuteCommand()`
until it returns, even if the caller's context ends, unless the observer itself
respects the context it's given.

Observers passed to different `ExecuteCommand()` calls may still run
concurrently with each other, because the calls themselves may be concurrent.

<!-- references -->

[ADR-23]: 0023-message-order-guarantees.md
[ADR-30]: 0030-observe-command-outcomes-via-events.md
[runkit]: https://github.com/dogmatiq/runkit
[testkit]: https://github.com/dogmatiq/testkit
