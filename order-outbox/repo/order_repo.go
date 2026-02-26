package repo

import (
	"context"
	"time"

	"github.com/example/catalog-proj/order-outbox/contracts"
	"github.com/example/catalog-proj/order-outbox/domain"
)

// OrderRepo is a stub implementation of contracts.OrderRepository.
type OrderRepo struct{}

// Retrieve loads an order (stub: returns nil).
func (r *OrderRepo) Retrieve(ctx context.Context, id string) (*domain.Order, error) {
	return nil, nil
}

// UpdateMut returns the order update mutation (stub).
func (r *OrderRepo) UpdateMut(order *domain.Order) contracts.Mutation {
	if order == nil || !order.Changes.Dirty() {
		return nil
	}
	return struct{}{}
}

// OutboxMuts returns one mutation per domain event. Uses createdAt (e.g. from use case clock),
// NOT time.Now(), to avoid the bug described in ANSWERS.md Q5.
func (r *OrderRepo) OutboxMuts(order *domain.Order, createdAt time.Time) []contracts.Mutation {
	var muts []contracts.Mutation
	for _, event := range order.Events.Events() {
		entry := InsertMut(event, order.ID(), createdAt)
		muts = append(muts, entry)
	}
	return muts
}
