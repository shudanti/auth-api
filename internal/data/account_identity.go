package data

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/hsql"
)

type AccountIdentityRepo struct {
	*hsql.Repository[entity.AccountIdentity, string]
	data IData
	log  *log.Helper
}

func NewAccountIdentityRepo(data *Data, logger log.Logger, _ *conf.Config) *AccountIdentityRepo {
	logHelper := log.NewHelper(log.With(logger, "repo", "account_identity"))
	repo := hsql.NewRepository[entity.AccountIdentity, string](
		data.Main(),
		logHelper,
		entity.AccountIdentityTableName,
		"id",
		true,
	)

	return &AccountIdentityRepo{
		Repository: repo,
		data:       data,
		log:        logHelper,
	}
}

func (r *AccountIdentityRepo) FindAccountID(ctx context.Context, provider, subject string) (string, error) {
	identity, err := r.FindOneByQuery(ctx, hsql.NewQuery().Eq("provider", provider).Eq("provider_subject", subject))
	if err != nil {
		return "", err
	}
	return identity.AccountID, nil
}

func (r *AccountIdentityRepo) Create(ctx context.Context, identity *model.AccountIdentity) error {
	now := time.Now().UTC()
	identity.CreatedAt = now
	identity.UpdatedAt = now

	_, err := r.DB().Exec(ctx, `
		INSERT INTO account_identities (account_id, provider, provider_subject, email, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (provider, provider_subject) DO NOTHING
	`, identity.AccountID, identity.Provider, identity.ProviderSubject, identity.Email, identity.CreatedAt, identity.UpdatedAt)
	return err
}
