package data

import (
	"embed"

	"github.com/go-kratos/kratos/v2/log"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/redis/go-redis/v9"

	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hcache"
	"gitlab.com/wenill/go-helper/hsql"
)

//go:embed migrations
var migrations embed.FS

type IData interface {
	Main() *hsql.Client
	Redis() *redis.Client
}

var _ IData = (*Data)(nil)

// Data .
type Data struct {
	main  *hsql.Client
	redis *redis.Client
	log   *log.Helper
}

func (d Data) Main() *hsql.Client {
	return d.main
}

func (d Data) Redis() *redis.Client {
	return d.redis
}

// NewData .
func NewData(c *conf.Data, cf *conf.Config, l log.Logger) (*Data, func(), error) {
	logHelper := log.NewHelper(l)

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

	client, dbCleanup, err := hsql.NewClient(config, logHelper)
	if err != nil {
		return nil, nil, err
	}

	// Initialize Redis (optional, nil if not configured)
	var rdb *redis.Client
	var redisCleanup func()
	if c.GetCache() != nil && c.GetCache().GetAddr() != "" {
		cacheCf := c.GetCache()
		redisCfg := &hcache.Config{
			Addr:     cacheCf.GetAddr(),
			Password: cacheCf.GetPassword(),
			DB:       int(cacheCf.GetDb()),
			PoolSize: int(cacheCf.GetPoolSize()),
		}
		if cacheCf.GetReadTimeout() != nil {
			redisCfg.ReadTimeout = cacheCf.GetReadTimeout().AsDuration()
		}
		if cacheCf.GetWriteTimeout() != nil {
			redisCfg.WriteTimeout = cacheCf.GetWriteTimeout().AsDuration()
		}
		rdb, redisCleanup, err = hcache.NewRedisClient(redisCfg, l)
		if err != nil {
			logHelper.Warnf("failed to connect to redis, session limiting disabled: %v", err)
			rdb = nil
			redisCleanup = func() {}
		}
	} else {
		redisCleanup = func() {}
	}

	cleanup := func() {
		dbCleanup()
		redisCleanup()
	}

	return &Data{
		main:  client,
		redis: rdb,
		log:   logHelper,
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
