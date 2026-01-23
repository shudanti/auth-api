package entity

import (
	"time"
)

const (
	AccountTableName = "accounts"
)

type Account struct {
	ID        string     `db:"id"`
	Name      string     `db:"name"`
	Username  string     `db:"username"`
	Password  string     `db:"password"`
	Email     string     `db:"email"`
	Phone     string     `db:"phone"`
	Kind      int32      `db:"kind"`
	Plan      int32      `db:"plan"`
	Status    int32      `db:"status"`
	Scopes    []string   `db:"scopes"` // Changed to Scopes
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}
