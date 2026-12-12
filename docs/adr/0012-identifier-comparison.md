# 12. Comparison of identifiers

Date: 2019-12-17

## Status

Accepted

- Amended by [20. Constraints on identifier values](0020-identifier-constraints.md)

## Context

Engines must compare identifiers — the names and keys used to identify
applications and handlers — to determine whether two such entities are
equivalent.

According to the documentation, these keys must be non-empty UTF-8 strings of
printable characters, with no whitespace. The documentation didn't specify how
to compare them.

These identifiers are either partially or entirely immutable and generated as
part of the source code. They don't come from user input, so engines don't need
to parse and validate them.

## Decision

In keeping with current behavior, we've decided to specify byte-wise comparison
semantics for identifiers.

## Consequences

Existing tooling and engine implementations, such as `configkit` and the
in-memory engine implementation in `testkit`, don't need to change. Engines can
compare identifiers using Go's standard comparison operators.

It's possible that two identifiers may appear to be equal but consist of
different byte sequences. For example, one identifier might use a single code
point for a character with a diacritic mark, while the other uses combining
characters. We consider this unlikely to cause problems in practice. Even so,
it's up to the application developer to normalize any UTF-8 identifiers.
