package spanner

import (
	"context"

	"cloud.google.com/go/spanner"
	"github.com/example/catalog-proj/commitplan"
)

// Committer applies a commit plan to Spanner in a single transaction.
type Committer struct {
	client *spanner.Client
}

// NewCommitter creates a Spanner committer.
func NewCommitter(client *spanner.Client) *Committer {
	return &Committer{client: client}
}

// Apply runs all mutations from the plan in one read-write transaction.
func (c *Committer) Apply(ctx context.Context, plan commitplan.Plan) error {
	muts := plan.Mutations()
	if len(muts) == 0 {
		return nil
	}

	spannerMuts := make([]*spanner.Mutation, 0, len(muts))
	for _, m := range muts {
		if sm, ok := m.(*spanner.Mutation); ok {
			spannerMuts = append(spannerMuts, sm)
		}
	}
	if len(spannerMuts) == 0 {
		return nil
	}

	_, err := c.client.Apply(ctx, spannerMuts)
	return err
}
