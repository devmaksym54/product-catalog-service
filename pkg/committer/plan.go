package committer

import (
	"context"

	"github.com/example/catalog-proj/commitplan"
)

// Committer applies a commit plan (e.g. via Spanner driver).
type Committer interface {
	Apply(ctx context.Context, plan commitplan.Plan) error
}
