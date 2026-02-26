package archive_product

import (
	"context"

	"github.com/example/catalog-proj/internal/app/product/contracts"
	"github.com/example/catalog-proj/internal/app/product/domain"
	"github.com/example/catalog-proj/pkg/clock"
	"github.com/example/catalog-proj/pkg/committer"
	"github.com/example/catalog-proj/commitplan"
)

// Interactor archives a product (soft delete).
type Interactor struct {
	repo      contracts.ProductRepo
	committer committer.Committer
	clock     clock.Clock
}

// NewInteractor creates the use case.
func NewInteractor(repo contracts.ProductRepo, committer committer.Committer, clock clock.Clock) *Interactor {
	return &Interactor{repo: repo, committer: committer, clock: clock}
}

// Request for archive.
type Request struct {
	ProductID string
}

// Execute loads product, archives, builds plan, applies. No outbox event required per task.
func (it *Interactor) Execute(ctx context.Context, req Request) error {
	product, err := it.repo.GetByID(ctx, req.ProductID)
	if err != nil {
		return err
	}
	if product == nil {
		return domain.ErrProductAlreadyArchived
	}
	now := it.clock.Now()
	if err := product.Archive(now); err != nil {
		return err
	}
	plan := commitplan.New()
	if mut := it.repo.UpdateMut(product); mut != nil {
		plan.Add(mut)
	}
	return it.committer.Apply(ctx, plan)
}
