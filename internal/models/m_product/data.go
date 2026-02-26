package m_product

import (
	"time"

	"cloud.google.com/go/spanner"
)

// Row represents a product row for reads.
type Row struct {
	ProductID           string
	Name                string
	Description         string
	Category            string
	BasePriceNumerator  int64
	BasePriceDenominator int64
	DiscountPercent     spanner.NullInt64
	DiscountStartDate   spanner.NullTime
	DiscountEndDate     spanner.NullTime
	Status              string
	CreatedAt           time.Time
	UpdatedAt           time.Time
	ArchivedAt          spanner.NullTime
}

// InsertMut returns a Spanner insert mutation for the product row.
func InsertMut(r *Row) *spanner.Mutation {
	columns := []string{
		ProductID, Name, Description, Category,
		BasePriceNumerator, BasePriceDenominator,
		DiscountPercent, DiscountStartDate, DiscountEndDate,
		Status, CreatedAt, UpdatedAt, ArchivedAt,
	}
	values := []interface{}{
		r.ProductID, r.Name, r.Description, r.Category,
		r.BasePriceNumerator, r.BasePriceDenominator,
		r.DiscountPercent, r.DiscountStartDate, r.DiscountEndDate,
		r.Status, r.CreatedAt, r.UpdatedAt, r.ArchivedAt,
	}
	return spanner.Insert(Table, columns, values)
}

// UpdateMut returns a Spanner update mutation for the given key and updates map.
func UpdateMut(productID string, updates map[string]interface{}) *spanner.Mutation {
	updates[ProductID] = productID
	order := []string{ProductID, Name, Description, Category, BasePriceNumerator, BasePriceDenominator,
		DiscountPercent, DiscountStartDate, DiscountEndDate, Status, CreatedAt, UpdatedAt, ArchivedAt}
	columns := make([]string, 0, len(updates))
	values := make([]interface{}, 0, len(updates))
	for _, k := range order {
		if v, ok := updates[k]; ok {
			columns = append(columns, k)
			values = append(values, v)
		}
	}
	return spanner.Update(Table, columns, values)
}
