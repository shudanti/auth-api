package data

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/go-helper/hdb"
	"gitlab.com/wenill/go-helper/hlog"
	"go.mongodb.org/mongo-driver/mongo"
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

func (r *CounterRepo) getNewId(ctx context.Context, key string) (int64, error) {
	filter := map[string]interface{}{"_id": key}
	update := map[string]interface{}{"seq": 1}
	_, err := hdb.FindOneAndUpdate(ctx, r.log, r.mainCollection(), filter, update)
	if err != nil {
		return 0, err
	}
	return 0, nil
}
