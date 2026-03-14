package events

// Event is a domain event produced by the intent pipeline. Slices of Event are
// returned by resolvers, fed into state.Reduce, and used by the controller to
// open reaction windows. Events are never emitted through a trace.Sink.
type Event interface {
	// EventKind returns a human-readable name for the event type.
	EventKind() string
}
