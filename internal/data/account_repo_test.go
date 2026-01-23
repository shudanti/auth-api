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
)

func TestAccountRepo_Create_Integration(t *testing.T) {
	tc := SetupPostgres(t, "auth_db_test_create")
	dataObj := NewTestData(tc.Client)

	// NewAccountRepo requires conf, but we can pass nil.
	repo := NewAccountRepo(dataObj, log.NewStdLogger(io.Discard), nil)

	t.Run("should create account", func(t *testing.T) {
		ctx := context.Background()
		acc := &model.Account{
			Username: "testuser",
			Email:    "test@example.com",
			Status:   1,
			Kind:     1,
		}

		result, err := repo.Save(ctx, acc)

		require.NoError(t, err)
		assert.NotEmpty(t, result.ID)
		assert.Equal(t, "testuser", result.Username)
	})

	// Test Uniqueness
	t.Run("should fail on duplicate username", func(t *testing.T) {
		ctx := context.Background()
		acc := &model.Account{
			Username: "testuser", // Same as above
			Email:    "other@example.com",
			Status:   1,
			Kind:     1,
		}
		_, err := repo.Save(ctx, acc)
		require.Error(t, err)
	})
}

func TestAccountRepo_FindByUsername_Integration(t *testing.T) {
	tc := SetupPostgres(t, "auth_db_test_find")
	dataObj := NewTestData(tc.Client)
	repo := NewAccountRepo(dataObj, log.NewStdLogger(io.Discard), nil)
	ctx := context.Background()

	// Setup
	accEntity := &entity.Account{
		Username: "findme",
		Email:    "findme@example.com",
		Status:   1,
		Kind:     1,
	}
	// Use embedded Create directly
	id, err := repo.Repository.CreateReturningID(ctx, accEntity)
	require.NoError(t, err)
	require.NotEmpty(t, id)

	t.Run("should find account by username", func(t *testing.T) {
		result, err := repo.FindByUsername(ctx, "findme")
		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "findme", result.Username)
		assert.Equal(t, id, result.ID)
	})

	t.Run("should return error if not found", func(t *testing.T) {
		_, err := repo.FindByUsername(ctx, "ghost")
		require.Error(t, err)
	})
}

func TestAccountRepo_Update_Integration(t *testing.T) {
	tc := SetupPostgres(t, "auth_db_test_update")
	dataObj := NewTestData(tc.Client)
	repo := NewAccountRepo(dataObj, log.NewStdLogger(io.Discard), nil)
	ctx := context.Background()

	// Setup
	accEntity := &entity.Account{
		Username: "updateme",
		Status:   1,
		Kind:     1,
	}
	id, err := repo.Repository.CreateReturningID(ctx, accEntity)
	require.NoError(t, err)

	t.Run("should update account status", func(t *testing.T) {
		newStatus := int32(2)
		patch := &model.AccountPatch{
			Id:     id,
			Status: &newStatus,
		}

		err := repo.Update(ctx, patch)
		require.NoError(t, err)

		// Verify
		updated, err := repo.FindById(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, int32(2), updated.Status)
	})
}

func TestAccountRepo_ListAll_Integration(t *testing.T) {
	tc := SetupPostgres(t, "auth_db_test_list")
	dataObj := NewTestData(tc.Client)
	repo := NewAccountRepo(dataObj, log.NewStdLogger(io.Discard), nil)
	ctx := context.Background()

	// Setup
	acc1 := &entity.Account{Username: "user1", Email: "u1@e.c", Status: 1, Kind: 1}
	acc2 := &entity.Account{Username: "user2", Email: "u2@e.c", Status: 1, Kind: 1}

	_, err := repo.Repository.CreateReturningID(ctx, acc1)
	require.NoError(t, err)
	_, err = repo.Repository.CreateReturningID(ctx, acc2)
	require.NoError(t, err)

	t.Run("should list accounts", func(t *testing.T) {
		filter := &model.AccountFilter{}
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
