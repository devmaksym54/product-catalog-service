package get_product

import (
	"context"

	"github.com/example/catalog-proj/internal/app/product/contracts"
)

// Query returns a single product with effective price.
type Query struct {
	readModel contracts.ReadModel
}

// NewQuery creates the query.
func NewQuery(readModel contracts.ReadModel) *Query {
	return &Query{readModel: readModel}
}

// Execute returns the product DTO by ID.
func (q *Query) Execute(ctx context.Context, productID string) (*contracts.GetProductDTO, error) {
	return q.readModel.GetProduct(ctx, productID)
}
