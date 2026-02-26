package apply_discount

import (
	"context"
	"encoding/json"
	"time"

	"github.com/example/catalog-proj/internal/app/product/contracts"
	"github.com/example/catalog-proj/internal/app/product/domain"
	"github.com/example/catalog-proj/pkg/clock"
	"github.com/example/catalog-proj/pkg/committer"
	"github.com/example/catalog-proj/commitplan"
	"github.com/google/uuid"
)

// Interactor applies a percentage discount to an active product.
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

// Request for apply discount.
type Request struct {
	ProductID    string
	Percent      int64
	StartDate    string
	EndDate      string
}

// Execute loads product, applies discount, builds plan, applies.
func (it *Interactor) Execute(ctx context.Context, req Request) error {
	product, err := it.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return err
	}
	if product == nil {
		return domain.ErrProductNotActive
	}
	// Parse start/end from RFC3339 or similar
	var startDate, endDate time.Time
	if req.StartDate != "" {
		startDate, err = time.Parse(time.RFC3339, req.StartDate)
		if err != nil {
			return domain.ErrInvalidDiscountPeriod
		}
	}
	if req.EndDate != "" {
		endDate, err = time.Parse(time.RFC3339, req.EndDate)
		if err != nil {
			return domain.ErrInvalidDiscountPeriod
		}
	}
	if req.StartDate == "" || req.EndDate == "" {
		return domain.ErrInvalidDiscountPeriod
	}
	discount, err := domain.NewDiscount(req.Percent, startDate, endDate)
	if err != nil {
		return err
	}
	now := it.clock.Now()
	if err := product.ApplyDiscount(discount, now); err != nil {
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
