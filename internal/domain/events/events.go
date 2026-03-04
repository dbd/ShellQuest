package events

type Event interface {
	EventKind() string
}
