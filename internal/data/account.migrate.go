package data

import (
	"context"
	"fmt"

	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/hdb"
	"gitlab.com/wenill/protobuf-go/pb/enumsc"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func (r *AccountRepo) Migrate(ctx context.Context, cf *conf.Config) error {
	if !hdb.CollectionExists(r.data.Main(), entity.AccountCollectionName) {
		err := r.data.Main().CreateCollection(ctx, entity.AccountCollectionName)
		if err != nil {
			return err
		}
		err2 := r.data.Main().CreateCollection(ctx, entity.CounterCollectionName)
		if err2 != nil {
			return err2
		}

		err = r.createFirstAccount(ctx, cf.Auth.ClientId, cf.Auth.ClientSecret)
		if err != nil {
			return err
		}
	}

	return r.createIndexes(ctx)
}

func (r *AccountRepo) createIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		hdb.NewUniqueNullableIndex("username_kind_key"),
		hdb.NewUniqueNullableIndex("email_kind_key"),
		hdb.NewUniqueNullableIndex("phone_kind_key"),
		hdb.NewIndex("username"),
		hdb.NewIndex("email"),
		hdb.NewIndex("phone"),
	}

	idx, err := r.mainCollection().Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return err
	}

	r.log.Infof("Created indexes: %v", idx)

	return nil
}

func (r *AccountRepo) createFirstAccount(ctx context.Context, name string, pass string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("bcrypt error")
	}

	_, err = r.Save(ctx, &model.Account{
		Username: name,
		Password: string(hashedPassword),
		Scopes:   []string{"admin", "service"},
		Name:     "Auth Api Service",
		Kind:     int32(enumsc.UserKind_SERVICE),
		Status:   int32(enumsc.AccountStatus_ENABLE),
		Plan:     int32(enumsc.Plan_NONE),
	})
	if err != nil {
		return err
	}

	r.log.Infof("Created auth-api account. Password: %s", pass)

	return nil
}
