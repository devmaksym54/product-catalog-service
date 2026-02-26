package services

import (
	"math/big"
	"time"

	"github.com/example/catalog-proj/internal/app/product/domain"
)

// PricingCalculator is a domain service for computing effective price at a given time.
// Uses *big.Rat for precise decimal arithmetic. Discount is applied only if valid at `at`.
func PricingCalculator(basePrice *domain.Money, discount *domain.Discount, at time.Time) *big.Rat {
	if basePrice == nil {
		return nil
	}
	price := basePrice.Rat()
	if price == nil {
		return nil
	}
	result := new(big.Rat).Set(price)
	if discount != nil && discount.Percentage() > 0 && discount.IsValidAt(at) {
		// effective = base * (1 - percent/100)
		mult := new(big.Rat).SetFrac64(100-discount.Percentage(), 100)
		result.Mul(result, mult)
	}
	return result
}
