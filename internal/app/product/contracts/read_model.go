package contracts

import "context"

// ProductListItem is a read-model DTO for list.
type ProductListItem struct {
	ID             string
	Name           string
	Description    string
	Category       string
	BasePriceNum   int64
	BasePriceDenom int64
	DiscountPercent *int64
	DiscountStart  *string
	DiscountEnd    *string
	Status         string
	EffectivePriceNum   int64
	EffectivePriceDenom int64
}

// GetProductDTO is the DTO for get product query.
type GetProductDTO struct {
	ID                 string
	Name               string
	Description        string
	Category           string
	BasePriceNum       int64
	BasePriceDenom     int64
	DiscountPercent    *int64
	DiscountStart      *string
	DiscountEnd        *string
	Status             string
	EffectivePriceNum  int64
	EffectivePriceDenom int64
}

// ReadModel provides query-side access (no mutations).
type ReadModel interface {
	GetProduct(ctx context.Context, productID string) (*GetProductDTO, error)
	ListProducts(ctx context.Context, filter ListProductsFilter) ([]*ProductListItem, error)
}

// ListProductsFilter for list query.
type ListProductsFilter struct {
	Category string
	ActiveOnly bool
	Limit  int32
	Offset int32
}
