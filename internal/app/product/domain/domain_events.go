package domain

import "time"

// DomainEvent is a marker for events raised by the aggregate.
type DomainEvent interface {
	EventType() string
}

// ProductCreatedEvent is raised when a product is created.
type ProductCreatedEvent struct {
	ProductID   string
	Name        string
	Description string
	Category    string
	BasePrice   *Money
	CreatedAt   time.Time
}

func (e *ProductCreatedEvent) EventType() string { return "product.created" }

// ProductUpdatedEvent is raised when product details change.
type ProductUpdatedEvent struct {
	ProductID   string
	Name        string
	Description string
	Category    string
	UpdatedAt   time.Time
}

func (e *ProductUpdatedEvent) EventType() string { return "product.updated" }

// ProductActivatedEvent is raised when product is activated.
type ProductActivatedEvent struct {
	ProductID  string
	OccurredAt time.Time
}

func (e *ProductActivatedEvent) EventType() string { return "product.activated" }

// ProductDeactivatedEvent is raised when product is deactivated.
type ProductDeactivatedEvent struct {
	ProductID  string
	OccurredAt time.Time
}

func (e *ProductDeactivatedEvent) EventType() string { return "product.deactivated" }

// DiscountAppliedEvent is raised when a discount is applied.
type DiscountAppliedEvent struct {
	ProductID    string
	Percent      int64
	StartDate    time.Time
	EndDate      time.Time
	OccurredAt   time.Time
}

func (e *DiscountAppliedEvent) EventType() string { return "discount.applied" }

// DiscountRemovedEvent is raised when discount is removed.
type DiscountRemovedEvent struct {
	ProductID  string
	OccurredAt time.Time
}

func (e *DiscountRemovedEvent) EventType() string { return "discount.removed" }
