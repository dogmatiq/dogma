# 8. Location of testing features

Date: 2019-01-03

## Status

Accepted

> [!NOTE]
> The name of the `dogmatest` module is now [`dogmatiq/testkit`].

## Context

We need to decide whether Dogma's testing features should reside in the `dogma`
module itself, or a separate `dogmatest` module.

### Benefits to separate module

1. We can version them separately, and release `dogma` without having to update
   the testing tools. This is a _pro_ for the releaser, but possibly a _con_ for
   the users.

1. Users that opt not to test, or not to test using our tools don't need to
   download `dogmatest` at all. This isn't a particularly strong argument.

1. We can make BC breaking changes to `dogmatest`, without having to make a new
   major release of `dogma`. In that case, we need to document which major
   versions of `dogmatest` support which major versions of `dogma`.

### Benefits to a single module

1. The user doesn't need to determine which `dogmatest` version to use with
   their application; compatible tools are always available right from `dogma`.
   If we want to encourage users to test their domain logic using these
   utilities, users shouldn't need to install anything extra to use them.

1. As mentioned in [#16](https://github.com/dogmatiq/dogma/issues/16), moving
   the testing tools to their own module also means moving the example code
   elsewhere. However, we have since already decided to move the example code to
   a separate module in [ADR-7](0007-location-of-examples.md).

## Decision

For the same reasons [ADR-7](0007-location-of-examples.md) we've decided to
implement testing tools in their own module.

## Consequences

As always, introducing more repositories increases the overhead of dependency
management for Dogmatiq maintainers. However, keeping code that isn't directly
related to interoperability outside of `dogma` means that a
backwards-incompatible change to that code never forces a new major version of
`dogma`.

We will need to make it clear which `dogmatest` versions work with which `dogma`
versions in the documentation for both projects. We may end up bumping the major
version of `dogmatest` without bumping the major version of `dogma`. However, we
should probably at least _prefer_ to keep their major versions in lock-step.

<!-- references -->

[`dogmatiq/testkit`]: https://github.com/dogmatiq/testkit
