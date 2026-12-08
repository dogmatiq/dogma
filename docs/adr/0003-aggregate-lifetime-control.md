# 3. Aggregate lifetime control

Date: 2018-12-10

## Status

Accepted

- Amended by [16. Automatic Aggregate Creation](0016-automatic-aggregate-creation.md)
- Amended by [17. Recreation of Aggregate Instances After Destruction](0017-recreate-aggregate-after-destruction.md)

## Context

We need a way to control the lifetime of an aggregate from the domain layer.

If you imagine an aggregate running atop a "CRUD-based" Dogma engine, you can
see that aggregates need creation and destruction operations. This is less
obvious in an event-sourced scenario where the notion of "deletion" isn't
present.

We need to define these operations in such as a way that the domain implementer
can use the operations in a meaningful way within their domain, but engine
implementers are free to determine their own persistence semantics.

## Decision

We've opted to name the methods used to create and destroy aggregate instances
`AggregateScope.Create()` and `Destroy()`, respectively. We have since renamed
`AggregateScope` to `AggregateCommandScope`.

`Create()` is a self-explanatory name. This is an idempotent operation.
The method returns `true` if the call actually resulted in the creation of the
instance, or `false` if the instance already exists.

We chose `Destroy()` in preference to words such as "delete", as depending on
the engine implementation, no deletion necessarily occurs. We chose it in
preference to "done", as it explicitly indicates that the aggregate instance
state will be "reset". An ES-based engine could implement this by recording
internal events to represent the create/destroy operations, and only loading
those events that occurred since the most recent creation.

### Mandatory events

We also decided to require that the handler records an event message in the same
scope as any successful call to `Create()` or `Destroy()`. This ensures that a
domain event always represents each creation and deletion.

We decided against having `Create()` or `Destroy()` take an event as a
parameter for two reasons:

1. Taking an event means deciding whether `Create()` records it in all cases, or
   only if the instance doesn't already exist. Neither is appropriate in all
   cases.

2. If we decide to relax this requirement in the future, removing those event
   arguments from the methods breaks backwards compatibility.

## Consequences

The approach taken tends towards reducing the chance of BC breaks by giving
each method a single responsibility and placing the onus on the domain
implementer to combine their use correctly.

That said, `Create()` and `Destroy()` both require the handler to record an
event, but don't enforce it, which may confuse domain implementers.

We need more experience implementing real applications in Dogma before we are
willing to commit to adding event arguments to `Create()` and `Destroy()`.
