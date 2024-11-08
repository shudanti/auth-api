package model

import (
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
	DeletedAt    *time.Time
}
