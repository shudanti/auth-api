package entity

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

type Account struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	Name      string             `bson:"name"`
	Username  string             `bson:"username"`
	Password  string             `bson:"password"`
	Email     *string            `bson:"email,omitempty"`
	Phone     *string            `bson:"phone,omitempty"`
	Kind      uint8              `bson:"kind"`
	Plan      uint8              `bson:"plan"`
	Status    uint8              `bson:"status"`
	CreatedAt time.Time          `bson:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at"`
	DeletedAt *time.Time         `bson:"deleted_at"`
}
