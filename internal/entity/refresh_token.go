package entity

import (
	"gorm.io/gorm"
	"time"
)

type RefreshToken struct {
	ID           uint64 `gorm:"primaryKey"`
	RefreshToken string `gorm:"unique;not null;index"`
	AccountId    string `gorm:"not null;index"`
	ExpiresIn    uint
	Scope        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}
