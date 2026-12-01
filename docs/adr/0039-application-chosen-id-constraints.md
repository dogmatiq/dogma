# 39. Constraints on application-chosen IDs

Date: 2026-12-01

## Status

Proposed

- References [20. Constraints on Identifier Values][ADR-20]

> [!NOTE]
> This decision has not yet been accepted and is subject to change.

## Context

[ADR-20] constrains the identifiers that name applications and handlers. Dogma
places no limit on the IDs that the application chooses at run time — the
aggregate and process instance IDs returned by `RouteCommandToInstance()` and
`RouteEventToInstance()`, and the idempotency keys passed to
`WithIdempotencyKey()`. The only rule is that they're non-empty.

Engines store these IDs, usually in an indexed database column, so an engine has
to pick a column type and size without knowing what the application might send.

## Decision

We will require each instance ID and idempotency key to be between 1 and 1024
bytes of valid [UTF-8], and to not contain the NUL character (U+0000).

Engines must accept every ID that meets this rule, and may reject any that
doesn't.

We will keep recommending [RFC 9562] UUIDs for instance IDs.

### Dismissed alternatives

We considered requiring UUIDs, as [ADR-20] does for identity keys. That would
make storage trivial, but these IDs often come from domain data, such as a
customer number, and forcing applications to map them to UUIDs adds work without
much benefit.

We also considered the 255-byte limit that [ADR-20] sets for identity names. It
fits more storage schemes, but it's too tight for composite or encoded domain
keys.

## Consequences

1024 bytes leaves room for composite and encoded keys, and still fits within the
index key limits of common databases, such as PostgreSQL, MySQL's InnoDB, SQL
Server and DynamoDB.

Requiring valid UTF-8, rather than allowing arbitrary bytes, means engines can
store these IDs as text and show them to people. Excluding NUL avoids values
that PostgreSQL's `text` type rejects, and that many tools treat as the end of a
string.

Engines and [enginekit] need to check the length of these IDs, so that an ID
that's too long produces a clear error rather than a failed database write.

<!-- references -->

[ADR-20]: 0020-identifier-constraints.md
[enginekit]: https://github.com/dogmatiq/enginekit
[RFC 9562]: https://www.rfc-editor.org/rfc/rfc9562.html
[UTF-8]: https://en.wikipedia.org/wiki/UTF-8
