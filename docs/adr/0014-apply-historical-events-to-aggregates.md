# 14. Applying historical events to aggregate instances

Date: 2020-10-19

## Status

Accepted

## Context

Event sourcing engines need to call `AggregateRoot.ApplyEvent()` with events
that the handler recorded against the instance in the past, but whose types it
no longer configures for production. We call such event types "historical".

The current specification language prohibits this, as per the `ApplyEvent()`
documentation:

<!-- vale off -->

> It MUST NOT be called with a message of any type that has not been
> configured for production by a prior call to Configure().

<!-- vale on -->

Additionally, without adding some new features to `AggregateConfigurer`, it's
impossible to declare an event as historical, meaning that there is no way to
discover historical event types from the configuration.

## Decision

We have chosen to relax the language in the specification to allow calling
`ApplyEvent()` with any historical event types in addition to those configured
for production.

## Consequences

Existing event sourcing engine implementations are no longer violating the spec.

As this is a documentation change only, it doesn't provide engines with any
information they need to determine if an event type is historical. This should
be a non-issue as the engine itself will have its own mechanism for loading
historical events. We may expand the capability of `AggregateConfigurer` in the
future to allow declaration of historical event types.
