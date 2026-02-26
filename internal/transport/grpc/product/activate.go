package product

import (
	"context"

	"github.com/example/catalog-proj/internal/app/product/usecases/activate_product"
	productv1 "github.com/example/catalog-proj/gen/proto/product/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type activateProductCall struct {
	uc *activate_product.Interactor
}

// ActivateProduct activates a product.
func (h *Handler) ActivateProduct(ctx context.Context, req *productv1.ActivateProductRequest) (*productv1.ActivateProductReply, error) {
	if req == nil || req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id required")
	}
	appReq := activate_product.Request{ProductID: req.ProductId}
	if err := h.commands.ActivateProduct.uc.Execute(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.ActivateProductReply{}, nil
}
