package data

import (
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hsql"
)

type IData interface {
	Main() *hsql.Client
}

var _ IData = (*Data)(nil)

// Data .
type Data struct {
	main *hsql.Client
	log  *log.Helper
}

func (d Data) Main() *hsql.Client {
	return d.main
}

// NewData .
func NewData(c *conf.Data, cf *conf.Config, l log.Logger) (*Data, func(), error) {
	mainCf := c.GetDatabases()["main"]
	if mainCf == nil {
		return nil, nil, apierr.NewInternalServer("database config not found", "E3003")
	}

	config := &hsql.Config{
		ConnCf: &hsql.ConnectionConfig{
			Driver:        hsql.DriverType(mainCf.GetDriver()),
			Source:        mainCf.GetSource(),
			ReplicaSource: mainCf.GetReplicaSource(),
			Database:      mainCf.GetDatabase(),
			LogLevel:      mainCf.GetLogLevel(),
		},
		Tracer: cf.Tracer,
	}

	client, cleanup, err := hsql.NewClient(config, log.NewHelper(l))
	if err != nil {
		return nil, nil, err
	}

	return &Data{
		main: client,
		log:  log.NewHelper(l),
	}, cleanup, nil
}
