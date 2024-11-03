package data

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hlog"
	"gitlab.com/wenill/go-helper/htrace"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.opentelemetry.io/contrib/instrumentation/go.mongodb.org/mongo-driver/mongo/otelmongo"
)

type MongoData struct {
	queryDb *mongo.Database
	log     hlog.ILogHelper
}

func NewMongoData(c *conf.Data, cf *conf.Config, l log.Logger) (*MongoData, func(), error) {
	cmdCf := c.GetDatabases()["mongodb"]
	if cmdCf == nil {
		return nil, nil, apierr.NewInternalServer("mongodb config not found", "1000")
	}
	queryDbUri := cmdCf.GetSource()
	queryDbClient, err := mongo.Connect(context.Background(), options.Client().
		ApplyURI(queryDbUri).
		SetMonitor(otelmongo.NewMonitor(otelmongo.WithTracerProvider(htrace.InitTracer(cf.Tracer)))),
	)
	if err != nil {
		panic(err)
	}

	closeFunc := func() {
		if err := queryDbClient.Disconnect(context.Background()); err != nil {
			panic(err)
		}
	}

	return &MongoData{
		queryDb: queryDbClient.Database(cmdCf.GetDatabase()),
		log:     log.NewHelper(l),
	}, closeFunc, nil
}
