package product

import (
	"context"

	"github.com/example/catalog-proj/internal/app/product/usecases/deactivate_product"
	productv1 "github.com/example/catalog-proj/gen/proto/product/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type deactivateProductCall struct {
	uc *deactivate_product.Interactor
}

// DeactivateProduct deactivates a product.
func (h *Handler) DeactivateProduct(ctx context.Context, req *productv1.DeactivateProductRequest) (*productv1.DeactivateProductReply, error) {
	if req == nil || req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id required")
	}
	appReq := deactivate_product.Request{ProductID: req.ProductId}
	if err := h.commands.DeactivateProduct.uc.Execute(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.DeactivateProductReply{}, nil
}
