package entity

import (
	"gorm.io/gorm"
	"time"
)

type RefreshToken struct {
	ID           string
	RefreshToken string
	AccountId    string
	ExpiresIn    uint
	Scope        string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}
