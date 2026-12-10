# 27. Message type registry

Date: 2025-07-13

## Status

Accepted

- Referenced by [36. Native UUID type][ADR-36]

## Context

We considered a global message type registry as a possible solution to the
following problems:

- **Message type identification** — The `enginekit/marshaler` package currently
  uses a "portable name" to identify message types for serialization and
  deserialization. The portable name is the unqualified Go type name, or the
  fully qualified Protocol Buffers message name when using Protocol Buffers.
  This approach couples the serialized representation to the Go representation.
  It makes it **difficult to rename or move types after an engine has persisted
  messages of those types**.

- **Message route coupling** — An engine can only get information about message
  types from the route configuration of each handler. If a developer removes a
  message type from a handler's route configuration — for example, because an
  aggregate no longer produces events of that type — the engine has no
  information about that type. This can make it **difficult or impossible to
  handle historical events that the engine has already persisted**.

## Decision

We will introduce a global message type registry that requires developers to
register each message type explicitly before they use it in a handler's routes.

Each registered message type has an [RFC 9562] UUID, which uniquely identifies
the type in serialized messages. Engines will use this UUID instead of the
"portable name".

## Consequences

Developers can rename message types freely, as long as the UUID stays the same.

Engines can access message type metadata independently of routing configuration
by querying the global registry.

Application developers must write additional boilerplate to register each
message type before they use it in a handler's route configuration. Typically,
they register types in an `init()` function. We might choose to implement some
code generation and/or Protocol Buffers plugins to reduce this boilerplate.

Lastly, the registry gives us a way to attach behaviors to message _types_,
rather than message _instances_. This removes the need to call methods on
zero-value messages, a workaround for Go's lack of static methods.

<!-- references -->

[ADR-36]: 0036-native-uuid-type.md
[RFC 9562]: https://datatracker.ietf.org/doc/html/rfc9562
