package model

import (
	"time"

	"gitlab.com/wenill/auth-api/internal/entity"
)

type AccountIdentity struct {
	ID              string    `json:"id,omitempty"`
	AccountID       string    `json:"account_id"`
	Provider        string    `json:"provider"`
	ProviderSubject string    `json:"provider_subject"`
	Email           string    `json:"email,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func ToAccountIdentityEntity(d *AccountIdentity) *entity.AccountIdentity {
	return &entity.AccountIdentity{
		ID:              d.ID,
		AccountID:       d.AccountID,
		Provider:        d.Provider,
		ProviderSubject: d.ProviderSubject,
		Email:           d.Email,
		CreatedAt:       d.CreatedAt,
		UpdatedAt:       d.UpdatedAt,
	}
}

func EntityToAccountIdentityDto(identity *entity.AccountIdentity) *AccountIdentity {
	return &AccountIdentity{
		ID:              identity.ID,
		AccountID:       identity.AccountID,
		Provider:        identity.Provider,
		ProviderSubject: identity.ProviderSubject,
		Email:           identity.Email,
		CreatedAt:       identity.CreatedAt,
		UpdatedAt:       identity.UpdatedAt,
	}
}
