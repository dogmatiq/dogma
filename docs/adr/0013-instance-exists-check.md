# 13. Aggregate and process instance existence checks

Date: 2020-10-16

## Status

Accepted

## Context

When handling a message in an `AggregateMessageHandler` or
`ProcessMessageHandler`, there is a practical need to check if the instance
already exists before performing an operation on the scope, such as producing a
new message or destroying/ending the instance.

For example, a handler may need to ignore a command for an aggregate instance
that it has already destroyed. Currently, no idiomatic way exists to do this,
short of calling `Create()` only to immediately call `Destroy()` if creation
succeeded.

## Decision

We have chosen to add an `Exists()` method to aggregate scopes, and an analogous
`HasBegun()` method to process scopes.

## Consequences

This is a wide-reaching BC break for engine implementations, although
implementing it should be trivial.
