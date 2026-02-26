package update_product

import (
	"context"
	"encoding/json"

	"github.com/example/catalog-proj/internal/app/product/contracts"
	"github.com/example/catalog-proj/internal/app/product/domain"
	"github.com/example/catalog-proj/pkg/clock"
	"github.com/example/catalog-proj/pkg/committer"
	"github.com/example/catalog-proj/commitplan"
	"github.com/google/uuid"
)

// Interactor updates product details and publishes ProductUpdatedEvent via outbox.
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

// Request for update.
type Request struct {
	ProductID   string
	Name        string
	Description string
	Category    string
}

// Execute loads aggregate, updates details, builds plan, applies.
func (it *Interactor) Execute(ctx context.Context, req Request) error {
	product, err := it.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return err
	}
	if product == nil {
		return domain.ErrProductNotActive
	}
	now := it.clock.Now()
	if err := product.UpdateDetails(req.Name, req.Description, req.Category, now); err != nil {
		return err
	}
	plan := commitplan.New()
	if mut := it.repo.UpdateMut(product); mut != nil {
		plan.Add(mut)
	}
	for _, event := range product.DomainEvents() {
		payload := map[string]interface{}{"event_type": event.EventType(), "aggregate_id": product.ID(), "payload": event}
		payloadBytes, _ := json.Marshal(payload)
		if m := it.outboxRepo.InsertMut(uuid.New().String(), event.EventType(), product.ID(), string(payloadBytes), now); m != nil {
			plan.Add(m)
		}
	}
	return it.committer.Apply(ctx, plan)
}
