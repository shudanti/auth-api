package data

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hsql"
	"gitlab.com/wenill/go-helper/util/umap"
)

type AccountRepo struct {
	*hsql.Repository[entity.Account, string]
	data IData
	log  *log.Helper
}

// NewAccountRepo .
func NewAccountRepo(data *Data, logger log.Logger, cf *conf.Config) *AccountRepo {
	logHelper := log.NewHelper(log.With(logger, "repo", "account"))

	// Initialize Generic Repository
	// autoIncrement=false because we handle UUID generation or rely on DB default
	repo := hsql.NewRepository[entity.Account, string](
		data.Main(),
		logHelper,
		entity.AccountTableName,
		"id",
		true,
	)

	return &AccountRepo{
		Repository: repo,
		data:       data,
		log:        logHelper,
	}
}

func (r *AccountRepo) Save(ctx context.Context, g *model.Account) (*model.Account, error) {
	g.UpdatedAt = time.Now().UTC()
	g.CreatedAt = time.Now().UTC()

	accountEntity := model.ToAccountEntity(g)

	// Use CreateReturningID for Postgres to get the generated ID if not set
	id, err := r.CreateReturningID(ctx, accountEntity)
	if err != nil {
		return nil, err
	}
	g.ID = id
	return g, nil
}

func (r *AccountRepo) Update(ctx context.Context, in *model.AccountPatch) error {
	if in == nil {
		return apierr.NewInternalServer("account patch is nil", "A1000") // herror:ignore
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

	return r.UpdateByID(ctx, in.Id, patch.Build())
}

func (r *AccountRepo) FindByUsername(ctx context.Context, username string) (*model.Account, error) {
	query := hsql.NewQuery().Eq("username", username)
	acc, err := r.FindOneByQuery(ctx, query)
	if err != nil {
		return nil, err
	}
	return model.EntityToAccountDto(acc), nil
}

func (r *AccountRepo) FindByEmail(ctx context.Context, email string) (*model.Account, error) {
	query := hsql.NewQuery().Eq("email", email)
	acc, err := r.FindOneByQuery(ctx, query)
	if err != nil {
		return nil, err
	}
	return model.EntityToAccountDto(acc), nil
}

func (r *AccountRepo) FindByEmailAndKind(ctx context.Context, email string, kind int32) (*model.Account, error) {
	query := hsql.NewQuery().Eq("email", email).Eq("kind", kind)
	acc, err := r.FindOneByQuery(ctx, query)
	if err != nil {
		return nil, err
	}
	return model.EntityToAccountDto(acc), nil
}

func (r *AccountRepo) FindByPhone(ctx context.Context, phone string) (*model.Account, error) {
	query := hsql.NewQuery().Eq("phone", phone)
	acc, err := r.FindOneByQuery(ctx, query)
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
	query, err := r.buildQuery(filter)
	if err != nil {
		return 0, err
	}
	return r.CountByQuery(ctx, query)
}

func (r *AccountRepo) CheckIfExistsByUniqueKey(ctx context.Context, username, email, phone string, kind int32) (bool, error) {
	// Build a raw SQL query with OR conditions for each non-empty identifier
	// Each identifier is unique per kind
	db := r.Repository.DB()

	var conditions []string
	var args []interface{}
	argIdx := 0

	if username != "" {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("(username = $%d AND kind = $%d)", argIdx, argIdx+1))
		args = append(args, username, kind)
		argIdx++
	}
	if email != "" {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("(email = $%d AND kind = $%d)", argIdx, argIdx+1))
		args = append(args, email, kind)
		argIdx++
	}
	if phone != "" {
		argIdx++
		conditions = append(conditions, fmt.Sprintf("(phone = $%d AND kind = $%d)", argIdx, argIdx+1))
		args = append(args, phone, kind)
		argIdx++
	}

	if len(conditions) == 0 {
		return false, nil
	}

	query := fmt.Sprintf("SELECT 1 FROM %s WHERE %s LIMIT 1", entity.AccountTableName, strings.Join(conditions, " OR "))

	return hsql.Exists(ctx, r.log, db, query, args...)
}

func (r *AccountRepo) ListAll(ctx context.Context, filter *model.AccountFilter, page hsql.IPaging) ([]*model.Account, error) {
	query, err := r.buildQuery(filter)
	if err != nil {
		return nil, err
	}

	// Exclude password field
	// hsql.Query doesn't strictly support exclusion logic easily in builder if we want "Select * except password"
	// without listing all other columns manually.
	// But `model.Account` has `json:"password"` so it's fine if we fetch it and it's hashed.
	// However, to follow partial retrieval optimization:
	query = query.Columns("id", "name", "username", "email", "phone", "kind", "plan", "status", "scopes", "created_at", "updated_at", "deleted_at")

	if page != nil {
		query = query.Paging(page)
	}

	accounts, err := r.FindByQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	// Convert entities to DTOs
	var result []*model.Account
	for _, acc := range accounts {
		// hsql returns []T not []*T
		// So we take address of acc
		temp := acc
		result = append(result, model.EntityToAccountDto(&temp))
	}
	return result, nil
}

func (r *AccountRepo) UsernameExists(ctx context.Context, username string) (bool, error) {
	return r.ExistsByQuery(ctx, hsql.NewQuery().Eq("username", username))
}

func (r *AccountRepo) buildQuery(filter *model.AccountFilter) (hsql.Query, error) {
	if filter == nil {
		return hsql.Query{}, apierr.NewInternalServer("account filter is nil", "A1000") // herror:ignore
	}

	q := hsql.NewQuery()

	if len(filter.Ids) > 0 {
		q = q.In("id", convertToInterfaceSlice(filter.Ids)...)
	}
	if filter.Username != nil {
		q = q.Eq("username", *filter.Username)
	}
	if filter.Email != nil {
		q = q.Eq("email", *filter.Email)
	}
	if filter.Phone != nil {
		q = q.Eq("phone", *filter.Phone)
	}
	if filter.Kind != nil {
		q = q.Eq("kind", *filter.Kind)
	}
	if filter.Plan != nil {
		q = q.Eq("plan", *filter.Plan)
	}
	if filter.Status != nil {
		q = q.Eq("status", *filter.Status)
	}

	if filter.FromTime != nil {
		q = q.Gte("created_at", *filter.FromTime)
	}
	if filter.ToTime != nil {
		q = q.Lte("created_at", *filter.ToTime)
	}

	if filter.Name != nil {
		q = q.Like("name", "%"+*filter.Name+"%")
	}
	if len(filter.Usernames) > 0 {
		q = q.In("username", convertToInterfaceSlice(filter.Usernames)...)
	}

	return q, nil
}

func convertToInterfaceSlice[T any](slice []T) []interface{} {
	interfaces := make([]interface{}, len(slice))
	for i, v := range slice {
		interfaces[i] = v
	}
	return interfaces
}
