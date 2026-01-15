package data

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hdb"
	"gitlab.com/wenill/go-helper/hlog"
	"gitlab.com/wenill/go-helper/util/umap"
	"gitlab.com/wenill/go-helper/util/uvar"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AccountRepo struct {
	*hdb.MongoRepository[entity.Account]
	data        IData
	log         hlog.ILogHelper
	counterRepo CounterRepo
}

// NewAccountRepo .
func NewAccountRepo(data *Data, logger log.Logger, cf *conf.Config, counterRepo *CounterRepo) *AccountRepo {
	logHelper := log.NewHelper(log.With(logger, "repo", "account"))
	coll := data.Main().Collection(entity.AccountCollectionName)

	ret := &AccountRepo{
		MongoRepository: hdb.NewMongoRepository[entity.Account](coll, logHelper),
		data:            data,
		log:             logHelper,
	}

	err := ret.Migrate(context.Background(), cf)
	if err != nil {
		panic(err)
	}

	id, err := counterRepo.getNewId(context.Background(), entity.AccountCollectionName)
	if err != nil {
		return nil
	}
	print(id)
	return ret
}

func (r *AccountRepo) Save(ctx context.Context, g *model.Account) (*model.Account, error) {
	g.UpdatedAt = time.Now().UTC()
	g.CreatedAt = time.Now().UTC()
	account, err := model.ToAccountEntity(g)
	if err != nil {
		return nil, err
	}
	oid, err := r.Create(ctx, account)
	if err != nil {
		return nil, err
	}

	g.ID = oid.Hex()
	return g, nil
}

func (r *AccountRepo) Update(ctx context.Context, in *model.AccountPatch) error {
	if in == nil {
		return apierr.NewInternalServer("account patch is nil", "1000")
	}

	patch := umap.NewMapBuilder().
		AddIfNotNil("name", in.Name).
		AddIfNotNil("username", in.Username).
		AddIfNotNil("password", in.Password).
		AddIfNotNil("email", in.Email).
		AddIfNotNil("kind", in.Kind).
		AddIfNotNil("plan", in.Plan).
		AddIfNotNil("status", in.Status)

	if patch.Count() == 0 {
		return nil
	}

	patch.Add("updated_at", time.Now().UTC())

	return r.MongoRepository.Update(ctx, in.Id, patch.Build())
}

func (r *AccountRepo) FindByUsername(ctx context.Context, username string) (*model.Account, error) {
	acc, err := r.FindOneByFilter(ctx, map[string]interface{}{"username": username})
	if err != nil {
		return nil, err
	}
	return model.EntityToAccountDto(acc), nil
}

func (r *AccountRepo) FindByEmail(ctx context.Context, email string) (*model.Account, error) {
	acc, err := r.FindOneByFilter(ctx, map[string]interface{}{"email": email})
	if err != nil {
		return nil, err
	}
	return model.EntityToAccountDto(acc), nil
}

func (r *AccountRepo) FindByPhone(ctx context.Context, phone string) (*model.Account, error) {
	acc, err := r.FindOneByFilter(ctx, map[string]interface{}{"phone": phone})
	if err != nil {
		return nil, err
	}
	return model.EntityToAccountDto(acc), nil
}

func (r *AccountRepo) FindById(ctx context.Context, id string) (*model.Account, error) {
	acc, err := r.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return model.EntityToAccountDto(acc), nil
}

func (r *AccountRepo) Count(ctx context.Context, filter *model.AccountFilter) (int64, error) {
	accFilter, err := r.getFilter(filter)
	if err != nil {
		return 0, err
	}
	return r.MongoRepository.Count(ctx, accFilter)
}

func (r *AccountRepo) CountOr(ctx context.Context, filter *model.AccountFilter) (int64, error) {
	accFilter, err := r.getFilterOr(filter)
	if err != nil {
		return 0, err
	}
	return r.MongoRepository.Count(ctx, accFilter)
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
	err = hdb.GetList(ctx, r.log, r.Collection(), &accounts, accFilter, page, projection)

	if err != nil {
		return nil, err
	}
	return uvar.ConvertList(accounts, model.EntityToAccountDto), nil
}

func (r *AccountRepo) UsernameExists(ctx context.Context, username string) (bool, error) {
	return r.ExistsByFilter(ctx, map[string]interface{}{"username": username})
}

func (r *AccountRepo) getFilter(filter *model.AccountFilter) (map[string]interface{}, error) {
	if filter == nil {
		return nil, apierr.NewInternalServer("account patch is nil", "1000")
	}

	objIds, err := hdb.GetListObjectId(filter.Ids)
	if err != nil {
		return nil, err
	}

	accFilter := umap.NewMapBuilder().
		AddIfNotNil("username", filter.Username).
		AddIfNotNil("email", filter.Email).
		AddIfNotNil("phone", filter.Phone).
		AddIfNotNil("kind", filter.Kind).
		AddIfNotNil("plan", filter.Plan).
		AddIfNotNil("status", filter.Status).
		AddIfNotNil("username_kind_key", filter.UsernameKindKey).
		AddIfNotNil("email_kind_key", filter.EmailKindKey).
		AddIfNotNil("phone_kind_key", filter.PhoneKindKey).
		AddTimeRangeFilter("created_at", filter.FromTime, filter.ToTime)

	if objIds != nil {
		accFilter.Add("_id", hdb.QueryIn(objIds))
	}

	if filter.Name != nil {
		accFilter.Add("name", hdb.QueryLike(*filter.Name))
	}
	if filter.Usernames != nil {
		accFilter.Add("username", hdb.QueryIn(filter.Usernames))
	}

	return accFilter.Build(), nil
}

func (r *AccountRepo) getFilterOr(filter *model.AccountFilter) (map[string]interface{}, error) {
	andFilter, err := r.getFilter(filter)
	if err != nil {
		return nil, err
	}

	var orList []interface{}
	for k, v := range andFilter {
		orList = append(orList, map[string]interface{}{k: v})
	}

	if len(orList) == 0 {
		return map[string]interface{}{}, nil
	}

	return map[string]interface{}{
		"$or": orList,
	}, nil
}
