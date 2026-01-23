package entity

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

const (
	AccountTableName = "accounts"
)

type Scopes []string

func (s Scopes) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	return json.Marshal(s)
}

func (s *Scopes) Scan(value interface{}) error {
	if value == nil {
		*s = []string{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		str, ok := value.(string)
		if !ok {
			return errors.New("type assertion to []byte or string failed")
		}
		bytes = []byte(str)
	}
	return json.Unmarshal(bytes, s)
}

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
	Scopes    Scopes     `db:"scopes"` // Changed to Scopes
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}
