package data

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/hdb"
	"gitlab.com/wenill/go-helper/hlog"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type AccountRepo struct {
	data IData
	log  hlog.ILogHelper
}

// NewAccountRepo .
func NewAccountRepo(data *Data, logger log.Logger, cf *conf.Config) *AccountRepo {
	ret := &AccountRepo{
		data: data,
		log:  log.NewHelper(log.With(logger, "repo", "account")),
	}

	err := ret.Migrate(context.Background(), cf)
	if err != nil {
		return nil
	}
	return ret
}

func (r *AccountRepo) mainCollection() *mongo.Collection {
	return r.data.Main().Collection("accounts")
}

func (r *AccountRepo) slaveCollection() *mongo.Collection {
	return r.data.Slave().Collection("accounts")
}

func (r *AccountRepo) Save(ctx context.Context, g *model.Account) (*model.Account, error) {
	account, err := model.ToAccountEntity(g)
	if err != nil {
		return nil, err
	}
	oid, err := hdb.InsertNewId(ctx, r.log, r.mainCollection(), account)
	if err != nil {
		return nil, err
	}

	g.ID = oid.Hex()
	return g, nil
}

func (r *AccountRepo) Update(ctx context.Context, g *model.Account) (*model.Account, error) {
	return g, nil
}

func (r *AccountRepo) FindByUsername(ctx context.Context, username string) (*model.Account, error) {
	var acc entity.Account
	filter := map[string]interface{}{"username": username}
	err := hdb.FindOne(ctx, r.log, r.slaveCollection(), &acc, filter)
	if err != nil {
		return nil, err
	}

	return model.EntityToAccountDto(&acc), nil
}

func (r *AccountRepo) FindById(ctx context.Context, id string) (*model.Account, error) {
	var acc entity.Account
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	filter := map[string]interface{}{"_id": objID}
	err = hdb.FindOne(ctx, r.log, r.slaveCollection(), &acc, filter)
	if err != nil {
		return nil, err
	}
	return model.EntityToAccountDto(&acc), nil
}

func (r *AccountRepo) ListAll(context.Context) ([]*model.Account, error) {
	return nil, nil
}

func (r *AccountRepo) UsernameExists(ctx context.Context, username string) (bool, error) {
	filter := map[string]interface{}{"username": username}

	count, err := hdb.Count(ctx, r.log, r.slaveCollection(), filter)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
