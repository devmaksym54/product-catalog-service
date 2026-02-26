package m_outbox

import (
	"time"

	"cloud.google.com/go/spanner"
)

// Row represents an outbox event row.
type Row struct {
	EventID     string
	EventType   string
	AggregateID string
	Payload     string
	Status      string
	CreatedAt   time.Time
	ProcessedAt spanner.NullTime
}

// InsertMut returns a Spanner insert mutation for the outbox row.
func InsertMut(r *Row) *spanner.Mutation {
	columns := []string{EventID, EventType, AggregateID, Payload, Status, CreatedAt, ProcessedAt}
	values := []interface{}{r.EventID, r.EventType, r.AggregateID, r.Payload, r.Status, r.CreatedAt, r.ProcessedAt}
	return spanner.Insert(Table, columns, values)
}
