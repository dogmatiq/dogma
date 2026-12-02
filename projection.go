package dogma

import (
	"context"
	"time"
	"uuid"
)

// A ProjectionMessageHandler builds a denormalized view of the application's
// state that's optimized for querying.
//
// It handles [Event] messages to build and update projections - partial
// representations of application state tailored to specific use cases. For
// example, a projection might contain a list of customers with active shopping
// carts.
//
// Each event belongs to an ordered event stream, identified by a UUID. The
// engine delivers events in the order they appear on the stream, using a
// numeric offset to represent each event's position.
//
// A single projection may receive events from multiple streams, which may
// belong to different applications.
//
// To ensure exactly-once event processing, the handler must implement
// optimistic concurrency control (OCC) based on each event's position within an
// event stream. The [github.com/dogmatiq/projectionkit] module provides
// adaptors for popular databases, like PostgreSQL and DynamoDB, that handle the
// OCC details.
//
// When a new event route is added to an existing projection, the engine does
// not guarantee delivery of historical events of the new type. Some, all, or
// none of the historical events may be delivered, depending on the engine's
// consumption tracking. Call [ProjectionMessageHandler].Reset to clear all
// checkpoint offsets and rebuild the projection from a complete event history.
//
// The engine may call the handler's methods from multiple goroutines
// concurrently.
type ProjectionMessageHandler interface {
	// Configure declares the handler's configuration by calling methods on c.
	//
	// The configuration includes the handler's identity and message routes.
	//
	// The engine calls this method at least once during startup. It must
	// produce the same configuration each time it's called.
	Configure(c ProjectionConfigurer)

	// HandleEvent updates the projection to reflect the occurrence of an
	// [Event].
	//
	// The [ProjectionEventScope] s exposes the ID of the event stream to which
	// the incoming event belongs, the event's offset within that stream, and
	// the checkpoint offset at which the engine expects the handler to resume
	// consuming from the stream.
	//
	// If the engine and handler agree on the checkpoint offset, the handler
	// must atomically apply the event and update its checkpoint offset to one
	// greater than the incoming event's offset. Otherwise, the handler must not
	// modify any data.
	//
	// In either case, the method returns cp, the new checkpoint offset for this
	// stream. If cp is one greater than the offset of the incoming event, the
	// engine considers the event handled successfully. Otherwise, an OCC
	// conflict has occurred, and the engine resumes delivering events starting
	// at cp.
	//
	// A non-nil error indicates that the handler encountered a runtime problem
	// other than an OCC conflict.
	//
	// The engine arranges events on streams such that it delivers all events
	// within a single scope in the order they occurred. It also preserves the
	// order of events from a single aggregate instance, even across scopes. It
	// doesn't guarantee the relative delivery order of events from different
	// handlers or aggregate instances.
	//
	// The handler may retain or mutate e and the values within it.
	//
	// See:
	//  - [ProjectionEventScope].StreamID
	//  - [ProjectionEventScope].Offset
	//  - [ProjectionEventScope].CheckpointOffset
	HandleEvent(
		ctx context.Context,
		s ProjectionEventScope,
		e Event,
	) (cp uint64, err error)

	// CheckpointOffset returns the offset at which the handler expects to
	// resume handling events from a specific stream.
	//
	// id is the RFC 9562 UUID that identifies the event stream.
	CheckpointOffset(ctx context.Context, id uuid.UUID) (uint64, error)

	// AdvanceCheckpointOffset moves the handler's checkpoint offset for a
	// stream forward without handling an event.
	//
	// The engine may call this method after skipping events that the handler
	// doesn't consume, so that it doesn't need to read past those events again
	// when it resumes consuming from the stream.
	//
	// The [ProjectionAdvanceCheckpointOffsetScope] s exposes the ID of the event
	// stream, the checkpoint offset at which the engine expects the handler to
	// resume consuming from the stream, and the new checkpoint offset. The
	// engine guarantees that the new checkpoint offset is always greater than
	// the current one. Use [ProjectionMessageHandler].Reset to move a
	// checkpoint offset backwards.
	//
	// If the engine and handler agree on the checkpoint offset, the handler
	// must atomically update its checkpoint offset to the new checkpoint
	// offset. Otherwise, the handler must not modify any data.
	//
	// In either case, the method returns cp, the handler's checkpoint offset
	// for this stream. If cp is equal to the new checkpoint offset, the engine
	// considers the checkpoint offset advanced successfully. Otherwise, an OCC conflict has
	// occurred, and the engine resumes delivering events starting at cp.
	//
	// A non-nil error indicates that the handler encountered a runtime problem
	// other than an OCC conflict.
	//
	// Not all projections can advance a checkpoint offset without handling an
	// event. Embed [NoAdvanceCheckpointOffsetBehavior] in the handler to indicate
	// that it's not supported. If the method returns [ErrNotSupported], the
	// engine must not call it again for this handler.
	//
	// The handler may update other data in the same atomic operation, such as
	// a timestamp that records how up to date the projection is.
	//
	// See:
	//  - [ProjectionAdvanceCheckpointOffsetScope].StreamID
	//  - [ProjectionAdvanceCheckpointOffsetScope].CheckpointOffset
	//  - [ProjectionAdvanceCheckpointOffsetScope].NewCheckpointOffset
	AdvanceCheckpointOffset(
		ctx context.Context,
		s ProjectionAdvanceCheckpointOffsetScope,
	) (cp uint64, err error)

	// Compact reduces the projection's size by removing or consolidating data.
	//
	// The handler might delete obsolete entries, merge fine-grained data into
	// summaries, or move old data to archival storage. The specific strategy
	// depends on the projection's purpose and access patterns.
	//
	// The implementation should perform compaction incrementally to make some
	// progress even if ctx reaches its deadline.
	//
	// The engine may call this method at any time, including in parallel with
	// handling an event.
	//
	// Not all projections need compaction. Embed [NoCompactBehavior] in the
	// handler to indicate compaction not required.
	Compact(ctx context.Context, s ProjectionCompactScope) error

	// Reset clears all projection data and checkpoint offsets such that the
	// projection data is rebuilt by handling all historical events.
	//
	// Not all projections can be reset. Embed [NoResetBehavior] in the handler
	// to indicate that reset is not supported.
	Reset(ctx context.Context, s ProjectionResetScope) error
}

