# 7. Location of examples

Date: 2019-01-03

## Status

Accepted

## Context

We need to decide whether Dogma's examples should reside in the `dogma`
repository itself, or a separate `examples` repository.

## Decision

We've decided to move the examples to a separate repository, so that we can
provide fully functional examples that depend on modules/packages that we
wouldn't want `dogma` itself to depend on, such as `mysql`.

## Consequences

As always, introducing more repositories increases the overhead of dependency
management for Dogmatiq maintainers. However, keeping code that isn't directly
related to interoperability outside of `dogma` means that a
backwards-incompatible change to that code never forces a new major version of
`dogma`.
