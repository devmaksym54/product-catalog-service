package domain

import "math/big"

// Money represents a precise decimal amount (e.g. price in currency units).
// Stored as *big.Rat for exact arithmetic.
type Money struct {
	rat *big.Rat
}

// NewMoney creates Money from numerator and denominator (e.g. 1999, 100 = 19.99).
func NewMoney(num, denom int64) (*Money, error) {
	if denom == 0 {
		return nil, ErrInvalidPrice
	}
	r := new(big.Rat).SetFrac(big.NewInt(num), big.NewInt(denom))
	if r.Sign() < 0 {
		return nil, ErrInvalidPrice
	}
	return &Money{rat: r}, nil
}

// NewMoneyFromInt creates Money from integer cents (e.g. 1999 = 19.99).
func NewMoneyFromInt(cents int64) (*Money, error) {
	return NewMoney(cents, 100)
}

// Rat returns the underlying *big.Rat (for calculations and storage).
func (m *Money) Rat() *big.Rat {
	if m == nil || m.rat == nil {
		return nil
	}
	return new(big.Rat).Set(m.rat)
}

// NumDenom returns numerator and denominator for persistence.
func (m *Money) NumDenom() (num, denom int64) {
	if m == nil || m.rat == nil {
		return 0, 1
	}
	return m.rat.Num().Int64(), m.rat.Denom().Int64()
}

// Copy returns a copy of the money value.
func (m *Money) Copy() *Money {
	if m == nil {
		return nil
	}
	return &Money{rat: m.Rat()}
}
