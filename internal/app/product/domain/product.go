package domain

import "time"

// ProductStatus represents lifecycle state.
type ProductStatus string

const (
	ProductStatusDraft     ProductStatus = "draft"
	ProductStatusActive    ProductStatus = "active"
	ProductStatusInactive  ProductStatus = "inactive"
	ProductStatusArchived  ProductStatus = "archived"
)

// Product is the aggregate root for product management.
type Product struct {
	id          string
	name        string
	description string
	category    string
	basePrice   *Money
	discount    *Discount
	status      ProductStatus
	createdAt   time.Time
	updatedAt   time.Time
	archivedAt  *time.Time
	changes     *ChangeTracker
	events      []DomainEvent
}

// NewProduct creates a new product (for creation use case).
func NewProduct(id, name, description, category string, basePrice *Money, now time.Time) (*Product, error) {
	if basePrice == nil {
		return nil, ErrInvalidPrice
	}
	if name == "" || category == "" {
		return nil, ErrInvalidPrice // use more specific errors if needed
	}
	ct := NewChangeTracker()
	ct.MarkDirty(FieldName)
	ct.MarkDirty(FieldDescription)
	ct.MarkDirty(FieldCategory)
	ct.MarkDirty(FieldBasePrice)
	ct.MarkDirty(FieldStatus)
	p := &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice.Copy(),
		status:      ProductStatusActive,
		createdAt:   now,
		updatedAt:   now,
		changes:     ct,
		events:      []DomainEvent{},
	}
	p.events = append(p.events, &ProductCreatedEvent{
		ProductID:   id,
		Name:        name,
		Description: description,
		Category:    category,
		BasePrice:   basePrice.Copy(),
		CreatedAt:   now,
	})
	return p, nil
}

// Reconstitute restores an aggregate from persistence (for update use cases).
func ReconstituteProduct(id, name, description, category string, basePrice *Money, discount *Discount, status ProductStatus, createdAt, updatedAt time.Time, archivedAt *time.Time) *Product {
	return &Product{
		id:          id,
		name:        name,
		description: description,
		category:    category,
		basePrice:   basePrice,
		discount:    discount,
		status:      status,
		createdAt:   createdAt,
		updatedAt:   updatedAt,
		archivedAt:  archivedAt,
		changes:     NewChangeTracker(),
		events:      nil,
	}
}

// ID returns product id.
func (p *Product) ID() string { return p.id }

// Name returns product name.
func (p *Product) Name() string { return p.name }

// Description returns product description.
func (p *Product) Description() string { return p.description }

// Category returns product category.
func (p *Product) Category() string { return p.category }

// BasePrice returns base price (copy).
func (p *Product) BasePrice() *Money { return p.basePrice.Copy() }

// Discount returns current discount if any.
func (p *Product) Discount() *Discount { return p.discount }

// Status returns product status.
func (p *Product) Status() ProductStatus { return p.status }

// CreatedAt returns creation time.
func (p *Product) CreatedAt() time.Time { return p.createdAt }

// UpdatedAt returns last update time.
func (p *Product) UpdatedAt() time.Time { return p.updatedAt }

// ArchivedAt returns archive time if archived.
func (p *Product) ArchivedAt() *time.Time { return p.archivedAt }

// Changes returns the change tracker.
func (p *Product) Changes() *ChangeTracker { return p.changes }

// DomainEvents returns collected domain events and clears them (call after building plan).
func (p *Product) DomainEvents() []DomainEvent { return p.events }

// UpdateDetails updates name, description, category.
func (p *Product) UpdateDetails(name, description, category string, now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductAlreadyArchived
	}
	p.name = name
	p.description = description
	p.category = category
	p.updatedAt = now
	p.changes.MarkDirty(FieldName)
	p.changes.MarkDirty(FieldDescription)
	p.changes.MarkDirty(FieldCategory)
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductUpdatedEvent{
		ProductID:   p.id,
		Name:        name,
		Description: description,
		Category:    category,
		UpdatedAt:   now,
	})
	return nil
}

// Activate sets status to active.
func (p *Product) Activate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductAlreadyArchived
	}
	if p.status == ProductStatusActive {
		return ErrProductAlreadyActive
	}
	p.status = ProductStatusActive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductActivatedEvent{ProductID: p.id, OccurredAt: now})
	return nil
}

// Deactivate sets status to inactive.
func (p *Product) Deactivate(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductAlreadyArchived
	}
	if p.status == ProductStatusInactive {
		return nil
	}
	p.status = ProductStatusInactive
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.events = append(p.events, &ProductDeactivatedEvent{ProductID: p.id, OccurredAt: now})
	return nil
}

// ApplyDiscount applies a percentage discount; only one active discount at a time.
func (p *Product) ApplyDiscount(discount *Discount, now time.Time) error {
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}
	if !discount.IsValidAt(now) {
		return ErrInvalidDiscountPeriod
	}
	p.discount = discount
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, &DiscountAppliedEvent{
		ProductID:  p.id,
		Percent:    discount.Percentage(),
		StartDate:  discount.StartDate(),
		EndDate:    discount.EndDate(),
		OccurredAt: now,
	})
	return nil
}

// RemoveDiscount clears the current discount.
func (p *Product) RemoveDiscount(now time.Time) error {
	if p.status != ProductStatusActive {
		return ErrProductNotActive
	}
	if p.discount == nil {
		return nil
	}
	p.discount = nil
	p.updatedAt = now
	p.changes.MarkDirty(FieldDiscount)
	p.events = append(p.events, &DiscountRemovedEvent{ProductID: p.id, OccurredAt: now})
	return nil
}

// Archive soft-deletes the product.
func (p *Product) Archive(now time.Time) error {
	if p.status == ProductStatusArchived {
		return ErrProductAlreadyArchived
	}
	p.status = ProductStatusArchived
	p.archivedAt = &now
	p.updatedAt = now
	p.changes.MarkDirty(FieldStatus)
	p.changes.MarkDirty(FieldArchivedAt)
	return nil
}
