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

type RefreshTokenRepo struct {
	*hsql.Repository[entity.RefreshToken, string]
	data IData
	log  *log.Helper
}

func NewRefreshTokenRepo(data *Data, logger log.Logger, cf *conf.Config) *RefreshTokenRepo {
	logHelper := log.NewHelper(log.With(logger, "repo", "refresh_token"))
	repo := hsql.NewRepository[entity.RefreshToken, string](
		data.Main(),
		logHelper,
		entity.RefreshTokenTableName,
		"id",
		false,
	)
	return &RefreshTokenRepo{
		Repository: repo,
		data:       data,
		log:        logHelper,
	}
}

func (r *RefreshTokenRepo) UpdateDataByUserIDAndMerchantID(ctx context.Context, userID, merchantID string, data map[string]interface{}) error {
	db := r.Repository.DB()
	// Query: UPDATE refresh_tokens SET data = data || $1, updated_at = $2 WHERE account_id = $3 AND data->>'mid' = $4
	query := `UPDATE refresh_tokens SET data = data || $1, updated_at = $2 WHERE account_id = $3 AND data->>'mid' = $4`

	_, err := db.Exec(ctx, query, data, time.Now().UTC(), userID, merchantID)
	return err
}

func (r *RefreshTokenRepo) FindByID(ctx context.Context, id string) (*model.RefreshToken, error) {
	e, err := r.Repository.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &model.RefreshToken{
		ID:           e.ID,
		RefreshToken: e.RefreshToken,
		AccountId:    e.AccountId,
		ExpiresIn:    e.ExpiresIn,
		Scope:        e.Scope,
		Data:         e.Data,
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
		DeletedAt:    e.DeletedAt,
	}, nil
}

func (r *RefreshTokenRepo) Save(ctx context.Context, token *model.RefreshToken) error {
	entity := &entity.RefreshToken{
		ID:           token.ID,
		RefreshToken: token.RefreshToken,
		AccountId:    token.AccountId,
		ExpiresIn:    token.ExpiresIn,
		Scope:        token.Scope,
		Data:         token.Data,
		CreatedAt:    token.CreatedAt,
		UpdatedAt:    token.UpdatedAt,
		DeletedAt:    token.DeletedAt,
	}
	return r.Repository.Create(ctx, entity)
}
