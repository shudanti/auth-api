package entity

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

const (
	AccountCollectionName = "accounts"
)

type Account struct {
	ID              primitive.ObjectID `bson:"_id,omitempty"`
	Name            string             `bson:"name"`
	Username        string             `bson:"username"`
	Password        string             `bson:"password"`
	Email           string             `bson:"email,omitempty"`
	Phone           string             `bson:"phone,omitempty"`
	Kind            int32              `bson:"kind"`
	Plan            int32              `bson:"plan"`
	Status          int32              `bson:"status"`
	Scopes          []string           `bson:"scopes"`
	CreatedAt       time.Time          `bson:"created_at"`
	UpdatedAt       time.Time          `bson:"updated_at"`
	DeletedAt       *time.Time         `bson:"deleted_at"`
	UsernameKindKey string             `bson:"username_kind_key,omitempty"`
	EmailKindKey    string             `bson:"email_kind_key,omitempty"`
	PhoneKindKey    string             `bson:"phone_kind_key,omitempty"`
}
