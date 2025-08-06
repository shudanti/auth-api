package entity

import (
	"time"
)

const (
	CounterCollectionName = "counters"
)

// Counter represents a counter document for generating auto-incrementing sequences in MongoDB.
// It's designed to work with MongoDB's FindOneAndUpdate for atomic increments.
type Counter struct {
	// ID is the unique identifier of the counter document.
	// For counters, it's common to use a meaningful string as the _id (e.g., "userid", "orderid").
	ID string `bson:"_id"`

	// Seq holds the current sequence number.
	// This will be atomically incremented to generate the next ID.
	Seq int64 `bson:"seq"`

	// CreatedAt tracks when the counter was first created.
	CreatedAt time.Time `bson:"created_at"`

	// UpdatedAt tracks when the counter was last updated.
	UpdatedAt time.Time `bson:"updated_at"`

	// Namespace is an optional field to categorize counters (e.g., "users", "orders").
	// This helps in organizing different types of counters.
	Namespace string `bson:"namespace,omitempty"`

	// Description provides human-readable information about what this counter is used for.
	Description string `bson:"description,omitempty"`
}

// NewCounter creates and initializes a new Counter with default values.
// The ID should be a meaningful string that identifies what this counter is for.
func NewCounter(id string, defaultSeq int64, namespace ...string) *Counter {
	n := ""
	if len(namespace) > 0 {
		n = namespace[0]
	}

	now := time.Now()
	return &Counter{
		ID:        id,
		Seq:       defaultSeq,
		Namespace: n,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
