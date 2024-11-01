package data

import (
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hlog"
	"gitlab.com/wenill/go-helper/htrace"
	"gitlab.com/wenill/go-helper/util/ufunc"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	glogger "gorm.io/gorm/logger"
	"gorm.io/plugin/opentelemetry/tracing"
)

// Data .
type Data struct {
	dbMain *gorm.DB
	log    hlog.ILogHelper
}

// NewData .
func NewData(c *conf.Data, cf *conf.Config, l log.Logger) (*Data, func(), error) {
	log := log.NewHelper(l)
	cmdCf := c.GetDatabases()["command_db"]
	if cmdCf == nil {
		return nil, nil, apierr.NewInternalServer("db config not found", "1000")
	}

	dbMain, err := gorm.Open(postgres.Open(cmdCf.GetSource()), &gorm.Config{
		Logger:                                   glogger.Default.LogMode(glogger.Info),
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, nil, err
	}

	if err = dbMain.Use(tracing.NewPlugin(
		tracing.WithTracerProvider(htrace.InitTracer(cf.Tracer)),
		tracing.WithoutMetrics(),
	)); err != nil {
		panic(err)
	}

	// auto migration
	dbMain.AutoMigrate(&entity.Account{})

	return &Data{
		dbMain: dbMain,
		log:    log,
	}, ufunc.NewEmptyFunc(), nil
}
