package entity

import "go.mongodb.org/mongo-driver/bson/primitive"

const (
	CounterCollectionName = "counters"
)

type Counter struct {
	ID    primitive.ObjectID `bson:"_id,omitempty"`
	value uint64             `bson:"value"`
}
