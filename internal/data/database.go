package data

import (
	"embed"

	"github.com/go-kratos/kratos/v2/log"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hsql"
)

//go:embed migrations
var migrations embed.FS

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
		return nil, nil, apierr.NewInternalServer("database config not found", "A1005")
	}

	// Run migrations
	if err := runMigrations(mainCf.GetSource(), l); err != nil {
		return nil, nil, err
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

func runMigrations(connString string, l log.Logger) error {
	log := log.NewHelper(l)
	log.Info("running migrations")

	goose.SetBaseFS(migrations)

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	// Use goose.OpenDBWithDriver("pgx", connString) assuming "pgx" is registered by importing stdlib.
	db, err := goose.OpenDBWithDriver("pgx", connString)
	if err != nil {
		return err
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Errorf("failed to close migration db connection: %v", err)
		}
	}()

	if err := goose.Up(db, "migrations"); err != nil {
		return err
	}

	log.Info("migrations completed")
	return nil
}
