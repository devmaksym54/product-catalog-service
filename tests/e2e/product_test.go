package e2e

import (
	"context"
	"os"
	"testing"
	"time"

	"cloud.google.com/go/spanner"
	"github.com/example/catalog-proj/internal/app/product/contracts"
	"github.com/example/catalog-proj/internal/app/product/domain"
	"github.com/example/catalog-proj/internal/app/product/queries/get_product"
	"github.com/example/catalog-proj/internal/app/product/queries/list_products"
	"github.com/example/catalog-proj/internal/app/product/repo"
	"github.com/example/catalog-proj/internal/app/product/usecases/activate_product"
	"github.com/example/catalog-proj/internal/app/product/usecases/apply_discount"
	"github.com/example/catalog-proj/internal/app/product/usecases/create_product"
	"github.com/example/catalog-proj/internal/app/product/usecases/deactivate_product"
	"github.com/example/catalog-proj/internal/app/product/usecases/update_product"
	spannerdriver "github.com/example/catalog-proj/commitplan/drivers/spanner"
	"github.com/example/catalog-proj/pkg/clock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/iterator"
)

const testDB = "projects/test-project/instances/test-instance/databases/test-db"

func setup(t *testing.T) (context.Context, *spanner.Client, *create_product.Interactor, *get_product.Query, *list_products.Query, *update_product.Interactor, *apply_discount.Interactor, *activate_product.Interactor, *deactivate_product.Interactor, contracts.ReadModel, func()) {
	if os.Getenv("SPANNER_EMULATOR_HOST") == "" {
		t.Skip("E2E tests require SPANNER_EMULATOR_HOST (e.g. localhost:9010). Run: make test-e2e")
	}
	ctx := context.Background()
	client, err := spanner.NewClient(ctx, testDB)
	require.NoError(t, err)

	clk := clock.RealClock{}
	comm := spannerdriver.NewCommitter(client)
	productRepo := repo.NewProductRepo(client)
	outboxRepo := repo.NewOutboxRepo()
	readModel := repo.NewReadModel(client)

	createUC := create_product.NewInteractor(productRepo, outboxRepo, comm, clk)
	updateUC := update_product.NewInteractor(productRepo, outboxRepo, comm, clk)
	applyDiscountUC := apply_discount.NewInteractor(productRepo, outboxRepo, comm, clk)
	activateUC := activate_product.NewInteractor(productRepo, outboxRepo, comm, clk)
	deactivateUC := deactivate_product.NewInteractor(productRepo, outboxRepo, comm, clk)

	getProductQ := get_product.NewQuery(readModel)
	listProductsQ := list_products.NewQuery(readModel)

	teardown := func() { client.Close() }
	return ctx, client, createUC, getProductQ, listProductsQ, updateUC, applyDiscountUC, activateUC, deactivateUC, readModel, teardown
}

func TestProductCreationFlow(t *testing.T) {
	ctx, client, createUC, getProductQ, _, _, _, _, _, _, teardown := setup(t)
	defer teardown()

	productID, err := createUC.Execute(ctx, create_product.Request{
		Name:            "Test Product",
		Description:     "Description",
		Category:        "electronics",
		BasePriceNum:   1999,
		BasePriceDenom: 100,
	})
	require.NoError(t, err)
	require.NotEmpty(t, productID)

	product, err := getProductQ.Execute(ctx, productID)
	require.NoError(t, err)
	require.NotNil(t, product)
	assert.Equal(t, "Test Product", product.Name)
	assert.Equal(t, "electronics", product.Category)
	assert.Equal(t, int64(1999), product.BasePriceNum)
	assert.Equal(t, int64(100), product.BasePriceDenom)
	assert.Equal(t, int64(1999), product.EffectivePriceNum)
	assert.Equal(t, int64(100), product.EffectivePriceDenom)

	events := getOutboxEvents(t, client, productID)
	require.Len(t, events, 1)
	assert.Equal(t, "product.created", events[0].EventType)
}

func TestProductUpdateFlow(t *testing.T) {
	ctx, _, createUC, getProductQ, _, updateUC, _, _, _, _, teardown := setup(t)
	defer teardown()

	productID, err := createUC.Execute(ctx, create_product.Request{
		Name: "Original", Description: "D", Category: "cat", BasePriceNum: 1000, BasePriceDenom: 100,
	})
	require.NoError(t, err)

	err = updateUC.Execute(ctx, update_product.Request{
		ProductID: productID, Name: "Updated", Description: "New desc", Category: "newcat",
	})
	require.NoError(t, err)

	product, err := getProductQ.Execute(ctx, productID)
	require.NoError(t, err)
	assert.Equal(t, "Updated", product.Name)
	assert.Equal(t, "New desc", product.Description)
	assert.Equal(t, "newcat", product.Category)
}

