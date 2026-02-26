package complete_order

import (
	"context"
	"testing"
	"time"

	"github.com/example/catalog-proj/commitplan"
	"github.com/example/catalog-proj/order-outbox/contracts"
	"github.com/example/catalog-proj/order-outbox/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCompleteOrder_RaisesEvent(t *testing.T) {
	order := domain.NewOrder("ord-1", "cust-1", 9999)
	now := time.Now()
	err := order.Complete(now)
	require.NoError(t, err)

	events := order.Events.Events()
	require.Len(t, events, 1)
	assert.Equal(t, "order.completed", events[0].EventType())
	ev, ok := events[0].(*domain.OrderCompletedEvent)
	require.True(t, ok)
	assert.Equal(t, "ord-1", ev.OrderID)
	assert.Equal(t, "cust-1", ev.CustomerID)
	assert.Equal(t, int64(9999), ev.TotalAmount)
}

func TestCompleteOrder_UseCaseBuildsPlan(t *testing.T) {
	// Unit test: use a fake repo that records what was passed to OutboxMuts
	var outboxCreatedAt time.Time
	clock := &fixedClock{now: time.Date(2025, 1, 15, 12, 0, 0, 0, time.UTC)}
	fakeRepo := &fakeOrderRepo{
		order: domain.NewOrder("ord-1", "cust-1", 1000),
		recordOutboxTime: func(t time.Time) { outboxCreatedAt = t },
	}
	uc := &Interactor{
		Repo:      fakeRepo,
		Committer: &fakeCommitter{},
		Clock:     clock,
	}

	err := uc.Execute(context.Background(), &Request{OrderID: "ord-1"})
	require.NoError(t, err)
	// Outbox mutations must use the clock time, not time.Now() inside repo
	assert.True(t, outboxCreatedAt.Equal(clock.Now()), "outbox should use use case clock time")
}

type fixedClock struct{ now time.Time }
func (c *fixedClock) Now() time.Time { return c.now }

type fakeOrderRepo struct {
	order            *domain.Order
	recordOutboxTime func(time.Time)
}

func (f *fakeOrderRepo) Retrieve(ctx context.Context, id string) (*domain.Order, error) {
	return f.order, nil
}
func (f *fakeOrderRepo) UpdateMut(order *domain.Order) contracts.Mutation {
	return struct{}{}
}
func (f *fakeOrderRepo) OutboxMuts(order *domain.Order, createdAt time.Time) []contracts.Mutation {
	if f.recordOutboxTime != nil {
		f.recordOutboxTime(createdAt)
	}
	return []contracts.Mutation{struct{}{}}
}

type fakeCommitter struct{}

func (f *fakeCommitter) Apply(ctx context.Context, plan commitplan.Plan) error {
	return nil
}
