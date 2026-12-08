# 40. Identity names start with a letter

Date: 2026-12-01

## Status

Accepted

- Amends [20. Constraints on identifier values][ADR-20]

## Context

An identity name is the human-readable name an application or handler passes to
`Identity()`. [ADR-20] limits it to 255 bytes, and the `Identity()` doc comments
require it to contain only printable, non-space UTF-8 characters. Any of those
characters can appear in any position, so a name can start with a digit or a
symbol, or be exactly `.` or `..`.

Tools that address applications and handlers by name, such as in URL paths, need
paths of their own that no name can ever take. No printable prefix is guaranteed
to be free today. Separately, URL parsers remove `.` and `..` path segments, so
those two names can't be used in a URL path at all.

## Decision

The first character of an identity name must be a letter, as defined by
[`unicode.IsLetter()`]. The other rules for identity names are unchanged.

## Consequences

A path segment or prefix that starts with anything other than a letter, such as
`/-/`, can never clash with an identity name, so tools are free to use them for
their own pages and APIs. The names `.` and `..` are no longer valid.

Unicode letters, rather than ASCII letters, keep names in any script valid,
since names already allow any printable UTF-8 character.

A leading digit isn't allowed. Tightening this rule after 1.0.0 would be a
breaking change but loosening it wouldn't, so it starts strict. Allowing a
leading digit later, if a real need comes up, isn't a breaking change.

An application with a name that starts with a digit or a symbol must rename it.
No known application does. Changing a name doesn't affect behavior, because
engines associate state with the identity key, not the name.

Engines and [enginekit] need to reject names that don't start with a letter.

<!-- references -->

[ADR-20]: 0020-identifier-constraints.md
[enginekit]: https://github.com/dogmatiq/enginekit
[`unicode.IsLetter()`]: https://pkg.go.dev/unicode#IsLetter
