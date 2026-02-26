package repo

import (
	"context"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/example/catalog-proj/internal/app/product/contracts"
	"github.com/example/catalog-proj/internal/app/product/domain"
	"github.com/example/catalog-proj/internal/app/product/domain/services"
	"github.com/example/catalog-proj/internal/models/m_product"
	"google.golang.org/api/iterator"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ReadModel implements contracts.ReadModel using Spanner.
type ReadModel struct {
	client *spanner.Client
}

// NewReadModel creates a read model.
func NewReadModel(client *spanner.Client) *ReadModel {
	return &ReadModel{client: client}
}

// GetProduct returns product by ID with effective price at now.
func (r *ReadModel) GetProduct(ctx context.Context, productID string) (*contracts.GetProductDTO, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.Table, spanner.Key{productID}, productColumns)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, nil
		}
		return nil, err
	}
	var pr m_product.Row
	if err := row.ToStruct(&pr); err != nil {
		return nil, err
	}
	return rowToGetProductDTO(&pr, time.Now()), nil
}

// ListProducts returns products with optional category filter and active-only.
func (r *ReadModel) ListProducts(ctx context.Context, filter contracts.ListProductsFilter) ([]*contracts.ProductListItem, error) {
	now := time.Now()
	stmt := spanner.Statement{
		SQL: `SELECT * FROM products WHERE status != @archived`,
		Params: map[string]interface{}{
			"archived": string(domain.ProductStatusArchived),
		},
	}
	if filter.Category != "" {
		stmt.SQL += ` AND category = @category`
		stmt.Params["category"] = filter.Category
	}
	if filter.ActiveOnly {
		stmt.SQL += ` AND status = @active`
		stmt.Params["active"] = string(domain.ProductStatusActive)
	}
	stmt.SQL += ` ORDER BY created_at DESC LIMIT @limit OFFSET @offset`
	if filter.Limit <= 0 {
		filter.Limit = 20
	}
	stmt.Params["limit"] = filter.Limit
	stmt.Params["offset"] = filter.Offset

	iter := r.client.Single().Query(ctx, stmt)
	defer iter.Stop()

	var list []*contracts.ProductListItem
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		var pr m_product.Row
		if err := row.ToStruct(&pr); err != nil {
			return nil, err
		}
		list = append(list, rowToListItem(&pr, now))
	}
	return list, nil
}

func rowToGetProductDTO(pr *m_product.Row, now time.Time) *contracts.GetProductDTO {
	basePrice, _ := domain.NewMoney(pr.BasePriceNumerator, pr.BasePriceDenominator)
	var disc *domain.Discount
	if pr.DiscountPercent.Valid && pr.DiscountStartDate.Valid && pr.DiscountEndDate.Valid {
		disc, _ = domain.NewDiscount(pr.DiscountPercent.Int64, pr.DiscountStartDate.Time, pr.DiscountEndDate.Time)
	}
	eff := services.PricingCalculator(basePrice, disc, now)
	var effNum, effDenom int64
	if eff != nil {
		effNum = eff.Num().Int64()
		effDenom = eff.Denom().Int64()
		if effDenom == 0 {
			effDenom = 1
		}
	}
	dto := &contracts.GetProductDTO{
		ID:                  pr.ProductID,
		Name:                pr.Name,
		Description:         pr.Description,
		Category:            pr.Category,
		BasePriceNum:        pr.BasePriceNumerator,
		BasePriceDenom:      pr.BasePriceDenominator,
		Status:              pr.Status,
		EffectivePriceNum:   effNum,
		EffectivePriceDenom: effDenom,
	}
	if disc != nil {
		p := disc.Percentage()
		dto.DiscountPercent = &p
		s, e := disc.StartDate().Format(time.RFC3339), disc.EndDate().Format(time.RFC3339)
		dto.DiscountStart = &s
		dto.DiscountEnd = &e
	}
	return dto
}

func rowToListItem(pr *m_product.Row, now time.Time) *contracts.ProductListItem {
	basePrice, _ := domain.NewMoney(pr.BasePriceNumerator, pr.BasePriceDenominator)
	var disc *domain.Discount
	if pr.DiscountPercent.Valid && pr.DiscountStartDate.Valid && pr.DiscountEndDate.Valid {
		disc, _ = domain.NewDiscount(pr.DiscountPercent.Int64, pr.DiscountStartDate.Time, pr.DiscountEndDate.Time)
	}
	eff := services.PricingCalculator(basePrice, disc, now)
	var effNum, effDenom int64
	if eff != nil {
		effNum = eff.Num().Int64()
		effDenom = eff.Denom().Int64()
		if effDenom == 0 {
			effDenom = 1
		}
	}
	item := &contracts.ProductListItem{
		ID:                   pr.ProductID,
		Name:                 pr.Name,
		Description:          pr.Description,
		Category:             pr.Category,
		BasePriceNum:         pr.BasePriceNumerator,
		BasePriceDenom:       pr.BasePriceDenominator,
		Status:               pr.Status,
		EffectivePriceNum:    effNum,
		EffectivePriceDenom:  effDenom,
	}
	if disc != nil {
		p := disc.Percentage()
		item.DiscountPercent = &p
		s, e := disc.StartDate().Format(time.RFC3339), disc.EndDate().Format(time.RFC3339)
		item.DiscountStart = &s
		item.DiscountEnd = &e
	}
	return item
}
