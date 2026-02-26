package product

import (
	"context"

	"github.com/example/catalog-proj/internal/app/product/queries/get_product"
	productv1 "github.com/example/catalog-proj/gen/proto/product/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type getProductCall struct {
	q *get_product.Query
}

// GetProduct returns a product by ID with effective price.
func (h *Handler) GetProduct(ctx context.Context, req *productv1.GetProductRequest) (*productv1.GetProductReply, error) {
	if req == nil || req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id required")
	}
	dto, err := h.queries.GetProduct.q.Execute(ctx, req.ProductId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if dto == nil {
		return nil, status.Error(codes.NotFound, "product not found")
	}
	return getProductDTOToProto(dto), nil
}
