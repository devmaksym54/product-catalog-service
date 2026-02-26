package contracts

import (
	"context"

	"github.com/example/catalog-proj/internal/app/product/domain"
	"cloud.google.com/go/spanner"
)

// ProductRepo persists products. Returns mutations; does not apply them.
type ProductRepo interface {
	GetByID(ctx context.Context, id string) (*domain.Product, error)
	InsertMut(product *domain.Product) *spanner.Mutation
	UpdateMut(product *domain.Product) *spanner.Mutation
}
