package biz

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/hsql"
)

// AccountRepoMock is a mock of IAccountRepo
type AccountRepoMock struct {
	mock.Mock
}

func (m *AccountRepoMock) Save(ctx context.Context, acc *model.Account) (*model.Account, error) {
	args := m.Called(ctx, acc)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Account), args.Error(1)
}

func (m *AccountRepoMock) Update(ctx context.Context, patch *model.AccountPatch) error {
	args := m.Called(ctx, patch)
	return args.Error(0)
}

func (m *AccountRepoMock) FindByUsername(ctx context.Context, username string) (*model.Account, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Account), args.Error(1)
}

func (m *AccountRepoMock) FindByEmail(ctx context.Context, email string) (*model.Account, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Account), args.Error(1)
}

func (m *AccountRepoMock) FindByPhone(ctx context.Context, phone string) (*model.Account, error) {
	args := m.Called(ctx, phone)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Account), args.Error(1)
}

func (m *AccountRepoMock) Count(ctx context.Context, filter *model.AccountFilter) (int64, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).(int64), args.Error(1)
}

func (m *AccountRepoMock) CheckIfExistsByUniqueKey(ctx context.Context, username, email, phone string, kind int32) (bool, error) {
	args := m.Called(ctx, username, email, phone, kind)
	return args.Bool(0), args.Error(1)
}

func (m *AccountRepoMock) ListAll(ctx context.Context, filter *model.AccountFilter, paging hsql.IPaging) ([]*model.Account, error) {
	args := m.Called(ctx, filter, paging)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.Account), args.Error(1)
}

func (m *AccountRepoMock) UsernameExists(ctx context.Context, username string) (bool, error) {
	args := m.Called(ctx, username)
	return args.Bool(0), args.Error(1)
}

func (m *AccountRepoMock) FindById(ctx context.Context, id string) (*model.Account, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Account), args.Error(1)
}

// AccountProducerMock is a mock of IAccountProducer
type AccountProducerMock struct {
	mock.Mock
}

func (m *AccountProducerMock) PublishAccountCreated(ctx context.Context, acc *model.Account) error {
	args := m.Called(ctx, acc)
	return args.Error(0)
}

// IdentityClientMock is a mock of IIdentityClient
type IdentityClientMock struct {
	mock.Mock
}

func (m *IdentityClientMock) GetUser(ctx context.Context, userID string) (map[string]string, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]string), args.Error(1)
}

func (m *IdentityClientMock) InspectMembership(ctx context.Context, userID, merchantID string, locationID *string) (*model.InspectMembershipResult, error) {
	args := m.Called(ctx, userID, merchantID, locationID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.InspectMembershipResult), args.Error(1)
}

// RefreshTokenRepoMock
type RefreshTokenRepoMock struct {
	mock.Mock
}

func (m *RefreshTokenRepoMock) FindByID(ctx context.Context, id string) (*model.RefreshToken, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.RefreshToken), args.Error(1)
}

func (m *RefreshTokenRepoMock) FindByUserIDAndMerchantID(ctx context.Context, userID, merchantID string) ([]*model.RefreshToken, error) {
	args := m.Called(ctx, userID, merchantID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*model.RefreshToken), args.Error(1)
}

func (m *RefreshTokenRepoMock) UpdateData(ctx context.Context, id string, data map[string]interface{}) error {
	args := m.Called(ctx, id, data)
	return args.Error(0)
}

func (m *RefreshTokenRepoMock) Save(ctx context.Context, token *model.RefreshToken) error {
	args := m.Called(ctx, token)
	return args.Error(0)
}

// SessionRepoMock
type SessionRepoMock struct {
	mock.Mock
}

func (m *SessionRepoMock) Save(ctx context.Context, userID string, userKind int32, data *SessionData, expiration time.Duration) error {
	args := m.Called(ctx, userID, userKind, data, expiration)
	return args.Error(0)
}

func (m *SessionRepoMock) Get(ctx context.Context, userID string, userKind int32) (*SessionData, error) {
	args := m.Called(ctx, userID, userKind)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*SessionData), args.Error(1)
}

func (m *SessionRepoMock) SetDirty(ctx context.Context, userID string, userKind int32) error {
	args := m.Called(ctx, userID, userKind)
	return args.Error(0)
}

func (m *SessionRepoMock) Delete(ctx context.Context, userID string, userKind int32) error {
	args := m.Called(ctx, userID, userKind)
	return args.Error(0)
}
