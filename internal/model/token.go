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
	Data         map[string]interface{}
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}

// InspectMembershipResult contains the result of membership validation from identity-api
type InspectMembershipResult struct {
	Valid      bool
	Role       string
	MerchantID string
	LocationID string
}
