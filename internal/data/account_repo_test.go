//go:build integration

package data

import (
	"context"
	"io"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/hdb"
)

func TestAccountRepo_Create_Integration(t *testing.T) {
	tc := SetupMongoDB(t, "auth_db_test_create")
	logger := NewTestLogger()
	testData := NewTestData(tc.Database)

	// Create required dependencies
	coll := tc.Database.Collection(entity.AccountCollectionName)
	wrapperRepo := hdb.NewMongoRepository[entity.Account](coll, logger)

	// Use real CounterRepo with TestData
	// Note: We need to access private fields of Data to make NewCounterRepo work?
	// Actually NewCounterRepo takes *Data. But Data struct has private fields.
	// We are in the same package 'data', so we can construct Data with private fields.
	dataObj := &Data{
		main:  tc.Database,
		slave: tc.Database,
		log:   logger,
	}
	counterRepo := NewCounterRepo(dataObj, log.NewStdLogger(io.Discard))

	// Ensure counters collection exists or is empty
	// The real logic uses FindOneAndUpdate with upsert, so it should be fine.

	// CounterRepo returns *CounterRepo, but AccountRepo expects CounterRepo struct (by value)
	// 'counterRepo CounterRepo' in AccountRepo struct definition.
	// So we dereference it.

	repo := &AccountRepo{
		MongoRepository: wrapperRepo,
		data:            testData,
		log:             logger,
		counterRepo:     *counterRepo,
	}

	t.Run("should create account", func(t *testing.T) {
		ctx := context.Background()
		acc := &model.Account{
			Username: "testuser",
			Email:    "test@example.com",
			Status:   1,
		}

		result, err := repo.Save(ctx, acc)

		require.NoError(t, err)
		assert.NotEmpty(t, result.ID)
		assert.Equal(t, "testuser", result.Username)
	})
}

func TestAccountRepo_FindByUsername_Integration(t *testing.T) {
	tc := SetupMongoDB(t, "auth_db_test_find")
	logger := NewTestLogger()
	testData := NewTestData(tc.Database)
	coll := tc.Database.Collection(entity.AccountCollectionName)
	wrapperRepo := hdb.NewMongoRepository[entity.Account](coll, logger)

	dataObj := &Data{
		main:  tc.Database,
		slave: tc.Database,
		log:   logger,
	}
	counterRepo := NewCounterRepo(dataObj, log.NewStdLogger(io.Discard))

	repo := &AccountRepo{
		MongoRepository: wrapperRepo,
		data:            testData,
		log:             logger,
		counterRepo:     *counterRepo,
	}
	ctx := context.Background()

	// Setup: Create an account
	accEntity := &entity.Account{
		Username: "findme",
		Email:    "findme@example.com",
		Status:   1,
	}
	_, err := wrapperRepo.Create(ctx, accEntity)
	require.NoError(t, err)

	t.Run("should find account by username", func(t *testing.T) {
		result, err := repo.FindByUsername(ctx, "findme")
		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "findme", result.Username)
	})

	t.Run("should return error if not found", func(t *testing.T) {
		_, err := repo.FindByUsername(ctx, "ghost")
		require.Error(t, err)
	})
}

func TestAccountRepo_Update_Integration(t *testing.T) {
	tc := SetupMongoDB(t, "auth_db_test_update")
	logger := NewTestLogger()
	testData := NewTestData(tc.Database)
	coll := tc.Database.Collection(entity.AccountCollectionName)
	wrapperRepo := hdb.NewMongoRepository[entity.Account](coll, logger)

	dataObj := &Data{
		main:  tc.Database,
		slave: tc.Database,
		log:   logger,
	}
	counterRepo := NewCounterRepo(dataObj, log.NewStdLogger(io.Discard))

	repo := &AccountRepo{
		MongoRepository: wrapperRepo,
		data:            testData,
		log:             logger,
		counterRepo:     *counterRepo,
	}
	ctx := context.Background()

	// Setup
	accEntity := &entity.Account{
		Username: "updateme",
		Status:   1,
	}
	oid, err := wrapperRepo.Create(ctx, accEntity)
	require.NoError(t, err)
	idStr := oid.Hex()

	t.Run("should update account status", func(t *testing.T) {
		newStatus := int32(2)
		patch := &model.AccountPatch{
			Id:     idStr,
			Status: &newStatus,
		}

		err := repo.Update(ctx, patch)
		require.NoError(t, err)

		// Verify
		updated, err := repo.FindById(ctx, idStr)
		require.NoError(t, err)
		assert.Equal(t, int32(2), updated.Status)
	})
}

func TestAccountRepo_ListAll_Integration(t *testing.T) {
	tc := SetupMongoDB(t, "auth_db_test_list")
	logger := NewTestLogger()
	testData := NewTestData(tc.Database)
	coll := tc.Database.Collection(entity.AccountCollectionName)
	wrapperRepo := hdb.NewMongoRepository[entity.Account](coll, logger)

	dataObj := &Data{
		main:  tc.Database,
		slave: tc.Database,
		log:   logger,
	}
	counterRepo := NewCounterRepo(dataObj, log.NewStdLogger(io.Discard))

	repo := &AccountRepo{
		MongoRepository: wrapperRepo,
		data:            testData,
		log:             logger,
		counterRepo:     *counterRepo,
	}
	ctx := context.Background()

	// Setup
	acc1 := &entity.Account{Username: "user1", Email: "u1@e.c", Status: 1}
	acc2 := &entity.Account{Username: "user2", Email: "u2@e.c", Status: 1}
	_, err := wrapperRepo.CreateMany(ctx, []entity.Account{*acc1, *acc2})
	require.NoError(t, err)

	t.Run("should list accounts", func(t *testing.T) {
		filter := &model.AccountFilter{}
		// Mock paging
		paging := &mockPaging{limit: 10, page: 1}

		results, err := repo.ListAll(ctx, filter, paging)
		require.NoError(t, err)
		assert.True(t, len(results) >= 2)
	})
}

type mockPaging struct {
	limit int32
	page  int32
}

func (p *mockPaging) GetLimit() int32          { return p.limit }
func (p *mockPaging) GetPage() int32           { return p.page }
func (p *mockPaging) GetSortBy() string        { return "" }
func (p *mockPaging) GetSortDirection() string { return "" }
