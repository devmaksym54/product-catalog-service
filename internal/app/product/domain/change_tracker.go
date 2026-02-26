package domain

// Field names for change tracking.
const (
	FieldName          = "name"
	FieldDescription   = "description"
	FieldCategory      = "category"
	FieldBasePrice     = "base_price"
	FieldDiscount      = "discount"
	FieldStatus        = "status"
	FieldArchivedAt    = "archived_at"
)

// ChangeTracker tracks which fields were modified for optimized updates.
type ChangeTracker struct {
	dirtyFields map[string]bool
}

// NewChangeTracker creates a clean tracker.
func NewChangeTracker() *ChangeTracker {
	return &ChangeTracker{
		dirtyFields: make(map[string]bool),
	}
}

// MarkDirty marks a field as modified.
func (c *ChangeTracker) MarkDirty(field string) {
	if c.dirtyFields == nil {
		c.dirtyFields = make(map[string]bool)
	}
	c.dirtyFields[field] = true
}

// Dirty returns true if the field was modified.
func (c *ChangeTracker) Dirty(field string) bool {
	return c.dirtyFields != nil && c.dirtyFields[field]
}

// Reset clears all dirty flags (e.g. after persist).
func (c *ChangeTracker) Reset() {
	c.dirtyFields = make(map[string]bool)
}
