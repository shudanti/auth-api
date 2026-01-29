package entity

import (
	"time"
)

const (
	RefreshTokenTableName = "refresh_tokens"
)

type RefreshToken struct {
	ID           string                 `db:"id"`
	RefreshToken string                 `db:"refresh_token"`
	AccountId    string                 `db:"account_id"`
	ExpiresIn    uint                   `db:"expires_in"`
	Scope        string                 `db:"scope"`
	Data         map[string]interface{} `db:"data"`
	CreatedAt    time.Time              `db:"created_at"`
	UpdatedAt    time.Time              `db:"updated_at"`
	DeletedAt    *time.Time             `db:"deleted_at"`
}
