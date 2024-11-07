package data

import (
	"context"
	"fmt"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/go-helper/hdb"
	"gitlab.com/wenill/go-helper/util/urand"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

func (r *AccountRepo) Migrate(ctx context.Context, cf *conf.Config) error {
	if !hdb.CollectionExists(r.data.Main(), "accounts") {
		err := r.data.Main().CreateCollection(ctx, "accounts")
		if err != nil {
			return err
		}

		err = r.createFirstAccount(ctx, cf.Auth.ClientId)
		if err != nil {
			return err
		}
	}

	return r.createIndexes(ctx)
}

func (r *AccountRepo) createIndexes(ctx context.Context) error {
	indexes := []mongo.IndexModel{
		hdb.NewUniqueIndex("username"),
		hdb.NewUniqueNullableIndex("email"),
	}

	idx, err := r.mainCollection().Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return err
	}

	r.log.Infof("Created indexes: %v", idx)

	return nil
}

func (r *AccountRepo) createFirstAccount(ctx context.Context, name string) error {
	pass := urand.RandString(5)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("bcrypt error")
	}

	_, err = r.Save(ctx, &entity.Account{
		Username: name,
		Password: string(hashedPassword),
		Kind:     1,
	})
	if err != nil {
		return err
	}

	r.log.Infof("Created auth-api account. Password: %s", pass)

	return nil
}