func TestDiscountApplicationFlow(t *testing.T) {
	ctx, _, createUC, getProductQ, _, _, applyDiscountUC, _, _, _, teardown := setup(t)
	defer teardown()

	productID, err := createUC.Execute(ctx, create_product.Request{
		Name: "Discounted", Description: "", Category: "cat", BasePriceNum: 10000, BasePriceDenom: 100,
	})
	require.NoError(t, err)

	now := time.Now()
	start := now.Add(-time.Hour)
	end := now.Add(24 * time.Hour)
	err = applyDiscountUC.Execute(ctx, apply_discount.Request{
		ProductID: productID,
		Percent:   20,
		StartDate: start.Format(time.RFC3339),
		EndDate:   end.Format(time.RFC3339),
	})
	require.NoError(t, err)

	product, err := getProductQ.Execute(ctx, productID)
	require.NoError(t, err)
	require.NotNil(t, product)
	// 100.00 with 20% off = 80.00 -> 8000/100
	assert.Equal(t, int64(8000), product.EffectivePriceNum)
	assert.Equal(t, int64(100), product.EffectivePriceDenom)
}

func TestBusinessRuleValidation(t *testing.T) {
	ctx, _, createUC, _, _, _, applyDiscountUC, activateUC, deactivateUC, _, teardown := setup(t)
	defer teardown()

	productID, err := createUC.Execute(ctx, create_product.Request{
		Name: "P", Description: "", Category: "c", BasePriceNum: 100, BasePriceDenom: 1,
	})
	require.NoError(t, err)

	err = deactivateUC.Execute(ctx, deactivate_product.Request{ProductID: productID})
	require.NoError(t, err)

	now := time.Now()
	err = applyDiscountUC.Execute(ctx, apply_discount.Request{
		ProductID: productID, Percent: 10,
		StartDate: now.Add(-time.Hour).Format(time.RFC3339),
		EndDate:   now.Add(time.Hour).Format(time.RFC3339),
	})
	assert.ErrorIs(t, err, domain.ErrProductNotActive)

	err = activateUC.Execute(ctx, activate_product.Request{ProductID: productID})
	require.NoError(t, err)
}

func TestOutboxEventCreation(t *testing.T) {
	ctx, client, createUC, _, _, _, applyDiscountUC, _, _, _, teardown := setup(t)
	defer teardown()

	productID, err := createUC.Execute(ctx, create_product.Request{
		Name: "Outbox Test", Description: "", Category: "c", BasePriceNum: 100, BasePriceDenom: 1,
	})
	require.NoError(t, err)

	events := getOutboxEvents(t, client, productID)
	require.Len(t, events, 1)
	assert.Equal(t, "product.created", events[0].EventType)

	now := time.Now()
	err = applyDiscountUC.Execute(ctx, apply_discount.Request{
		ProductID: productID, Percent: 5,
		StartDate: now.Add(-time.Hour).Format(time.RFC3339),
		EndDate:   now.Add(time.Hour).Format(time.RFC3339),
	})
	require.NoError(t, err)

	events = getOutboxEvents(t, client, productID)
	require.GreaterOrEqual(t, len(events), 2)
}

func TestListProducts(t *testing.T) {
	ctx, _, createUC, _, listProductsQ, _, _, _, _, _, teardown := setup(t)
	defer teardown()

	_, _ = createUC.Execute(ctx, create_product.Request{
		Name: "L1", Description: "", Category: "A", BasePriceNum: 1, BasePriceDenom: 1,
	})
	_, _ = createUC.Execute(ctx, create_product.Request{
		Name: "L2", Description: "", Category: "B", BasePriceNum: 1, BasePriceDenom: 1,
	})

	items, err := listProductsQ.Execute(ctx, contracts.ListProductsFilter{Limit: 10, Offset: 0})
	require.NoError(t, err)
	assert.GreaterOrEqual(t, len(items), 2)
}

func getOutboxEvents(t *testing.T, client *spanner.Client, aggregateID string) []struct{ EventType string } {
	ctx := context.Background()
	iter := client.Single().Query(ctx, spanner.Statement{
		SQL:    "SELECT event_type FROM outbox_events WHERE aggregate_id = @aid",
		Params: map[string]interface{}{"aid": aggregateID},
	})
	defer iter.Stop()

	var events []struct{ EventType string }
	for {
		row, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		var e struct{ EventType string }
		require.NoError(t, row.ToStruct(&e))
		events = append(events, e)
	}
	return events
}
