package data

import (
	"context"
	"errors"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hlog"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"math/rand"
)

type AccountMongoRepo struct {
	data *MongoData
	log  hlog.ILogHelper
}

// NewAccountMongoRepo .
func NewAccountMongoRepo(data *MongoData, logger log.Logger) *AccountMongoRepo {
	return &AccountMongoRepo{
		data: data,
		log:  log.NewHelper(log.With(logger, "repo", "account-mongo")),
	}
}

func (r *AccountMongoRepo) SaveOne(ctx context.Context, g *entity.Account) (*entity.Account, error) {
	g.ID = uint64(rand.Int31())
	_, err := r.data.queryDb.Collection("accounts").InsertOne(ctx, g)
	if err != nil {
		return nil, err
	}

	return g, nil
}

func (r *AccountMongoRepo) Save(ctx context.Context, g *entity.Account) (*entity.Account, error) {
	g.ID = uint64(rand.Int31())
	docs := make([]mongo.WriteModel, 1)
	docs[0] = mongo.NewReplaceOneModel().SetFilter(bson.D{{"_id", g.ID}}).
		SetReplacement(g).SetUpsert(true)

	_, err := r.data.queryDb.Collection("accounts").BulkWrite(ctx, docs)
	if err != nil {
		return nil, err
	}

	return g, nil
}

func (r *AccountMongoRepo) Update(ctx context.Context, g *entity.Account) (*entity.Account, error) {
	return g, nil
}

func (r *AccountMongoRepo) FindByUsername(ctx context.Context, username string) (*entity.Account, error) {
	filter := bson.D{{"username", username}}
	var result = &entity.Account{}
	err := r.data.queryDb.Collection("accounts").FindOne(ctx, filter).Decode(result)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apierr.NewNotFound("username not found", "3031")
		} else {
			r.log.Error(err)
			return nil, err
		}
	}
	return result, nil
}

func (r *AccountMongoRepo) FindById(ctx context.Context, id uint64) (*entity.Account, error) {
	filter := bson.D{{"_id", id}}
	var result = &entity.Account{}
	err := r.data.queryDb.Collection("accounts").FindOne(ctx, filter).Decode(result)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apierr.NewNotFound("username not found", "3031")
		} else {
			r.log.Error(err)
			return nil, err
		}
	}
	return result, nil
}

func (r *AccountMongoRepo) ListAll(context.Context) ([]*entity.Account, error) {
	return nil, nil
}

func (r *AccountMongoRepo) UsernameExists(ctx context.Context, username string) (bool, error) {
	filter := bson.D{{"username", username}}
	count, err := r.data.queryDb.Collection("accounts").CountDocuments(ctx, filter)

	if err != nil {
		r.log.Error(err)
		return false, err
	}
	return count > 0, err
}
