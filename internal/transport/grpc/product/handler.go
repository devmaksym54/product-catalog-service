package product

import (
	"github.com/example/catalog-proj/internal/app/product/queries/get_product"
	"github.com/example/catalog-proj/internal/app/product/queries/list_products"
	"github.com/example/catalog-proj/internal/app/product/usecases/activate_product"
	"github.com/example/catalog-proj/internal/app/product/usecases/apply_discount"
	"github.com/example/catalog-proj/internal/app/product/usecases/create_product"
	"github.com/example/catalog-proj/internal/app/product/usecases/deactivate_product"
	"github.com/example/catalog-proj/internal/app/product/usecases/remove_discount"
	"github.com/example/catalog-proj/internal/app/product/usecases/update_product"
	productv1 "github.com/example/catalog-proj/gen/proto/product/v1"
)

// Handler implements product.v1.ProductServiceServer.
type Handler struct {
	commands *Commands
	queries  *Queries
}

// Commands holds command use cases.
type Commands struct {
	CreateProduct     *createProductCall
	UpdateProduct     *updateProductCall
	ActivateProduct   *activateProductCall
	DeactivateProduct *deactivateProductCall
	ApplyDiscount     *applyDiscountCall
	RemoveDiscount    *removeDiscountCall
}

// Queries holds query use cases.
type Queries struct {
	GetProduct   *getProductCall
	ListProducts *listProductsCall
}

// NewCommands builds Commands from use case interactors.
func NewCommands(
	createUC *create_product.Interactor,
	updateUC *update_product.Interactor,
	activateUC *activate_product.Interactor,
	deactivateUC *deactivate_product.Interactor,
	applyDiscountUC *apply_discount.Interactor,
	removeDiscountUC *remove_discount.Interactor,
) *Commands {
	return &Commands{
		CreateProduct:     &createProductCall{uc: createUC},
		UpdateProduct:     &updateProductCall{uc: updateUC},
		ActivateProduct:   &activateProductCall{uc: activateUC},
		DeactivateProduct: &deactivateProductCall{uc: deactivateUC},
		ApplyDiscount:     &applyDiscountCall{uc: applyDiscountUC},
		RemoveDiscount:    &removeDiscountCall{uc: removeDiscountUC},
	}
}

// NewQueries builds Queries from query handlers.
func NewQueries(getQ *get_product.Query, listQ *list_products.Query) *Queries {
	return &Queries{
		GetProduct:   &getProductCall{q: getQ},
		ListProducts: &listProductsCall{q: listQ},
	}
}

// NewHandler creates the gRPC handler.
func NewHandler(commands *Commands, queries *Queries) *Handler {
	return &Handler{commands: commands, queries: queries}
}

// Ensure Handler implements the interface.
var _ productv1.ProductServiceServer = (*Handler)(nil)
