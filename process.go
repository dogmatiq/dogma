package dogma

import (
	"context"
	"errors"
	"time"
	"uuid"
)

// A ProcessMessageHandler encapsulates an application's "workflow" logic, which
// makes stateful decisions that span multiple [Command] messages.
//
// It handles [Event] messages and executes [Command] to enact further
// application state changes. It may also schedule [Deadline] messages to perform
// actions at specific times. For example, to send a reminder if a customer
// hasn't completed the checkout process within one hour.
//
// Each process message handler typically manages multiple instances, where each
// instance represents a distinct occurrence of the process. For example, a
// shopping cart checkout process might use one instance per customer.
//
// Process message handlers coordinate state changes that involve some
// combination of multiple aggregate instances, integrations with external
// systems, and time-based logic. As a general rule, they should implement only
// workflow logic. For example, a process might decide when to refund a
// customer's purchase, but shouldn't calculate the refund amount or interact
// directly with the payment processor.
//
// Adding an event route to an existing process doesn't guarantee delivery of
// the historical events of the new type. The engine may deliver some, all, or
// none of them, depending on how it tracks which events the process has
// consumed.
//
// The engine may call the handler's methods from multiple goroutines
// concurrently.
//
// R is the application-defined [ProcessRoot] type for this handler.
type ProcessMessageHandler[R ProcessRoot] interface {
	// Configure declares the handler's configuration by calling methods on c.
	//
	// The configuration includes the handler's identity and message routes.
	//
	// The engine calls this method at least once during startup. It must
	// produce the same configuration each time it's called.
	Configure(c ProcessConfigurer)

	// New returns a new value of R representing the initial state of a
	// process instance.
	//
	// The engine calls this method to get a "blank slate" when handling the
	// first [Event] for a new instance. Unlike aggregates, the engine doesn't
	// reconstruct process state from historical events.
	//
	// Not all processes maintain state. Embed [StatelessProcessBehavior] in the
	// handler implementation to indicate that the process is stateless.
	New() R

	// RouteEventToInstance returns the ID of the process instance that e
	// targets.
	//
	// If ok is false, the handler ignores the event. Otherwise, the returned ID
	// uniquely identifies the target instance. For example, in a shopping cart
	// checkout process, the instance ID might be the customer's ID. The
	// recommended format is an RFC 9562 UUID.
	//
	// The ID must be between 1 and 1024 bytes of valid UTF-8, and must not
	// contain the NUL character (U+0000).
	//
	// Events routed to the same instance operate on the same state. There's no
	// need to create an instance in advance: it "exists" once the handler
	// modifies its [ProcessRoot], executes a [Command], or schedules a
	// [Deadline] against it.
	//
	// The engine calls this method before handling the [Event]. The
	// implementation may query external data, such as the application's
	// projections, but this isn't recommended. Wherever possible, it should
	// derive the ID from information within e.
	//
	// If the process instance identified by the returned ID has ended, the
	// engine ignores the event.
	RouteEventToInstance(
		ctx context.Context,
		e Event,
	) (id string, ok bool, err error)

	// HandleEvent begins or advances a process in response to an [Event]
	// message.
	//
	// r is the [ProcessRoot] for the instance that the event targets, as
	// determined by [ProcessMessageHandler].RouteEventToInstance. It reflects
	// the state of the targeted instance after handling any prior [Event] or
	// [Deadline] messages.
	//
	// The implementation may change the instance's state, execute [Command]
	// messages, schedule [Deadline] messages, or end the process. It may query
	// external data, such as the application's projections, but this isn't
	// recommended. Wherever possible, logic should depend solely on information
	// within r, s, and e.
	//
	// Treat r as read-only. To change the instance's state, pass
	// [ProcessScope].Mutate a function that changes the root it receives. Once
	// Mutate returns, r reflects the change.
	//
	// The engine atomically persists the state changes, events, and deadlines
	// produced by exactly one successful invocation of this method for each
	// event message. It doesn't guarantee the order, number, or concurrency of
	// those attempts. Generally, the implementation doesn't need to perform any
	// synchronization or idempotency checks.
	//
	// The engine delivers all [Event] messages recorded within a single scope
	// in the order they occurred. It also preserves the order of events from a
	// single aggregate instance, even across scopes. It doesn't guarantee the
	// relative delivery order of events from different handlers or aggregate
	// instances.
	//
	// The handler may retain or mutate e and the values within it.
	HandleEvent(
		ctx context.Context,
		r R,
		s ProcessEventScope[R],
		e Event,
	) error

	// HandleDeadline advances a process in response to a [Deadline] message.
	//
	// r is the [ProcessRoot] for the instance that scheduled the deadline. It
	// reflects the state of the targeted instance after handling any prior
	// [Event] or [Deadline] messages.
	//
	// The implementation may change the instance's state, execute [Command]
	// messages, schedule [Deadline] messages, or end the process. It may query
	// external data, such as the application's projections, but this isn't
	// recommended. Wherever possible, logic should depend solely on information
	// within r, s, and d.
	//
	// Treat r as read-only. To change the instance's state, pass
	// [ProcessScope].Mutate a function that changes the root it receives. Once
	// Mutate returns, r reflects the change.
	//
	// The engine atomically persists the state changes, events, and deadlines
	// produced by exactly one successful invocation of this method for each
	// deadline message. It doesn't guarantee the order, number, or concurrency
	// of those attempts. Generally, the implementation doesn't need to perform
	// any synchronization or idempotency checks.
	//
	// The engine attempts to deliver deadline messages at their scheduled time.
	// It may deliver them later when recovering from downtime or retrying after
	// a failure. It doesn't guarantee the relative delivery order of deadline
	// messages with the same scheduled time.
	//
	// Not all processes use deadlines. Embed [NoDeadlineMessagesBehavior] in
	// the handler implementation to indicate that deadline messages aren't
	// used.
	//
	// The handler may retain or mutate d and the values within it.
	HandleDeadline(
		ctx context.Context,
		r R,
		s ProcessDeadlineScope[R],
		d Deadline,
	) error
}

