package model

import (
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/go-helper/hdb"
	"time"
)

type Account struct {
	ID        string     `json:"id,omitempty"`
	Name      string     `json:"name"`
	Username  string     `json:"username"`
	Password  string     `json:"password"`
	Email     *string    `json:"email,omitempty"`
	Kind      uint8      `json:"kind"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`
}

func ToAccountEntity(d *Account) (*entity.Account, error) {
	hex, err := hdb.GetObjectId(d.ID)
	if err != nil {
		return nil, err
	}
	return &entity.Account{
		ID:        hex,
		Name:      d.Name,
		Username:  d.Username,
		Password:  d.Password,
		Email:     d.Email,
		Kind:      d.Kind,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
		DeletedAt: d.DeletedAt,
	}, nil
}

func EntityToAccountDto(account *entity.Account) *Account {
	return &Account{
		ID:        account.ID.Hex(),
		Name:      account.Name,
		Username:  account.Username,
		Password:  account.Password,
		Email:     account.Email,
		Kind:      account.Kind,
		CreatedAt: account.CreatedAt,
		UpdatedAt: account.UpdatedAt,
		DeletedAt: account.DeletedAt,
	}
}
