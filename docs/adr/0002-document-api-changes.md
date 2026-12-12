# 2. Document API changes

Date: 2018-12-07

## Status

Accepted

## Context

We need to advertise a meaningful history of changes to the Dogma API
specification for both application developers and engine developers.

The history should identify each type of change explicitly, and draw special
attention to changes that aren't backwards compatible.

### Proposals

- Maintain a `CHANGELOG.md` as per the recommendations of [Keep a Changelog]
- Additionally, begin changelog entries that describe a BC break with `**[BC]**`
- Periodically tag releases, using [semantic versioning]

## Decision

We will maintain a changelog as per [Keep a Changelog], and add each unreleased
change to it as we make it.

We will name Git tags according to the rules of [semantic versioning], and
prefix each tag name with a `v` as [Go modules] requires.

## Consequences

Developers will have a single source of information about changes to the API.

The version number shows whether two versions are compatible.

<!-- references -->

[Keep a Changelog]: https://keepachangelog.com/en/1.0.0/
[semantic versioning]: https://semver.org/spec/v2.0.0.html
[Go modules]: https://github.com/golang/go/wiki/Modules#modules
