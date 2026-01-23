//go:build integration

package data

import (
	"context"
	"io"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"gitlab.com/wenill/go-helper/hsql"
)

// PostgresTestContainer holds Postgres container and connection info.
type PostgresTestContainer struct {
	Container testcontainers.Container
	URI       string
	Client    *hsql.Client
}

// SetupPostgres starts a Postgres container and returns connection details.
func SetupPostgres(t *testing.T, dbName string) *PostgresTestContainer {
	t.Helper()
	ctx := context.Background()

	pgContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase(dbName),
		postgres.WithUsername("user"),
		postgres.WithPassword("password"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(5*time.Second)),
	)
	require.NoError(t, err, "Failed to start Postgres container")

	connStr, err := pgContainer.ConnectionString(ctx, "sslmode=disable")
	require.NoError(t, err, "Failed to get Postgres connection string")

	// Create hsql Client
	// Use hsql.DriverPostgres (which is "postgres")
	// Ensure a driver named "postgres" is available (lib/pq or pgx registered as such)
	// If using pgx stdlib, it registers as "pgx".
	// We might need to force connection string to use pgx or register pgx as postgres.
	// For now, let's assume hsql compatible driver is present or we use what's available.

	// Create hsql.Config
	cfg := &hsql.Config{
		ConnCf: &hsql.ConnectionConfig{
			Driver:   hsql.DriverPostgres,
			Source:   connStr,
			Database: dbName,
			LogLevel: 1, // info
		},
	}

	logger := NewTestLogger()
	client, cleanup, err := hsql.NewClient(cfg, logger)
	require.NoError(t, err, "Failed to create hsql client")

	// Run Migrations
	absPath, err := filepath.Abs("migrations")
	require.NoError(t, err)

	// Open separate connection for goose using pgx
	db, err := goose.OpenDBWithDriver("pgx", connStr)
	require.NoError(t, err)

	err = goose.Up(db, absPath)
	require.NoError(t, err, "Failed to run migrations")
	db.Close()

	tc := &PostgresTestContainer{
		Container: pgContainer,
		URI:       connStr,
		Client:    client,
	}

	t.Cleanup(func() {
		cleanup() // Close hsql client
		pgContainer.Terminate(context.Background())
	})

	return tc
}

// NewTestLogger creates a silent logger for testing.
func NewTestLogger() *log.Helper {
	return log.NewHelper(log.NewStdLogger(io.Discard))
}

func NewTestData(client *hsql.Client) *Data {
	return &Data{
		main: client,
		log:  NewTestLogger(),
	}
}
