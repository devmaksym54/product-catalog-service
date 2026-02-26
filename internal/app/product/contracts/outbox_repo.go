package contracts

import (
	"time"

	"cloud.google.com/go/spanner"
)

// OutboxRepo writes outbox entries. Returns mutations; does not apply them.
type OutboxRepo interface {
	InsertMut(eventID, eventType, aggregateID, payload string, createdAt time.Time) *spanner.Mutation
}
