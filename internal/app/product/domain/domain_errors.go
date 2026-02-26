package domain

import "errors"

var (
	ErrProductNotActive     = errors.New("product is not active")
	ErrProductAlreadyActive  = errors.New("product is already active")
	ErrProductAlreadyArchived = errors.New("product is already archived")
	ErrInvalidDiscountPeriod = errors.New("discount period is invalid")
	ErrDiscountAlreadyActive = errors.New("only one active discount per product allowed")
	ErrInvalidPrice          = errors.New("invalid price")
	ErrInvalidDiscountPercent = errors.New("invalid discount percentage")
)