// ProjectionConfigurer is the interface that a [ProjectionMessageHandler] uses
// to declare its configuration.
//
// The engine provides the implementation to
// [ProjectionMessageHandler].Configure during startup.
type ProjectionConfigurer interface {
	HandlerConfigurer

	// Routes declares the message types that the handler consumes.
	//
	// It accepts routes created by [HandlesEvent].
	Routes(...ProjectionRoute)

	// ConcurrencyPreference provides a hint to the engine as to the best way to
	// handle concurrent messages for this handler.
	//
	// The default is [MaximizeConcurrency].
	ConcurrencyPreference(ConcurrencyPreference)
}

// ProjectionEventScope represents the context within which a
// [ProjectionMessageHandler] handles an [Event] message.
type ProjectionEventScope interface {
	HandlerScope

	// MessageID returns the RFC 9562 UUID that uniquely identifies the
	// [Event]. It's the same every time the engine delivers the event, to any
	// handler.
	MessageID() uuid.UUID

	// RecordedAt returns the time at which the [Event] occurred.
	RecordedAt() time.Time

	// StreamID returns the RFC 9562 UUID that identifies the event stream to
	// which the [Event] belongs.
	StreamID() uuid.UUID

	// Offset returns the event's zero-based offset within the stream.
	//
	// The offset is required for the projection handler to implement optimistic
	// concurrency control (OCC). Avoid depending on the offset for application
	// logic, such as row ordering, because offsets reflect how the engine
	// organizes events into streams, not the application's domain. Derive
	// ordering from event content instead.
	Offset() uint64

	// CheckpointOffset returns the offset from which the handler should resume
	// handling events from this stream, according to the engine.
	//
	// It may be lower than the incoming event's offset when the stream contains
	// event types that the handler doesn't consume.
	CheckpointOffset() uint64
}

// ProjectionAdvanceCheckpointOffsetScope represents the context within which a
// [ProjectionMessageHandler] advances a checkpoint offset without handling
// an [Event].
type ProjectionAdvanceCheckpointOffsetScope interface {
	HandlerScope

	// StreamID returns the RFC 9562 UUID that identifies the event stream.
	StreamID() uuid.UUID

	// CheckpointOffset returns the offset from which the handler should resume
	// handling events from this stream, according to the engine.
	CheckpointOffset() uint64

	// NewCheckpointOffset returns the checkpoint offset that the handler must
	// store for this stream.
	//
	// It's always greater than
	// [ProjectionAdvanceCheckpointOffsetScope].CheckpointOffset.
	NewCheckpointOffset() uint64

	// RecordedAt returns the time at which the last [Event] that the engine
	// skipped occurred. That's the event at the offset one less than
	// [ProjectionAdvanceCheckpointOffsetScope].NewCheckpointOffset.
	RecordedAt() time.Time
}

// ProjectionCompactScope represents the context within which a
// [ProjectionMessageHandler] compacts its data.
type ProjectionCompactScope interface {
	HandlerScope
}

// ProjectionResetScope represents the context within which a
// [ProjectionMessageHandler] resets its data.
type ProjectionResetScope interface {
	HandlerScope
}

// ProjectionRoute describes a message type that's routed to a
// [ProjectionMessageHandler].
type ProjectionRoute interface {
	MessageRoute
	isProjectionRoute()
}

// NoCompactBehavior is an embeddable type for [ProjectionMessageHandler]
// implementations that don't require compaction.
//
// Embed this type in a [ProjectionMessageHandler] when projection data doesn't
// grow unbounded or when an external system handles compaction.
type NoCompactBehavior struct{}

// Compact returns nil without performing any operations.
func (NoCompactBehavior) Compact(context.Context, ProjectionCompactScope) error {
	return nil
}

// NoResetBehavior is an embeddable type for [ProjectionMessageHandler]
// implementations that don't support resetting their state.
//
// Embed this type in a [ProjectionMessageHandler] when resetting projection
// data isn't feasible or required.
type NoResetBehavior struct{}

// Reset returns an error indicating that reset is not supported.
func (NoResetBehavior) Reset(context.Context, ProjectionResetScope) error {
	return ErrNotSupported
}

// NoAdvanceCheckpointOffsetBehavior is an embeddable type for
// [ProjectionMessageHandler] implementations that don't support advancing a
// checkpoint offset without handling an event.
//
// Embed this type in a [ProjectionMessageHandler] when the projection's
// storage can't advance a checkpoint offset on its own. The engine then reads
// past events that the handler doesn't consume each time it resumes consuming
// a stream.
type NoAdvanceCheckpointOffsetBehavior struct{}

// AdvanceCheckpointOffset returns an error indicating that advancing a
// checkpoint offset without handling an event is not supported.
func (NoAdvanceCheckpointOffsetBehavior) AdvanceCheckpointOffset(
	context.Context,
	ProjectionAdvanceCheckpointOffsetScope,
) (uint64, error) {
	return 0, ErrNotSupported
}
