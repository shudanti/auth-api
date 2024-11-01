package entity

import (
	"gorm.io/gorm"
	"time"
)

type Account struct {
	ID        uint64 `gorm:"primaryKey"`
	Name      string
	Username  string  `gorm:"unique;not null"`
	Password  string  `gorm:"not null"`
	Email     *string `gorm:"unique"`
	Kind      uint8   `gorm:"default:1"`
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
}
