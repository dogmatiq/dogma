# 4. ADR process

Date: 2018-12-07

## Status

Accepted

## Context

We need a documented process for proposing, discussing, and ultimately accepting
or rejecting ADRs via pull requests.

## Decision

We have decided to adopt a process that favors rapid changes, at least while the
project is in its infancy. To this end, we will accept PRs that merge ADRs in
the `proposed` status to `main`. The PRs may contain related code changes.

Whenever we merge a `proposed` ADR to `main`, we create a GitHub issue to
capture discussion about it, and give the issue the `adr` label.

We must resolve each `proposed` ADR on `main`, either by approving it, or by
rejecting it and reverting any associated code changes.

## Consequences

This approach lets project maintainers proceed with changes without waiting for
each ADR's acceptance, while still documenting their decisions and giving us a
standard way to discuss them.

This comes at the cost of being potentially "expensive" at release time. We feel
this is an acceptable compromise before the first major release.
