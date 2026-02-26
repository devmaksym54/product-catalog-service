package services

import (
	"cloud.google.com/go/spanner"
	"github.com/example/catalog-proj/internal/app/product/contracts"
	"github.com/example/catalog-proj/internal/app/product/queries/get_product"
	"github.com/example/catalog-proj/internal/app/product/queries/list_products"
	"github.com/example/catalog-proj/internal/app/product/repo"
	"github.com/example/catalog-proj/internal/app/product/usecases/activate_product"
	"github.com/example/catalog-proj/internal/app/product/usecases/apply_discount"
	"github.com/example/catalog-proj/internal/app/product/usecases/create_product"
	"github.com/example/catalog-proj/internal/app/product/usecases/deactivate_product"
	"github.com/example/catalog-proj/internal/app/product/usecases/remove_discount"
	"github.com/example/catalog-proj/internal/app/product/usecases/update_product"
	"github.com/example/catalog-proj/internal/transport/grpc/product"
	spannerdriver "github.com/example/catalog-proj/commitplan/drivers/spanner"
	"github.com/example/catalog-proj/pkg/clock"
)

// Options holds dependencies for the application.
type Options struct {
	SpannerClient *spanner.Client
}

// NewProductHandler builds the gRPC product handler with all dependencies.
func NewProductHandler(opts Options) *product.Handler {
	client := opts.SpannerClient
	clk := clock.RealClock{}
	comm := spannerdriver.NewCommitter(client)

	var productRepo contracts.ProductRepo = repo.NewProductRepo(client)
	var outboxRepo contracts.OutboxRepo = repo.NewOutboxRepo()
	var readModel contracts.ReadModel = repo.NewReadModel(client)

	createUC := create_product.NewInteractor(productRepo, outboxRepo, comm, clk)
	updateUC := update_product.NewInteractor(productRepo, outboxRepo, comm, clk)
	activateUC := activate_product.NewInteractor(productRepo, outboxRepo, comm, clk)
	deactivateUC := deactivate_product.NewInteractor(productRepo, outboxRepo, comm, clk)
	applyDiscountUC := apply_discount.NewInteractor(productRepo, outboxRepo, comm, clk)
	removeDiscountUC := remove_discount.NewInteractor(productRepo, outboxRepo, comm, clk)

	getProductQ := get_product.NewQuery(readModel)
	listProductsQ := list_products.NewQuery(readModel)

	commands := product.NewCommands(createUC, updateUC, activateUC, deactivateUC, applyDiscountUC, removeDiscountUC)
	queries := product.NewQueries(getProductQ, listProductsQ)
	return product.NewHandler(commands, queries)
}
