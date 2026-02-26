package product

import (
	"github.com/example/catalog-proj/internal/app/product/contracts"
	productv1 "github.com/example/catalog-proj/gen/proto/product/v1"
)

func getProductDTOToProto(d *contracts.GetProductDTO) *productv1.GetProductReply {
	if d == nil {
		return nil
	}
	out := &productv1.GetProductReply{
		ProductId:           d.ID,
		Name:                d.Name,
		Description:         d.Description,
		Category:            d.Category,
		BasePriceNum:        d.BasePriceNum,
		BasePriceDenom:      d.BasePriceDenom,
		Status:              d.Status,
		EffectivePriceNum:   d.EffectivePriceNum,
		EffectivePriceDenom: d.EffectivePriceDenom,
	}
	if d.DiscountPercent != nil {
		out.DiscountPercent = d.DiscountPercent
	}
	if d.DiscountStart != nil {
		out.DiscountStartDate = d.DiscountStart
	}
	if d.DiscountEnd != nil {
		out.DiscountEndDate = d.DiscountEnd
	}
	return out
}

func listItemToProto(it *contracts.ProductListItem) *productv1.GetProductReply {
	if it == nil {
		return nil
	}
	out := &productv1.GetProductReply{
		ProductId:           it.ID,
		Name:                it.Name,
		Description:         it.Description,
		Category:            it.Category,
		BasePriceNum:        it.BasePriceNum,
		BasePriceDenom:      it.BasePriceDenom,
		Status:              it.Status,
		EffectivePriceNum:   it.EffectivePriceNum,
		EffectivePriceDenom: it.EffectivePriceDenom,
	}
	if it.DiscountPercent != nil {
		out.DiscountPercent = it.DiscountPercent
	}
	if it.DiscountStart != nil {
		out.DiscountStartDate = it.DiscountStart
	}
	if it.DiscountEnd != nil {
		out.DiscountEndDate = it.DiscountEnd
	}
	return out
}
