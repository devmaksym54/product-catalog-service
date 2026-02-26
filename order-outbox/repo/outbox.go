package repo

import (
	"encoding/json"
	"time"

	"github.com/example/catalog-proj/order-outbox/domain"
)

// OutboxEntry represents one outbox row (conceptually; actual type depends on DB).
type OutboxEntry struct {
	ID          string
	EventType   string
	AggregateID string
	Payload     string
	Status      string
	CreatedAt   time.Time
}

// InsertMut builds an outbox mutation for one event.
// Uses createdAt from the use case (domain/event time), NOT time.Now(), so ordering and tests are correct.
func InsertMut(event domain.DomainEvent, aggregateID string, createdAt time.Time) interface{} {
	payload, _ := json.Marshal(event)
	return &OutboxEntry{
		ID:          newUUID(),
		EventType:   event.EventType(),
		AggregateID: aggregateID,
		Payload:     string(payload),
		Status:      "pending",
		CreatedAt:   createdAt,
	}
}

func newUUID() string {
	// In real code use github.com/google/uuid
	return "generated-uuid"
}
