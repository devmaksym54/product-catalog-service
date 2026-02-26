package create_product

import (
	"context"
	"encoding/json"

	"github.com/example/catalog-proj/internal/app/product/contracts"
	"github.com/example/catalog-proj/internal/app/product/domain"
	"github.com/example/catalog-proj/commitplan"
	"github.com/example/catalog-proj/pkg/clock"
	"github.com/example/catalog-proj/pkg/committer"
	"github.com/google/uuid"
)

// Interactor creates a new product and publishes ProductCreatedEvent via outbox.
type Interactor struct {
	repo       contracts.ProductRepo
	outboxRepo contracts.OutboxRepo
	committer  committer.Committer
	clock      clock.Clock
}

// NewInteractor creates the use case.
func NewInteractor(repo contracts.ProductRepo, outboxRepo contracts.OutboxRepo, committer committer.Committer, clock clock.Clock) *Interactor {
	return &Interactor{repo: repo, outboxRepo: outboxRepo, committer: committer, clock: clock}
}

// Request for creating a product.
type Request struct {
	Name        string
	Description string
	Category    string
	BasePriceNum int64
	BasePriceDenom int64
}

// Execute creates the product and applies the commit plan (product + outbox events).
func (it *Interactor) Execute(ctx context.Context, req Request) (string, error) {
	basePrice, err := domain.NewMoney(req.BasePriceNum, req.BasePriceDenom)
	if err != nil {
		return "", err
	}
	now := it.clock.Now()
	productID := uuid.New().String()
	product, err := domain.NewProduct(productID, req.Name, req.Description, req.Category, basePrice, now)
	if err != nil {
		return "", err
	}

	plan := commitplan.New()
	if mut := it.repo.InsertMut(product); mut != nil {
		plan.Add(mut)
	}
	for _, event := range product.DomainEvents() {
		payload := enrichEvent(event, productID)
		payloadBytes, _ := json.Marshal(payload)
		if m := it.outboxRepo.InsertMut(uuid.New().String(), event.EventType(), productID, string(payloadBytes), now); m != nil {
			plan.Add(m)
		}
	}
	if err := it.committer.Apply(ctx, plan); err != nil {
		return "", err
	}
	return productID, nil
}

func enrichEvent(event domain.DomainEvent, aggregateID string) map[string]interface{} {
	return map[string]interface{}{
		"event_type":   event.EventType(),
		"aggregate_id": aggregateID,
		"payload":      event,
	}
}
