package product

import (
	"context"

	"github.com/example/catalog-proj/internal/app/product/usecases/apply_discount"
	productv1 "github.com/example/catalog-proj/gen/proto/product/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type applyDiscountCall struct {
	uc *apply_discount.Interactor
}

// ApplyDiscount applies a percentage discount to a product.
func (h *Handler) ApplyDiscount(ctx context.Context, req *productv1.ApplyDiscountRequest) (*productv1.ApplyDiscountReply, error) {
	if req == nil || req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id required")
	}
	appReq := apply_discount.Request{
		ProductID: req.ProductId,
		Percent:   req.Percent,
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
	}
	if err := h.commands.ApplyDiscount.uc.Execute(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.ApplyDiscountReply{}, nil
}
