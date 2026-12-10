# 20. Constraints on identifier values

Date: 2023-06-14

## Status

Accepted

- Amends [9. Immutable application and handler keys](0009-immutable-keys.md)
- Amends [12. Comparison of identifiers](0012-identifier-comparison.md)
- Referenced by [36. Native UUID type][ADR-36]
- Referenced by [39. Constraints on application-defined IDs][ADR-39]
- Amended by [40. Identity names start with a letter][ADR-40]

## Context

Identifiers — the names and keys used to identify applications and handlers —
are currently free-form. If engines could make some assumptions about the format
of identifiers, they could store them more efficiently.

## Decision

We will require all identifier keys to be valid [RFC 9562] UUIDs. The
`Identity()` method on the "configurer" interfaces will continue to accept a
string, but that string must be an [RFC 9562] UUID in the canonical format:
`xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx`.

We will also limit the maximum length of identifier names to 255 bytes. We
specify this limit in bytes rather than Unicode characters so that engine
implementers can reason directly about storage requirements.

> [!IMPORTANT]
> [ADR-40] also requires identifier names to start with a letter.

## Consequences

Developers may need to change existing applications to use UUIDs or adhere to
these length limits. In practice, all known applications already meet these
requirements.

Engine implementations and `configkit` will need to validate identifiers and
reject those that don't meet the requirements.

<!-- references -->

[ADR-36]: 0036-native-uuid-type.md
[ADR-39]: 0039-application-defined-id-constraints.md
[ADR-40]: 0040-identity-names-start-with-a-letter.md
[rfc 9562]: https://rfc-editor.org/rfc/rfc9562.html
