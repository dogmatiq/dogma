# 29. Retain command idempotency keys

Date: 2026-04-03

## Status

Proposed

> [!NOTE]
> This decision is still a proposal, and it may change.

## Context

The `WithIdempotencyKey()` option lets users of `CommandExecutor` attach an
optional "key" to each command, to prevent duplicate executions.

The idempotency key feature was an attempt to encode the identity of an
operation into an opaque value. Operation identity can be a deep domain concept.
With the key, an engine could treat repeated submissions of the same business
operation as a single command.

We considered removing this feature because of its cost to engines. It pressures
them to route all commands with an idempotency key through a single shared
pipeline or queue, so that they can detect duplicate commands globally. Such a
constraint limits horizontal scalability and reduces opportunities to optimize
command throughput.

Additionally, the engine can't define business-level duplicate semantics
reliably. Those semantics belong in application domain logic, where each use
case can define what makes two operations equivalent.

## Decision

We will retain the `WithIdempotencyKey()` option and `IdempotencyKeyOption` in
the API.

Most engine implementations already have some notion of a "command ID". Such
engines can support idempotency keys efficiently by using the idempotency key as
the command ID. Engines that use UUIDs for command IDs can derive a UUIDv5 from
the idempotency key instead. With this approach, engines don't need a shared
command pipeline or global routing constraints to support idempotency keys.
Applications can still use idempotency keys to have the engine deduplicate
command submissions.

This approach preserves the feature's utility while allowing each engine
implementation to choose its scalability strategy independently.

## Consequences

Applications can rely on `WithIdempotencyKey()` to express their intent to
deduplicate command submissions at the engine level, without forcing all engines
to implement a single shared command pipeline.

Engine implementations remain free to architect their command ingestion and
routing as they see fit. Engines built on [`envelopepb.Envelope`] already have
the infrastructure to support idempotency keys through command ID derivation.

<!-- references -->

[`envelopepb.Envelope`]: https://pkg.go.dev/github.com/dogmatiq/enginekit/protobuf/envelopepb#Envelope
