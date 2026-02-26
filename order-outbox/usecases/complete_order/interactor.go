package complete_order

import (
	"context"
	"errors"
	"time"

	"github.com/example/catalog-proj/commitplan"
	"github.com/example/catalog-proj/order-outbox/contracts"
)

// Clock provides current time.
type Clock interface {
	Now() time.Time
}

// Committer applies a commit plan.
type Committer interface {
	Apply(ctx context.Context, plan commitplan.Plan) error
}

// Interactor completes an order and persists order + outbox in one plan.
type Interactor struct {
	Repo      contracts.OrderRepository
	Committer Committer
	Clock     Clock
}

// Request ...
type Request struct {
	OrderID string
}

// Execute loads order, calls Complete(), builds plan (order mutation + outbox mutations), applies.
func (uc *Interactor) Execute(ctx context.Context, req *Request) error {
	order, err := uc.Repo.Retrieve(ctx, req.OrderID)
	if err != nil {
		return err
	}
	if order == nil {
		return errOrderNotFound
	}

	now := uc.Clock.Now()
	if err := order.Complete(now); err != nil {
		return err
	}

	plan := commitplan.New()
	if mut := uc.Repo.UpdateMut(order); mut != nil {
		plan.Add(mut)
	}
	for _, m := range uc.Repo.OutboxMuts(order, now) {
		plan.Add(m)
	}
	return uc.Committer.Apply(ctx, plan)
}

var errOrderNotFound = errors.New("order not found")
