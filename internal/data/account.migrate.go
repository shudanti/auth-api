package data

import (
	"context"
	"fmt"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/hdb"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func (r *AccountRepo) Migrate(ctx context.Context, cf *conf.Config) error {
	if !hdb.CollectionExists(r.data.Main(), "accounts") {
		err := r.data.Main().CreateCollection(ctx, "accounts")
		if err != nil {
			return err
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
		NewUniqueFilteredCompoundIndex("username", "kind"),
		NewUniqueFilteredCompoundIndex("email", "kind"),
		NewUniqueFilteredCompoundIndex("phone", "kind"),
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
		Kind:     1,
	})
	if err != nil {
		return err
	}

	r.log.Infof("Created auth-api account. Password: %s", pass)

	return nil
}

func NewUniqueFilteredCompoundIndex(field1 string, field2 string) mongo.IndexModel {
	return mongo.IndexModel{
		Keys: bson.D{{field1, 1}, {field2, 1}},
		Options: options.Index().
			SetUnique(true).
			SetPartialFilterExpression(bson.M{
				field1: bson.M{
					"$exists": true,
					"$nin":    []interface{}{nil, ""},
				},
			}),
	}
}