// A ProcessRoot is an interface for an application's representation of a
// process instance used within [ProcessMessageHandler] implementations.
//
// It encapsulates process logic and provides a way to inspect the current state
// when making decisions about which commands to execute and which deadlines to
// schedule.
type ProcessRoot interface {
	// ProcessInstanceDescription returns a human-readable description of the
	// process instance's current state, for use in logging and telemetry.
	//
	// The description should be clear and relevant to developers and
	// non-technical stakeholders familiar with the application's domain.
	// It's not intended for display to end users.
	//
	// The description shouldn't include the instance's identity.
	//
	// ended is true if the handler has called [ProcessScope].End for this
	// instance. The description may reflect this, for example by using past
	// tense to indicate that the process has completed.
	//
	// The description should fit on a single line of 120 characters or fewer.
	// The engine may truncate longer descriptions when it stores or displays
	// them.
	//
	// Use lowercase with no trailing punctuation. Omit sensitive
	// information. For example: "awaiting seller response, offer placed".
	//
	// Return an empty string if the instance has no meaningful state to
	// describe.
	ProcessInstanceDescription(ended bool) string

	// MarshalBinary returns a binary representation of the process instance's
	// current state.
	MarshalBinary() ([]byte, error)

	// UnmarshalBinary populates the process instance's state from its binary
	// representation.
	//
	// The implementation must copy any part of data that it keeps after
	// returning, because the engine may reuse that memory.
	UnmarshalBinary(data []byte) error
}

// ProcessConfigurer is the interface that a [ProcessMessageHandler] uses to
// declare its configuration.
//
// The engine provides the implementation to [ProcessMessageHandler].Configure
// during startup.
type ProcessConfigurer interface {
	HandlerConfigurer

	// Routes declares the message types that the handler consumes and produces.
	//
	// It accepts routes created by [HandlesEvent], [ExecutesCommand], and
	// [SchedulesDeadline].
	Routes(...ProcessRoute)
}

