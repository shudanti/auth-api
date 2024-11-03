package entity

import (
	"gorm.io/gorm"
	"time"
)

type Account struct {
	ID        uint64         `gorm:"primaryKey"  bson:"_id"`
	Name      string         `bson:"name"`
	Username  string         `gorm:"unique;not null" bson:"username"`
	Password  string         `gorm:"not null" bson:"password"`
	Email     *string        `gorm:"unique"  bson:"email,omitempty"`
	Kind      uint8          `gorm:"default:1" bson:"kind"`
	CreatedAt time.Time      `bson:"created_at"`
	UpdatedAt time.Time      `bson:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" bson:"deleted_at"`
}
