package list_products

import (
	"context"

	"github.com/example/catalog-proj/internal/app/product/contracts"
)

// Query lists products with optional filters.
type Query struct {
	readModel contracts.ReadModel
}

// NewQuery creates the query.
func NewQuery(readModel contracts.ReadModel) *Query {
	return &Query{readModel: readModel}
}

// Execute returns paginated product list.
func (q *Query) Execute(ctx context.Context, filter contracts.ListProductsFilter) ([]*contracts.ProductListItem, error) {
	return q.readModel.ListProducts(ctx, filter)
}
