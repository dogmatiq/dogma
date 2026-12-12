# 17. Recreation of aggregate instances after destruction

Date: 2020-11-05

## Status

Accepted

- Amends [3. Aggregate lifetime control](0003-aggregate-lifetime-control.md)

## Context

After implementing multiple real business domains we have found that it can be
difficult to use `AggregateCommandScope.Destroy()` effectively.

Ideally, a handler could call `Destroy()` after recording any event that
effectively "resets" the aggregate's state, from the perspective of the business
logic.

In practice, logic that results in a call to `Destroy()` may come before some
conditional logic that records a new event. In existing implementations this
results in a panic from the engine, though the documentation hasn't required
this behavior since ADR-16, which removed `Create()`.

## Decision

Remove the requirement that a handler call `RecordEvent()` before any call to
`Destroy()` within the same scope.

Calling `RecordEvent()` *after* `Destroy()` should "negate" the call to
`Destroy()`, as though the handler never made it.

## Consequences

The complex rules about the order of calls to `RecordEvent()` and `Destroy()` no
longer exist, so developers can understand and use each method in isolation.

Changes to existing engine implementations should be minimal, as they already
handle destruction by setting an in-memory flag that they check after
`HandleCommand()` returns. Most likely, the only change they need is to unset
that flag in `RecordEvent()`.

These changes result in one subtle behavior: after the handler calls
`Destroy()`, the `AggregateRoot` returned by `AggregateCommandScope.Root()`
isn't "reset", as no mechanism exists to do so. This potentially differs from
how the root will appear when the next command arrives, when it will be equal to
`AggregateMessageHandler.New()`.