// ProcessScope represents the context within which a [ProcessMessageHandler]
// handles a message.
//
// Each kind of message handled by a process message handler has a corresponding
// scope type that extends this interface:
//
//   - [ProcessEventScope]
//   - [ProcessDeadlineScope]
//
// R is the application-defined [ProcessRoot] type for this handler.
type ProcessScope[R ProcessRoot] interface {
	HandlerScope

	// InstanceID returns the ID of the process instance that the message
	// targets.
	//
	// When handling an [Event] message, it returns the ID produced by
	// [ProcessMessageHandler].RouteEventToInstance during routing.
	//
	// When handling a [Deadline] message, it returns the ID of the instance
	// that scheduled the deadline.
	//
	// The ID is between 1 and 1024 bytes of valid UTF-8, and doesn't contain
	// the NUL character (U+0000).
	InstanceID() string

	// Mutate changes the process instance's state by calling fn, making the
	// state changes visible to the handler immediately.
	//
	// fn receives mr, the instance's current root, and changes it in place.
	//
	// fn must not call any methods on the scope, and must not have side-effects
	// beyond changing mr, because the engine may skip the call to fn, for
	// example when the root is a [StatelessProcessRoot]. Decide whether and how
	// to change the root before calling Mutate.
	//
	// fn must not read the r parameter of [ProcessMessageHandler].HandleEvent
	// or [ProcessMessageHandler].HandleDeadline. It must read and change mr
	// instead.
	//
	// It's acceptable for fn to have no net effect, such as when it sets a
	// field to the value it already holds.
	//
	// The handler may call Mutate more than once.
	//
	// This method panics if the process instance has ended.
	Mutate(fn func(mr R))

	// End signals the end of a process.
	//
	// The engine discards the instance's state, cancels any pending [Deadline]
	// messages. It ignores any future messages that target the ended instance.
	End()

	// ExecuteCommand submits a [Command] for execution.
	//
	// The engine persists all commands and deadlines produced within this scope
	// in a single atomic operation after the [ProcessMessageHandler] finishes
	// handling the inbound message. If the handler returns a non-nil error, the
	// engine discards the messages.
	//
	// This method panics if the process instance has ended.
	ExecuteCommand(Command)

	// ScheduleDeadline schedules a [Deadline] message for the specified time.
	//
	// The engine persists all commands and deadlines produced within this scope
	// in a single atomic operation after the [ProcessMessageHandler] finishes
	// handling the inbound message. If the handler returns a non-nil error, the
	// engine discards the messages.
	//
	// This method panics if the process instance has ended.
	ScheduleDeadline(Deadline, time.Time)
}

// ProcessEventScope represents the context within which a
// [ProcessMessageHandler] handles an [Event] message.
//
// R is the application-defined [ProcessRoot] type for this handler.
type ProcessEventScope[R ProcessRoot] interface {
	ProcessScope[R]

	// MessageID returns the RFC 9562 UUID that uniquely identifies the inbound
	// [Event]. It's the same every time the engine delivers the event, to any
	// handler.
	MessageID() uuid.UUID

	// RecordedAt returns the time at which the inbound [Event] occurred.
	RecordedAt() time.Time
}

// ProcessDeadlineScope represents the context within which a
// [ProcessMessageHandler] handles a [Deadline] message.
//
// R is the application-defined [ProcessRoot] type for this handler.
type ProcessDeadlineScope[R ProcessRoot] interface {
	ProcessScope[R]

	// MessageID returns the RFC 9562 UUID that uniquely identifies the
	// [Deadline] message. It's the same every time the engine delivers the
	// deadline message.
	MessageID() uuid.UUID

	// ScheduledFor returns the time at which the deadline message is due.
	//
	// Even though the engine attempts to deliver deadline messages at their
	// scheduled time, it may deliver them later when recovering from downtime
	// or retrying after a failure.
	ScheduledFor() time.Time
}

// ProcessRoute describes a message type that's routed to or from a
// [ProcessMessageHandler].
type ProcessRoute interface {
	MessageRoute
	isProcessRoute()
}

// NoDeadlineMessagesBehavior is an embeddable type for [ProcessMessageHandler]
// implementations that don't use [Deadline] messages.
//
// Embed this type in a [ProcessMessageHandler] to signal that the handler
// doesn't schedule deadlines and to avoid boilerplate code that's never
// used.
//
// R is the application-defined [ProcessRoot] type for this handler.
type NoDeadlineMessagesBehavior[R ProcessRoot] struct{}

// HandleDeadline panics with the [UnexpectedMessage] value.
func (NoDeadlineMessagesBehavior[R]) HandleDeadline(
	context.Context,
	R,
	ProcessDeadlineScope[R],
	Deadline,
) error {
	panic(UnexpectedMessage)
}

// StatelessProcessBehavior is an embeddable type for [ProcessMessageHandler]
// implementations that don't maintain any state.
//
// Embed this type in a [ProcessMessageHandler] to signal that the handler is
// stateless and to avoid boilerplate code that's never used.
type StatelessProcessBehavior struct{}

var statelessProcessRoot StatelessProcessRoot

