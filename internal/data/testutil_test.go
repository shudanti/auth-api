//go:build integration

package data

import (
	"context"
	"io"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// MongoDBTestContainer holds MongoDB container and connection info.
type MongoDBTestContainer struct {
	Container testcontainers.Container
	URI       string
	Client    *mongo.Client
	Database  *mongo.Database
}

// SetupMongoDB starts a MongoDB container and returns connection details.
// The cleanup function is automatically registered with t.Cleanup.
func SetupMongoDB(t *testing.T, dbName string) *MongoDBTestContainer {
	t.Helper()
	ctx := context.Background()

	mongoContainer, err := mongodb.Run(ctx, "mongo:7")
	require.NoError(t, err, "Failed to start MongoDB container")

	uri, err := mongoContainer.ConnectionString(ctx)
	require.NoError(t, err, "Failed to get MongoDB connection string")

	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	require.NoError(t, err, "Failed to connect to MongoDB")

	err = client.Ping(ctx, nil)
	require.NoError(t, err, "Failed to ping MongoDB")

	tc := &MongoDBTestContainer{
		Container: mongoContainer,
		URI:       uri,
		Client:    client,
		Database:  client.Database(dbName),
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = client.Disconnect(ctx)
		_ = mongoContainer.Terminate(ctx)
	})

	return tc
}

// NewTestLogger creates a silent logger for testing.
func NewTestLogger() *log.Helper {
	return log.NewHelper(log.NewStdLogger(io.Discard))
}

type TestData struct {
	db *mongo.Database
}

func NewTestData(db *mongo.Database) *TestData {
	return &TestData{db: db}
}

func (d *TestData) Main() *mongo.Database {
	return d.db
}

func (d *TestData) Slave() *mongo.Database {
	return d.db
}
