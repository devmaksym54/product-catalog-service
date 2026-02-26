package product

import (
	"context"

	"github.com/example/catalog-proj/internal/app/product/usecases/remove_discount"
	productv1 "github.com/example/catalog-proj/gen/proto/product/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type removeDiscountCall struct {
	uc *remove_discount.Interactor
}

// RemoveDiscount removes the current discount from a product.
func (h *Handler) RemoveDiscount(ctx context.Context, req *productv1.RemoveDiscountRequest) (*productv1.RemoveDiscountReply, error) {
	if req == nil || req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id required")
	}
	appReq := remove_discount.Request{ProductID: req.ProductId}
	if err := h.commands.RemoveDiscount.uc.Execute(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.RemoveDiscountReply{}, nil
}
