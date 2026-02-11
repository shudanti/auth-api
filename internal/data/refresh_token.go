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

func (r *RefreshTokenRepo) UpdateData(ctx context.Context, id string, data map[string]interface{}) error {
	db := r.Repository.DB()
	// Query: UPDATE refresh_tokens SET data = data || $1, updated_at = $2 WHERE id = $3
	query := `UPDATE refresh_tokens SET data = data || $1, updated_at = $2 WHERE id = $3`

	_, err := db.Exec(ctx, query, data, time.Now().UTC(), id)
	return err
}

func (r *RefreshTokenRepo) FindByUserIDAndMerchantID(ctx context.Context, userID, merchantID string) ([]*model.RefreshToken, error) {
	query := `SELECT id, refresh_token, account_id, expires_in, scope, data, created_at, updated_at, deleted_at FROM refresh_tokens WHERE account_id = $1 AND data->>'mid' = $2 AND deleted_at IS NULL`
	rows, err := r.Repository.DB().Query(ctx, query, userID, merchantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []*model.RefreshToken
	for rows.Next() {
		var e entity.RefreshToken
		if err := rows.Scan(&e.ID, &e.RefreshToken, &e.AccountId, &e.ExpiresIn, &e.Scope, &e.Data, &e.CreatedAt, &e.UpdatedAt, &e.DeletedAt); err != nil {
			return nil, err
		}
		tokens = append(tokens, &model.RefreshToken{
			ID:           e.ID,
			RefreshToken: e.RefreshToken,
			AccountId:    e.AccountId,
			ExpiresIn:    e.ExpiresIn,
			Scope:        e.Scope,
			Data:         e.Data,
			CreatedAt:    e.CreatedAt,
			UpdatedAt:    e.UpdatedAt,
			DeletedAt:    e.DeletedAt,
		})
	}
	return tokens, nil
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
