package domain

import "time"

// Discount is a value object: percentage and validity period.
type Discount struct {
	percent   int64     // 0-100
	startDate time.Time
	endDate   time.Time
}

// NewDiscount creates a discount. Percent in 0-100; start must be before end.
func NewDiscount(percent int64, startDate, endDate time.Time) (*Discount, error) {
	if percent < 0 || percent > 100 {
		return nil, ErrInvalidDiscountPercent
	}
	if !endDate.After(startDate) {
		return nil, ErrInvalidDiscountPeriod
	}
	return &Discount{
		percent:   percent,
		startDate: startDate,
		endDate:   endDate,
	}, nil
}

// Percentage returns discount percentage (0-100).
func (d *Discount) Percentage() int64 {
	if d == nil {
		return 0
	}
	return d.percent
}

// StartDate returns discount start.
func (d *Discount) StartDate() time.Time {
	if d == nil {
		return time.Time{}
	}
	return d.startDate
}

// EndDate returns discount end.
func (d *Discount) EndDate() time.Time {
	if d == nil {
		return time.Time{}
	}
	return d.endDate
}

// IsValidAt returns true if the discount is active at the given time.
func (d *Discount) IsValidAt(t time.Time) bool {
	if d == nil {
		return false
	}
	return !t.Before(d.startDate) && !t.After(d.endDate)
}
