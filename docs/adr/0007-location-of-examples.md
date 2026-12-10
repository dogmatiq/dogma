# 7. Location of examples

Date: 2019-01-03

## Status

Accepted

## Context

We need to decide whether Dogma's examples should live in the `dogma` repository
itself, or in a separate `examples` repository.

## Decision

We've decided to move the examples to a separate repository. That way, we can
provide fully functional examples that depend on modules and packages that we
don't want `dogma` itself to depend on, such as `mysql`.

## Consequences

As always, more repositories mean more work for Dogmatiq maintainers to manage
dependencies. However, keeping code that isn't directly related to
interoperability outside `dogma` means that a breaking change to that code never
forces a new major version of `dogma`.
