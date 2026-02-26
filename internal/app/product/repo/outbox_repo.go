package repo

import (
	"time"

	"cloud.google.com/go/spanner"
	"github.com/example/catalog-proj/internal/models/m_outbox"
)

// OutboxRepo is the Spanner implementation of OutboxRepo.
type OutboxRepo struct{}

// NewOutboxRepo creates an outbox repository.
func NewOutboxRepo() *OutboxRepo {
	return &OutboxRepo{}
}

// InsertMut returns a Spanner insert mutation for one outbox event.
func (r *OutboxRepo) InsertMut(eventID, eventType, aggregateID, payload string, createdAt time.Time) *spanner.Mutation {
	row := &m_outbox.Row{
		EventID:     eventID,
		EventType:   eventType,
		AggregateID: aggregateID,
		Payload:     payload,
		Status:      m_outbox.StatusPending,
		CreatedAt:   createdAt,
	}
	return m_outbox.InsertMut(row)
}
