package data

import (
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hdb"
	"gitlab.com/wenill/go-helper/hlog"
	"go.mongodb.org/mongo-driver/mongo"
)

type IData interface {
	Main() *mongo.Database
	Slave() *mongo.Database
}

var _ IData = (*Data)(nil)

// Data .
type Data struct {
	main  *mongo.Database
	slave *mongo.Database
	log   hlog.ILogHelper
}

func (d Data) Main() *mongo.Database {
	return d.main
}

func (d Data) Slave() *mongo.Database {
	return d.slave
}

// NewData .
func NewData(c *conf.Data, cf *conf.Config, l log.Logger) (*Data, func(), error) {
	cmdCf := c.GetDatabases()["main"]
	slaveCf := c.GetDatabases()["slave"]
	if cmdCf == nil || slaveCf == nil {
		return nil, nil, apierr.NewInternalServer("mongodb config not found", "1000")
	}

	configs := map[string]hdb.IDatabaseConfig{
		"main": &hdb.Config{
			ConnCf: cmdCf,
			Tracer: cf.Tracer,
		},
		"slave": &hdb.Config{
			ConnCf: slaveCf,
			Tracer: cf.Tracer,
		},
	}

	clients, closeFn, err := hdb.NewMongoDBClients(configs)
	if err != nil {
		panic(err)
	}

	return &Data{
		main:  clients["main"].Database(cmdCf.GetDatabase()),
		slave: clients["slave"].Database(slaveCf.GetDatabase()),
		log:   log.NewHelper(l),
	}, closeFn, nil
}