// New returns a pointer to a shared [StatelessProcessRoot].
func (StatelessProcessBehavior) New() *StatelessProcessRoot {
	return &statelessProcessRoot
}

// StatelessProcessRoot is an empty [ProcessRoot] for processes that don't
// maintain any state.
//
// Embed [StatelessProcessBehavior] in a [ProcessMessageHandler] to use this
// type as its [ProcessRoot] implementation.
//
// The engine may provide optimized persistence for stateless processes that use
// this type.
type StatelessProcessRoot struct{}

// ProcessInstanceDescription returns an empty string, as stateless processes
// have no meaningful state to describe.
func (*StatelessProcessRoot) ProcessInstanceDescription(bool) string {
	return ""
}

// MarshalBinary returns nil, as stateless processes have no state to persist.
func (*StatelessProcessRoot) MarshalBinary() ([]byte, error) {
	return nil, nil
}

// UnmarshalBinary returns an error if data is non-empty, as stateless
// processes have no state to restore.
func (*StatelessProcessRoot) UnmarshalBinary(data []byte) error {
	if len(data) != 0 {
		return errors.New("cannot unmarshal non-empty data into stateless process")
	}
	return nil
}

// UntypedProcessMessageHandler returns a type-erased adapter for h that
// implements [ProcessMessageHandler] with [ProcessRoot] as the type parameter.
//
// If h already has [ProcessRoot] as its type parameter,
// UntypedProcessMessageHandler returns h unchanged.
//
// Use [UnwrapHandler] to recover the original handler from the returned value.
func UntypedProcessMessageHandler[R ProcessRoot](h ProcessMessageHandler[R]) ProcessMessageHandler[ProcessRoot] {
	if h == nil {
		panic("handler cannot be nil")
	}

	if u, ok := any(h).(ProcessMessageHandler[ProcessRoot]); ok {
		return u
	}

	return &untypedProcessMessageHandler[R]{h}
}

// untypedProcessMessageHandler adapts a [ProcessMessageHandler] to
// [ProcessMessageHandler] with [ProcessRoot] as the type parameter by
// performing type assertions on the [ProcessRoot].
type untypedProcessMessageHandler[R ProcessRoot] struct {
	handler ProcessMessageHandler[R]
}

func (a *untypedProcessMessageHandler[R]) Configure(c ProcessConfigurer) {
	a.handler.Configure(c)
}

func (a *untypedProcessMessageHandler[R]) New() ProcessRoot {
	return a.handler.New()
}

func (a *untypedProcessMessageHandler[R]) RouteEventToInstance(
	ctx context.Context,
	e Event,
) (string, bool, error) {
	return a.handler.RouteEventToInstance(ctx, e)
}

func (a *untypedProcessMessageHandler[R]) HandleEvent(
	ctx context.Context,
	r ProcessRoot,
	s ProcessEventScope[ProcessRoot],
	e Event,
) error {
	return a.handler.HandleEvent(
		ctx,
		r.(R),
		untypedProcessEventScope[R]{s},
		e,
	)
}

func (a *untypedProcessMessageHandler[R]) HandleDeadline(
	ctx context.Context,
	r ProcessRoot,
	s ProcessDeadlineScope[ProcessRoot],
	d Deadline,
) error {
	return a.handler.HandleDeadline(
		ctx,
		r.(R),
		untypedProcessDeadlineScope[R]{s},
		d,
	)
}

func (a *untypedProcessMessageHandler[R]) UnwrapHandler() any {
	return a.handler
}

// untypedProcessEventScope adapts a [ProcessEventScope][ProcessRoot] to
// [ProcessEventScope][R] by narrowing the Mutate callback type.
type untypedProcessEventScope[R ProcessRoot] struct {
	ProcessEventScope[ProcessRoot]
}

func (a untypedProcessEventScope[R]) Mutate(fn func(R)) {
	a.ProcessEventScope.Mutate(func(mr ProcessRoot) {
		fn(mr.(R))
	})
}

// untypedProcessDeadlineScope adapts a [ProcessDeadlineScope][ProcessRoot] to
// [ProcessDeadlineScope][R] by narrowing the Mutate callback type.
type untypedProcessDeadlineScope[R ProcessRoot] struct {
	ProcessDeadlineScope[ProcessRoot]
}

func (a untypedProcessDeadlineScope[R]) Mutate(fn func(R)) {
	a.ProcessDeadlineScope.Mutate(func(mr ProcessRoot) {
		fn(mr.(R))
	})
}
