package repo

import (
	"context"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/example/catalog-proj/internal/app/product/domain"
	"github.com/example/catalog-proj/internal/models/m_product"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ProductRepo is the Spanner implementation of ProductRepo.
type ProductRepo struct {
	client *spanner.Client
}

// NewProductRepo creates a product repository.
func NewProductRepo(client *spanner.Client) *ProductRepo {
	return &ProductRepo{client: client}
}

var productColumns = []string{
	m_product.ProductID, m_product.Name, m_product.Description, m_product.Category,
	m_product.BasePriceNumerator, m_product.BasePriceDenominator,
	m_product.DiscountPercent, m_product.DiscountStartDate, m_product.DiscountEndDate,
	m_product.Status, m_product.CreatedAt, m_product.UpdatedAt, m_product.ArchivedAt,
}

// GetByID loads a product by ID and reconstitutes the aggregate.
func (r *ProductRepo) GetByID(ctx context.Context, id string) (*domain.Product, error) {
	row, err := r.client.Single().ReadRow(ctx, m_product.Table, spanner.Key{id}, productColumns)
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
	return rowToProduct(&pr), nil
}

func rowToProduct(pr *m_product.Row) *domain.Product {
	var baseNum, baseDenom int64 = pr.BasePriceNumerator, pr.BasePriceDenominator
	if baseDenom == 0 {
		baseDenom = 1
	}
	basePrice, _ := domain.NewMoney(baseNum, baseDenom)
	var disc *domain.Discount
	if pr.DiscountPercent.Valid && pr.DiscountStartDate.Valid && pr.DiscountEndDate.Valid {
		disc, _ = domain.NewDiscount(pr.DiscountPercent.Int64, pr.DiscountStartDate.Time, pr.DiscountEndDate.Time)
	}
	var archivedAt *time.Time
	if pr.ArchivedAt.Valid {
		t := pr.ArchivedAt.Time
		archivedAt = &t
	}
	return domain.ReconstituteProduct(
		pr.ProductID, pr.Name, pr.Description, pr.Category,
		basePrice, disc, domain.ProductStatus(pr.Status),
		pr.CreatedAt, pr.UpdatedAt, archivedAt,
	)
}

// InsertMut returns a Spanner mutation to insert the product (does not apply).
func (r *ProductRepo) InsertMut(product *domain.Product) *spanner.Mutation {
	row := productToRow(product)
	return m_product.InsertMut(row)
}

// UpdateMut returns a Spanner mutation to update only dirty fields (does not apply).
func (r *ProductRepo) UpdateMut(product *domain.Product) *spanner.Mutation {
	updates := make(map[string]interface{})
	if product.Changes().Dirty(domain.FieldName) {
		updates[m_product.Name] = product.Name()
	}
	if product.Changes().Dirty(domain.FieldDescription) {
		updates[m_product.Description] = product.Description()
	}
	if product.Changes().Dirty(domain.FieldCategory) {
		updates[m_product.Category] = product.Category()
	}
	if product.Changes().Dirty(domain.FieldDiscount) {
		if d := product.Discount(); d != nil {
			updates[m_product.DiscountPercent] = d.Percentage()
			updates[m_product.DiscountStartDate] = d.StartDate()
			updates[m_product.DiscountEndDate] = d.EndDate()
		} else {
			updates[m_product.DiscountPercent] = spanner.NullInt64{Valid: false}
			updates[m_product.DiscountStartDate] = spanner.NullTime{Valid: false}
			updates[m_product.DiscountEndDate] = spanner.NullTime{Valid: false}
		}
	}
	if product.Changes().Dirty(domain.FieldStatus) {
		updates[m_product.Status] = string(product.Status())
	}
	if product.Changes().Dirty(domain.FieldArchivedAt) {
		if t := product.ArchivedAt(); t != nil {
			updates[m_product.ArchivedAt] = spanner.NullTime{Time: *t, Valid: true}
		} else {
			updates[m_product.ArchivedAt] = spanner.NullTime{Valid: false}
		}
	}
	if len(updates) == 0 {
		return nil
	}
	updates[m_product.UpdatedAt] = product.UpdatedAt()
	return m_product.UpdateMut(product.ID(), updates)
}

func productToRow(p *domain.Product) *m_product.Row {
	num, denom := p.BasePrice().NumDenom()
	row := &m_product.Row{
		ProductID:           p.ID(),
		Name:                p.Name(),
		Description:         p.Description(),
		Category:            p.Category(),
		BasePriceNumerator:  num,
		BasePriceDenominator: denom,
		Status:              string(p.Status()),
		CreatedAt:           p.CreatedAt(),
		UpdatedAt:           p.UpdatedAt(),
	}
	if d := p.Discount(); d != nil {
		row.DiscountPercent = spanner.NullInt64{Int64: d.Percentage(), Valid: true}
		row.DiscountStartDate = spanner.NullTime{Time: d.StartDate(), Valid: true}
		row.DiscountEndDate = spanner.NullTime{Time: d.EndDate(), Valid: true}
	}
	if p.ArchivedAt() != nil {
		row.ArchivedAt = spanner.NullTime{Time: *p.ArchivedAt(), Valid: true}
	}
	return row
}
