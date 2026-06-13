package entity

import "time"

const AccountIdentityTableName = "account_identities"

type AccountIdentity struct {
	ID              string    `db:"id"`
	AccountID       string    `db:"account_id"`
	Provider        string    `db:"provider"`
	ProviderSubject string    `db:"provider_subject"`
	Email           string    `db:"email"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
}
