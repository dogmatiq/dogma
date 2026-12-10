# 6. Stateless aggregates and processes

Date: 2018-12-11

## Status

Accepted

- Referenced by [33. Generic aggregate and process handlers](0033-generic-aggregate-and-process-handlers.md)

## Context

We need to decide how to represent aggregates and processes that don't have any
state.

This may sound nonsensical at first, but there are legitimate implementations of
both that don't require any state, or perhaps more correctly the only state is
whether or not they exist at all.

This is perhaps more likely to occur in a CQRS/ES environment where the state
associated with an aggregate is a "write-model". In this case, an aggregate only
needs the state that it uses to decide which events to produce.

## Decision

We've opted to have Dogma provide empty "root" implementations out of the box,
for both aggregates and processes. We will implement them as unexported structs,
which the `dogma` package exposes through exported global variables.

Handler implementations can return these values from their `New()` methods to
indicate that they don't keep state.

As these values are valid implementations of the `AggregateRoot` / `ProcessRoot`
interfaces, engine implementations need not handle these implementations
specially, though they can opt to do so by treating them as "sentinel" values.

## Consequences

By including these implementations we ensure that there is a standard,
observable way to indicate statelessness without requiring vastly different code
paths.

Stateless implementations still need to implement a `New()` method, which is
perhaps overly verbose, but we could mitigate this by also providing embeddable
structs with `New()` implementations that return the empty roots.
