package domain

import "time"

// OrderStatus ...
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusCompleted OrderStatus = "completed"
)

// ChangeTracker tracks dirty fields (simplified for example).
type ChangeTracker struct {
	dirty bool
}

func (c *ChangeTracker) MarkDirty() { c.dirty = true }
func (c *ChangeTracker) Dirty() bool { return c.dirty }

// Order aggregate with events.
type Order struct {
	id          string
	customerID  string
	totalAmount int64
	status      OrderStatus
	completedAt time.Time

	Changes *ChangeTracker
	Events  *EventRaiser
}

// NewOrder creates a new order (pending).
func NewOrder(id, customerID string, totalAmount int64) *Order {
	return &Order{
		id:          id,
		customerID:  customerID,
		totalAmount: totalAmount,
		status:      OrderStatusPending,
		Changes:     &ChangeTracker{},
		Events:      NewEventRaiser(),
	}
}

// ID ...
func (o *Order) ID() string { return o.id }

// CustomerID ...
func (o *Order) CustomerID() string { return o.customerID }

// TotalAmount ...
func (o *Order) TotalAmount() int64 { return o.totalAmount }

// Status ...
func (o *Order) Status() OrderStatus { return o.status }

// CompletedAt ...
func (o *Order) CompletedAt() time.Time { return o.completedAt }

// Complete completes the order and raises OrderCompletedEvent.
func (o *Order) Complete(now time.Time) error {
	if o.status == OrderStatusCompleted {
		return nil
	}
	o.status = OrderStatusCompleted
	o.completedAt = now
	o.Changes.MarkDirty()
	o.Events.Raise(&OrderCompletedEvent{
		OrderID:     o.id,
		CustomerID:  o.customerID,
		TotalAmount: o.totalAmount,
		CompletedAt: now,
	})
	return nil
}
