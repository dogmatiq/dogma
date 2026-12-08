# 18. Compacting projection data

Date: 2020-11-11

## Status

Accepted

## Context

Many projections produce data that's only useful for a limited period of time.

An application developer needs to consider how long to keep projection data, and
ideally implement measures to remove any unnecessary data.

Often the projection can remove such data when some future event occurs.
However, in some cases there is no future event that appropriately indicates
that the projection no longer needs the data.

We found a real example of this in an SQL projection. The projection inserts a
row each time a user performs a specific action. The application reads these
rows to enforce a "cool down", which stops the user from repeating that action
within a set time.

An event triggers the insert, but the data becomes unnecessary whenever the
"cool down" time has elapsed.

In this case, the "cool down" wasn't part of the business logic. It was a limit
that the API imposed, so processes and timeout messages weren't the right
solution.

## Decision

We have decided to add a `Compact()` method to `ProjectionMessageHandler`.

The implementation of `Compact()` can modify the projection's data by whatever
means is appropriate, removing unnecessary data while the projection still
serves its purpose.

## Consequences

### Engine complexity

This change makes engines more complex to implement, though applications could
already compact their data outside the engine. To keep that complexity low, we
haven't given the projection handler any way to schedule compaction at specific
times.

### Backwards compatibility

Every existing projection implementation now requires an additional method, even
if it doesn't need compaction. Developers can embed the `NoCompactBehavior`
struct within a `ProjectionMessageHandler` implementation to provide a no-op
implementation of `Compact()`.

### First-class compaction

Making compaction a first-class feature of the projection interface encourages
application developers to think about the lifetime of the projection's data and
how to clean it up, which they might otherwise overlook.

### Compaction in tests

We can update `dogmatiq/testkit` to perform compaction whenever it routes an
event to a projection, ensuring that tests actually run the compaction code, and
that it doesn't interfere with the regular operation of the projection.

### Optimal scheduling of compaction

Many aspects of an engine's behavior are engine-specific. By giving the engine
control over when compaction occurs, we allow engine implementers to make
informed decisions about when it's appropriate to perform compaction.

For example, an engine may perform compaction only when there is a period of low
event activity.

Engine implementations that use clustering and/or sharding techniques might
schedule compaction to occur on a single node.
