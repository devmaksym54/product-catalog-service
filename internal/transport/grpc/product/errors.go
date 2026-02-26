package product

import (
	"github.com/example/catalog-proj/internal/app/product/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"errors"
)

// mapDomainErrorToGRPC maps domain errors to gRPC status.
func mapDomainErrorToGRPC(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, domain.ErrProductNotActive):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domain.ErrProductAlreadyActive):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domain.ErrProductAlreadyArchived):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, domain.ErrInvalidDiscountPeriod):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, domain.ErrInvalidPrice), errors.Is(err, domain.ErrInvalidDiscountPercent):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
