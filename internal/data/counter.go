package data

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/go-helper/hdb"
	"gitlab.com/wenill/go-helper/hlog"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"time"
)

type CounterRepo struct {
	data IData
	log  hlog.ILogHelper
}

// NewCounterRepo .
func NewCounterRepo(data *Data, logger log.Logger) *CounterRepo {
	ret := &CounterRepo{
		data: data,
		log:  log.NewHelper(log.With(logger, "repo", "counters")),
	}

	return ret
}

func (r *CounterRepo) mainCollection() *mongo.Collection {
	return r.data.Main().Collection("counters")
}

func (r *CounterRepo) slaveCollection() *mongo.Collection {
	return r.data.Slave().Collection("counters")
}

func (r *CounterRepo) getNewId(ctx context.Context, key string) (int64, error) {
	filter := map[string]interface{}{"_id": key}
	update := bson.M{
		"$inc":         bson.M{"seq": 1},
		"$setOnInsert": bson.M{"created_at": time.Now()},
		"$set":         bson.M{"updated_at": time.Now()},
	}
	counter := &entity.Counter{}
	ret, err := hdb.FindOneAndUpdate(ctx, r.log, r.mainCollection(), filter, update)
	if err != nil {
		return 0, err
	}

	err = ret.Decode(counter)
	if err != nil {
		return 0, err
	}
	return counter.Seq, nil
}

func (r *CounterRepo) getNewIdDetail(ctx context.Context, key string, increment int64, description string, namespace string) (int64, error) {
	filter := map[string]interface{}{"_id": key}
	update := bson.M{
		"$inc":         bson.M{"seq": increment},
		"$setOnInsert": bson.M{"created_at": time.Now()},
		"$set":         bson.M{"updated_at": time.Now(), "namespace": namespace, "description": description},
	}
	counter := &entity.Counter{}
	ret, err := hdb.FindOneAndUpdate(ctx, r.log, r.mainCollection(), filter, update)
	if err != nil {
		return 0, err
	}

	err = ret.Decode(counter)
	if err != nil {
		return 0, err
	}
	return counter.Seq, nil
}
