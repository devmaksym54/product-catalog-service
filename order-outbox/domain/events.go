package domain

import "time"

// DomainEvent is a marker for events raised by the aggregate.
type DomainEvent interface {
	EventType() string
}

// OrderCompletedEvent is raised when an order is completed.
type OrderCompletedEvent struct {
	OrderID     string
	CustomerID  string
	TotalAmount int64
	CompletedAt time.Time
}

func (e *OrderCompletedEvent) EventType() string {
	return "order.completed"
}
