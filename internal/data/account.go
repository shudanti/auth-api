package data

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/go-helper/hlog"
)

type AccountRepo struct {
	data *Data
	log  hlog.ILogHelper
}

// NewAccountRepo .
func NewAccountRepo(data *Data, logger log.Logger) *AccountRepo {
	return &AccountRepo{
		data: data,
		log:  log.NewHelper(log.With(logger, "repo", "account")),
	}
}

func (r *AccountRepo) Save(ctx context.Context, g *entity.Account) (*entity.Account, error) {
	result := r.data.dbMain.WithContext(ctx).Create(g)

	if result.Error != nil {
		return nil, result.Error
	}
	return g, nil
}

func (r *AccountRepo) Update(ctx context.Context, g *entity.Account) (*entity.Account, error) {
	return g, nil
}

func (r *AccountRepo) FindByUsername(ctx context.Context, username string) (*entity.Account, error) {
	var acc entity.Account
	result := r.data.dbMain.WithContext(ctx).Where("username = ?", username).First(&acc)

	if result.Error != nil {
		return nil, result.Error
	}
	return &acc, nil
}

func (r *AccountRepo) FindById(ctx context.Context, id uint64) (*entity.Account, error) {
	var acc entity.Account
	result := r.data.dbMain.WithContext(ctx).Where("id = ?", id).First(&acc)

	if result.Error != nil {
		return nil, result.Error
	}
	return &acc, nil
}

func (r *AccountRepo) ListAll(context.Context) ([]*entity.Account, error) {
	return nil, nil
}

func (r *AccountRepo) UsernameExists(ctx context.Context, username string) (bool, error) {
	var cnt int64
	result := r.data.dbMain.WithContext(ctx).Table("accounts").Where("username = ?", username).Count(&cnt)

	if result.Error != nil {
		return false, result.Error
	}
	return cnt > 0, nil
}
