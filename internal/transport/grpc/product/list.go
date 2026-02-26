package product

import (
	"context"

	"github.com/example/catalog-proj/internal/app/product/contracts"
	"github.com/example/catalog-proj/internal/app/product/queries/list_products"
	productv1 "github.com/example/catalog-proj/gen/proto/product/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type listProductsCall struct {
	q *list_products.Query
}

// ListProducts returns paginated products with optional filters.
func (h *Handler) ListProducts(ctx context.Context, req *productv1.ListProductsRequest) (*productv1.ListProductsReply, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request required")
	}
	filter := contracts.ListProductsFilter{
		Category:   req.Category,
		ActiveOnly: req.ActiveOnly,
		Limit:      req.Limit,
		Offset:     req.Offset,
	}
	items, err := h.queries.ListProducts.q.Execute(ctx, filter)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := make([]*productv1.GetProductReply, len(items))
	for i, it := range items {
		out[i] = listItemToProto(it)
	}
	return &productv1.ListProductsReply{Items: out}, nil
}
