package product

import (
	"context"

	"github.com/example/catalog-proj/internal/app/product/usecases/update_product"
	productv1 "github.com/example/catalog-proj/gen/proto/product/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type updateProductCall struct {
	uc *update_product.Interactor
}

// UpdateProduct updates product details.
func (h *Handler) UpdateProduct(ctx context.Context, req *productv1.UpdateProductRequest) (*productv1.UpdateProductReply, error) {
	if req == nil || req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id required")
	}
	appReq := update_product.Request{
		ProductID:   req.ProductId,
		Name:        req.Name,
		Description: req.Description,
		Category:    req.Category,
	}
	if err := h.commands.UpdateProduct.uc.Execute(ctx, appReq); err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.UpdateProductReply{}, nil
}
