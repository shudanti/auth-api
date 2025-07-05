package data

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hdb"
	"gitlab.com/wenill/go-helper/hlog"
	"gitlab.com/wenill/go-helper/util/uvar"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"time"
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
	g.UpdatedAt = time.Now().UTC()
	g.CreatedAt = time.Now().UTC()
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

func (r *AccountRepo) Update(ctx context.Context, in *model.AccountPatch) error {
	patch := make(map[string]interface{})

	if in == nil {
		return apierr.NewInternalServer("account patch is nil", "1000")
	}

	if in.Name != nil {
		patch["name"] = *in.Name
	}
	if in.Username != nil {
		patch["username"] = *in.Username
	}
	if in.Password != nil {
		patch["password"] = *in.Password
	}
	if in.Email != nil {
		patch["email"] = *in.Email
	}
	if in.Kind != nil {
		patch["kind"] = *in.Kind
	}
	if in.Plan != nil {
		patch["plan"] = *in.Plan
	}
	if in.Status != nil {
		patch["status"] = *in.Status
	}

	if len(patch) == 0 {
		return nil
	}

	patch["updated_at"] = time.Now().UTC()

	objID, err := primitive.ObjectIDFromHex(in.Id)
	if err != nil {
		return err
	}

	filter := map[string]interface{}{"_id": objID}
	ret, err := hdb.Update(ctx, r.log, r.mainCollection(), filter, patch)
	if err != nil {
		return err
	}

	if ret.MatchedCount == 0 {
		return apierr.NewNotFound("Account not found", "1003")
	}
	return err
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

func (r *AccountRepo) Count(ctx context.Context, filter *model.AccountFilter) (int64, error) {
	accFilter, err := r.getFilter(filter)
	if err != nil {
		return 0, err
	}
	count, err := hdb.Count(ctx, r.log, r.slaveCollection(), accFilter)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *AccountRepo) CountOr(ctx context.Context, filter *model.AccountFilter) (int64, error) {
	accFilter, err := r.getFilterOr(filter)
	if err != nil {
		return 0, err
	}
	count, err := hdb.Count(ctx, r.log, r.slaveCollection(), accFilter)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *AccountRepo) ListAll(ctx context.Context, filter *model.AccountFilter, page hdb.IPaging) ([]*model.Account, error) {
	var accounts []*entity.Account
	accFilter, err := r.getFilter(filter)
	if err != nil {
		return nil, err
	}

	projection := options.Find().SetProjection(bson.D{
		{"password", 0},
	})
	err = hdb.GetList(ctx, r.log, r.slaveCollection(), &accounts, accFilter, page, projection)

	if err != nil {
		return nil, err
	}
	return uvar.ConvertList(accounts, model.EntityToAccountDto), nil
}

func (r *AccountRepo) UsernameExists(ctx context.Context, username string) (bool, error) {
	filter := map[string]interface{}{"username": username}

	count, err := hdb.Count(ctx, r.log, r.slaveCollection(), filter)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *AccountRepo) getFilter(filter *model.AccountFilter) (map[string]interface{}, error) {
	accFilter := make(map[string]interface{})
	if filter == nil {
		return nil, apierr.NewInternalServer("account patch is nil", "1000")
	}

	objIds, err := hdb.GetListObjectId(filter.Ids)
	if err != nil {
		return nil, err
	}
	if filter.Ids != nil {
		accFilter["_id"] = hdb.QueryIn(objIds)
	}

	if filter.Name != nil {
		accFilter["name"] = hdb.QueryLike(*filter.Name)
	}
	if filter.Username != nil {
		accFilter["username"] = *filter.Username
	}
	if filter.Usernames != nil {
		accFilter["username"] = hdb.QueryIn(filter.Usernames)
	}
	if filter.Email != nil {
		accFilter["email"] = *filter.Email
	}
	if filter.Phone != nil {
		accFilter["phone"] = *filter.Phone
	}
	if filter.Kind != nil {
		accFilter["kind"] = *filter.Kind
	}
	if filter.Plan != nil {
		accFilter["plan"] = *filter.Plan
	}
	if filter.Status != nil {
		accFilter["status"] = *filter.Status
	}
	if filter.UsernameKindKey != nil {
		accFilter["username_kind_key"] = *filter.UsernameKindKey
	}
	if filter.EmailKindKey != nil {
		accFilter["email_kind_key"] = *filter.EmailKindKey
	}
	if filter.PhoneKindKey != nil {
		accFilter["phone_kind_key"] = *filter.PhoneKindKey
	}

	createdAtFilter := make(map[string]interface{})
	if filter.FromTime != nil {
		createdAtFilter["$gte"] = *filter.FromTime
	}

	if filter.ToTime != nil {
		createdAtFilter["lte"] = *filter.ToTime
	}

	if len(createdAtFilter) > 0 {
		accFilter["created_at"] = createdAtFilter
	}

	return accFilter, nil
}

func (r *AccountRepo) getFilterOr(filter *model.AccountFilter) (map[string]interface{}, error) {
	andFilter, err := r.getFilter(filter)
	if err != nil {
		return nil, err
	}
	orFilter := map[string]interface{}{
		"$or": andFilter,
	}

	return orFilter, nil
}
