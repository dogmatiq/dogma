# 11. Message timing information

Date: 2019-07-05

## Status

Accepted

## Context

We need to decide whether the API should expose message timing information. In
this context "timing information" refers to important points in time throughout
the lifecycle of a message.

The initial rationale for _not_ exposing these timestamps was that any business
logic that depends on time in some way should explicitly include any timing
information within the message itself. We call such logic "time-based" and the
approach of including explicit timing information "modeling time".

## Decision

The following sections focus on each of the message roles, their respective
timestamps of interest, and the decisions made in each case.

### Command messages

We believe the existing requirement that the application "model time" is still
appropriate for command messages. The time at which the application creates or
enqueues the command message is irrelevant. The message itself should include
any timing information that the domain logic needs.

**We have decided not to expose the command creation time.**

### Event messages

The time at which a handler records an event is a fundamental property of the
event itself. Put another way, every event occurs at some time regardless of
whether the domain is time-based.

Furthermore, the time at which the event occurs may be relevant to some
ancillary domain logic that the event _triggers_, even if the aggregate that
_produced_ the event has no time-based logic.

Chapter 8 of [Implementing Domain Driven Design], in the "Modeling Events"
section, supports including the "occurred time" as a fundamental property of the
event.

**We have decided to include a `RecordedAt()` method on `ProcessEventScope` and
`ProjectionEventScope`.**

In actuality, we had already added a `Time()` method to `ProjectionEventScope`
without any supporting ADR. We will rename this method.

### Timeout messages

The time for which a process schedules a timeout message is a fundamental
property of the timeout concept.

By definition, the use of a timeout message indicates that there is time-based
logic. It seems like an unnecessary imposition to require the application
developer to include the scheduled time in the message.

**We have decided to include a `ScheduledFor()` method on
`ProcessTimeoutScope`.**

## Consequences

As a result of this ADR it's easier for application developers to implement
time-based logic.

Engine implementations must now record the time at which events occur. This
wasn't necessarily true before, but it's likely that most engines did so anyway.

<!-- references -->

[Implementing Domain Driven Design]:
  https://www.amazon.com/Implementing-Domain-Driven-Design-Vaughn-Vernon/dp/0321834577
