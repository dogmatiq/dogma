package dogma

import "errors"

var (
	// ErrNotSupported indicates that an implementation doesn't support a
	// feature.
	//
	// The following methods may return ErrNotSupported:
	//  - [AggregateRoot].MarshalBinary
	//  - [AggregateRoot].UnmarshalBinary
	//  - [ProjectionMessageHandler].Reset
	//  - [ProjectionMessageHandler].AdvanceCheckpointOffset
	ErrNotSupported = errors.New("not supported")

	// ErrEventObserverNotSatisfied indicates that the engine determined that no
	// further relevant events can occur, but none of the [EventObserver]
	// callbacks passed to [WithEventObserver] had returned satisfied == true.
	//
	// The following methods may return ErrEventObserverNotSatisfied:
	//  - [CommandExecutor].ExecuteCommand
	ErrEventObserverNotSatisfied = errors.New("event observer not satisfied")
)
