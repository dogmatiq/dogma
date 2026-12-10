# 16. Automatic aggregate creation

Date: 2020-11-02

## Status

Accepted

- Amends [3. Aggregate lifetime control](0003-aggregate-lifetime-control.md)

## Context

After implementing multiple real engines and business domains, we have found
that the rules about the order in which a handler can call
`AggregateCommandScope.Create()`, `Root()`, `RecordEvent()`, and `Destroy()`
tend to lead to overly cumbersome implementations.

### Effect on handler implementations

From the perspective of a handler implementer, there are numerous subtle
interactions between the aggregate instance's "state of existence" and the
domain logic.

Perhaps the most egregious is the requirement that an instance already exist
before the handler calls `Root()`. This means that the handler can't use the
state of the aggregate root to decide which events to record without first
creating the instance. A less obvious problem is that the engine must panic if
the handler calls `Create()` but doesn't call `RecordEvent()` within the same
scope.

The net result of this is that the handler becomes as concerned with whether the
instance exists as with the actual business logic. The subtle interactions
between the domain implementation (especially when located within methods of the
aggregate root) and the handler itself are difficult to glean by reading the
code, and hard to reason about.

In summary, the semantics of `Create()` don't help the handler implementer to
implement their domain logic in a clear and concise way.

### Effect on engine implementations

From the perspective of an engine implementer, the scope seems to need a
non-trivial amount of validation logic to verify that the application code uses
it correctly, even though the engine doesn't really benefit from these
requirements.

For example, event-sourced engine implementations tend to call
`AggregateMessageHandler.New()` to construct a new instance before applying
historical events via `ApplyEvent()`. This means that the engine constructs the
root instance in memory before it even calls `HandleCommand()`. The requirement
that `Root()` panic if the instance doesn't exist doesn't save the engine from
constructing the in-memory root value.

## Decision

- Remove `AggregateCommandScope.Create()`.
- Remove `AggregateCommandScope.Exists()`.
- Allow handlers to call `AggregateCommandScope.Root()` at any time.
- Allow handlers to call `AggregateCommandScope.Destroy()` at any time.
- Remove `StatelessAggregateRoot` and `StatelessAggregateBehavior`. Once the
  public API no longer has a notion of "existence", a stateless aggregate
  becomes nonsensical.
- Reinstate the hard requirement that handlers panic with `UnexpectedMessage`
  when the engine passes them a message to handle, but their configuration
  doesn't include that message's type. Removing the requirement to call
  `Create()` should simplify the dispatching logic enough that the panic needs
  no extra logic.

In essence, the engine "automatically creates" the aggregate instance the first
time the handler records an event.

## Consequences

This should simplify implementations of both `AggregateMessageHandler` by
application developers and `AggregateCommandScope` by engine developers.

Handler implementations should become more directly based purely on domain
logic. Note that along with the removal of `StatelessAggregateRoot`, some
aggregate implementations will require an additional type declaration for their
root value.

The removal of `Create()` does mean that engines no longer get an explicit
request to create an instance. However, since the only way to change state is to
record events, we expect this to be a straightforward change to existing engine
implementations.
