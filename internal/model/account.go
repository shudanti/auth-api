package model

import (
	"time"

	"gitlab.com/wenill/auth-api/internal/entity"
)

type Account struct {
	ID        string     `json:"id,omitempty"`
	Name      string     `json:"name"`
	Username  string     `json:"username"`
	Password  string     `json:"password"`
	Email     string     `json:"email,omitempty"`
	Phone     string     `json:"phone,omitempty"`
	Kind      int32      `json:"kind"`
	Plan      int32      `json:"plan"`
	Status    int32      `json:"status"`
	Scopes    []string   `json:"scopes"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

// ToAccountEntity converts model.Account to entity.Account
func ToAccountEntity(d *Account) *entity.Account {
	return &entity.Account{
		ID:        d.ID,
		Name:      d.Name,
		Username:  d.Username,
		Password:  d.Password,
		Email:     d.Email,
		Phone:     d.Phone,
		Kind:      d.Kind,
		Plan:      d.Plan,
		Status:    d.Status,
		Scopes:    entity.Scopes(d.Scopes),
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
		DeletedAt: d.DeletedAt,
	}
}

func EntityToAccountDto(account *entity.Account) *Account {
	return &Account{
		ID:        account.ID,
		Name:      account.Name,
		Username:  account.Username,
		Password:  account.Password,
		Email:     account.Email,
		Phone:     account.Phone,
		Kind:      account.Kind,
		Plan:      account.Plan,
		Status:    account.Status,
		Scopes:    []string(account.Scopes),
		CreatedAt: account.CreatedAt,
		UpdatedAt: account.UpdatedAt,
		DeletedAt: account.DeletedAt,
	}
}

type AccountFilter struct {
	Ids       []string
	Name      *string
	Username  *string
	Usernames []string
	Email     *string
	Phone     *string
	Kind      *int32
	Plan      *int32
	Status    *int32
	FromTime  *time.Time
	ToTime    *time.Time
}

type AccountPatch struct {
	Id        string
	Name      *string
	Username  *string
	Password  *string
	Email     *string
	Phone     *string
	Kind      *int32
	Plan      *int32
	Status    *int32
	CreatedAt *time.Time
	UpdatedAt *time.Time
	DeletedAt *time.Time
}
