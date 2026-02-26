package contracts

import (
	"context"
	"time"

	"github.com/example/catalog-proj/order-outbox/domain"
)

// Mutation is an abstract mutation (e.g. *spanner.Mutation).
type Mutation interface{}

// OrderRepository loads orders and returns mutations (does not apply them).
type OrderRepository interface {
	Retrieve(ctx context.Context, id string) (*domain.Order, error)
	UpdateMut(order *domain.Order) Mutation
	OutboxMuts(order *domain.Order, createdAt time.Time) []Mutation
}
