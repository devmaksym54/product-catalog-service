package domain

// EventRaiser collects domain events from the aggregate.
type EventRaiser struct {
	events []DomainEvent
}

// NewEventRaiser creates an empty EventRaiser.
func NewEventRaiser() *EventRaiser {
	return &EventRaiser{events: make([]DomainEvent, 0)}
}

// Raise appends an event (called from aggregate methods).
func (e *EventRaiser) Raise(event DomainEvent) {
	e.events = append(e.events, event)
}

// Events returns a copy of collected events (e.g. for building outbox mutations).
func (e *EventRaiser) Events() []DomainEvent {
	out := make([]DomainEvent, len(e.events))
	copy(out, e.events)
	return out
}

// Clear clears events after they have been persisted to outbox.
func (e *EventRaiser) Clear() {
	e.events = nil
}
