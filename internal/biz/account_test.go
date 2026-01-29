package biz

import (
	"context"
	"io"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/account"
	"gitlab.com/wenill/protobuf-go/pb/enumsc"
)

func TestAccountUsecase_CreateAccount(t *testing.T) {
	repo := new(AccountRepoMock)
	producer := new(AccountProducerMock)
	logger := log.NewStdLogger(io.Discard)
	cf := &conf.Config{}

	repo.On("Count", mock.Anything, mock.AnythingOfType("*model.AccountFilter")).Return(int64(1), nil)
	uc := NewAccountUsecase(repo, producer, logger, cf)

	t.Run("should create account successfully", func(t *testing.T) {
		req := &pb.CreateAccountRequest{
			Username: "testuser",
			Email:    "test@example.com",
			Password: "password",
			Kind:     enumsc.UserKind_USER,
		}

		ctx := context.Background()
		expectedAcc := &model.Account{
			ID:       "123",
			Username: "testuser",
		}

		repo.On("CheckIfExistsByUniqueKey", ctx, "testuser", "test@example.com", "", int32(enumsc.UserKind_USER)).Return(false, nil)
		repo.On("Save", ctx, mock.AnythingOfType("*model.Account")).Return(expectedAcc, nil)
		producer.On("PublishAccountCreated", ctx, expectedAcc).Return(nil)

		res, err := uc.CreateAccount(ctx, req)

		assert.NoError(t, err)
		assert.Equal(t, "123", res.Data.Id)
		repo.AssertExpectations(t)
		producer.AssertExpectations(t)
	})
}

func TestAccountUsecase_GetAccount(t *testing.T) {
	repo := new(AccountRepoMock)
	producer := new(AccountProducerMock)
	logger := log.NewStdLogger(io.Discard)
	cf := &conf.Config{}

	repo.On("Count", mock.Anything, mock.AnythingOfType("*model.AccountFilter")).Return(int64(1), nil)
	uc := NewAccountUsecase(repo, producer, logger, cf)

	t.Run("should get account successfully", func(t *testing.T) {
		ctx := context.Background()
		id := "123"
		expectedAcc := &model.Account{
			ID:       id,
			Username: "testuser",
		}

		repo.On("FindById", ctx, id).Return(expectedAcc, nil)

		res, err := uc.GetAccount(ctx, id)

		assert.NoError(t, err)
		assert.Equal(t, expectedAcc, res)
		repo.AssertExpectations(t)
	})
}
