# 15. Routing unrecognized messages

Date: 2020-11-01

## Status

Accepted

## Context

[ADR-14](0014-apply-historical-events-to-aggregates.md) relaxed the
specification such that `AggregateRoot.ApplyEvent()` implementations no longer
had to panic with the `UnexpectedMessage` value when passed an unexpected
message type.

Prompted by this requirement, we relaxed the requirement for all handler
methods, which was likely too broad of a change.

Specifically, unlike when handling a message, the routing methods
`AggregateMessageHandler.RouteCommandToInstance()` and
`ProcessMessageHandler.RouteEventToInstance()` don't have the option of "doing
nothing" when passed an unexpected message type.

## Decision

We will reinstate the hard requirement that handlers panic with
`UnexpectedMessage` when the engine passes them a message to route, but their
configuration doesn't include that message's type.

## Consequences

This reduces ambiguity about how to implement a handler, and allows tools like
"testkit" and "dogmavet" to make stricter assertions and more direct
suggestions.
