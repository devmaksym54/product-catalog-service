package product

import (
	"context"

	"github.com/example/catalog-proj/internal/app/product/usecases/create_product"
	productv1 "github.com/example/catalog-proj/gen/proto/product/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type createProductCall struct {
	uc *create_product.Interactor
}

// CreateProduct creates a product.
func (h *Handler) CreateProduct(ctx context.Context, req *productv1.CreateProductRequest) (*productv1.CreateProductReply, error) {
	if req == nil || req.Name == "" || req.Category == "" || req.BasePriceDenom == 0 {
		return nil, status.Error(codes.InvalidArgument, "name, category, and base_price (with denom) required")
	}
	appReq := create_product.Request{
		Name:            req.Name,
		Description:     req.Description,
		Category:        req.Category,
		BasePriceNum:   req.BasePriceNum,
		BasePriceDenom: req.BasePriceDenom,
	}
	productID, err := h.commands.CreateProduct.uc.Execute(ctx, appReq)
	if err != nil {
		return nil, mapDomainErrorToGRPC(err)
	}
	return &productv1.CreateProductReply{ProductId: productID}, nil
}
