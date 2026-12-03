# Dogma documentation

This directory holds Dogma's long-form documentation. Each document is one of
the four types in the [Diátaxis] framework. For details of individual types and
methods, see the [API documentation].

## Explanation

Documents that build understanding of how Dogma works, and why.

- [Concepts] — a primer on Dogma's core concepts. Start here.
- [Root state compatibility] — what can go wrong when a new version of your
  application reads aggregate or process root data stored by an old version.
- [Event history for new handlers and routes] — which historical events a
  handler receives when you add it, add a route to it, or reset it.
- [Architecture decision records] — the decisions behind the design of the API.

## Reference

Documents to consult for specific facts.

- [Glossary] — a central reference for Dogma's terminology.
- [Handler type comparison] — a comparison of Dogma's four message handler
  types.
- [Message kind comparison] — a comparison of Dogma's three message kinds.

## Tutorials and how-to guides

There are none yet. In the meantime, [`dogmatiq/example`] is a minimal example
application with basic banking features.

## Contributing

- [Prose style] — conventions for writing these documents.

<!-- documents -->

[architecture decision records]: adr/README.md
[concepts]: concepts.md
[event history for new handlers and routes]: event-history-for-new-handlers-and-routes.md
[glossary]: glossary.md
[handler type comparison]: handler-type-comparison.md
[message kind comparison]: message-type-comparison.md
[prose style]: style.md
[root state compatibility]: root-state-compatibility.md

<!-- references -->

[`dogmatiq/example`]: https://github.com/dogmatiq/example
[api documentation]: https://pkg.go.dev/github.com/dogmatiq/dogma
[diátaxis]: https://diataxis.fr/
