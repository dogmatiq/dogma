# 33. Generic aggregate and process handlers

Date: 2026-04-25

## Status

Accepted

- References [6. Stateless aggregates and processes][ADR-6]

## Context

`AggregateMessageHandler` and `ProcessMessageHandler` both operate on
application-defined root types that implement the `AggregateRoot` and
`ProcessRoot` interfaces. Today, handler methods accept and return the root as
the interface type rather than the application's concrete type.

This means every handler implementation must type-assert the root it receives.
For example, `AggregateMessageHandler.HandleCommand()` receives an
`AggregateRoot` that the handler must assert to its concrete type before use.
The compiler can't verify these assertions — a mismatch between the concrete
type that `New()` returns and the type that `HandleCommand()` asserts is a
runtime panic, not a compile-time error.

## Decision

We will add a type parameter `R` to the following interfaces, constrained by
`AggregateRoot` or `ProcessRoot` as appropriate:

- `AggregateMessageHandler`
- `AggregateCommandScope`
- `ProcessMessageHandler`
- `ProcessScope`
- `ProcessEventScope`
- `ProcessTimeoutScope`

Engine implementations are unaware of the application's concrete root types, so
they need a way to represent handlers without that information. Rather than
introducing separate "untyped" interfaces, we will use the same generic types
with the constraint interface as the type parameter. For example, an application
defines `AggregateMessageHandler[ShoppingCart]`, but the engine represents the
same handler as `AggregateMessageHandler[AggregateRoot]`.

### Dismissed alternatives

**Separate untyped interfaces.** We considered introducing a parallel set of
interfaces — `UntypedAggregateMessageHandler`, `UntypedAggregateCommandScope`,
and their process equivalents — for engines to use instead of the generic
versions. Separate interfaces make the untyped nature explicit in type names.
However, they double the number of interfaces with no practical benefit: the
scope interfaces are identical to their generic counterparts, and the handler
interfaces still need adapters.

## Consequences

Each handler's `New` method returns `R`, and its message-handling methods
receive `R` directly. The compiler enforces that the root type is consistent
across all of a handler's methods, so type assertions are no longer necessary
unless the handler deliberately uses the interface type as its type parameter.

This is a breaking change to the handler and scope interfaces. Existing code
must add type parameters to references to these types. Handlers that don't want
to adopt a concrete root type can use `AggregateRoot` or `ProcessRoot` as the
type parameter to preserve their current behavior — the generic interfaces work
without a concrete root type.

`NoTimeoutMessagesBehavior` becomes parameterized by `R` because its
`HandleTimeout()` method receives a `ProcessTimeoutScope[R]`.

`StatelessProcessRoot` changes from a package-level variable to an exported
struct type. The current design — a variable holding an interface value — can't
serve as a type parameter. [ADR-6] established the stateless root pattern, and
the struct form preserves the same semantics while being usable as a type
argument.

This change doesn't affect integration and projection handlers. They have no
root types, and they remain non-generic.

No current methods on the scope interfaces use `R`. Because the scope interfaces
already have the type parameter, we can add methods that use `R` later without a
breaking change.

<!-- references -->

[ADR-6]: 0006-stateless-aggregates-and-processes.md
