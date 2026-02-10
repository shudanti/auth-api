package consumer

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gitlab.com/wenill/go-helper/hmbroker"
	enumsc "gitlab.com/wenill/protobuf-go/pb/enumsc"
	pb "gitlab.com/wenill/protobuf-go/pb/identity/event"
)

type MockOAuthTokenService struct {
	mock.Mock
}

func (m *MockOAuthTokenService) UpdateRefreshTokenData(ctx context.Context, userID, merchantID string, data map[string]interface{}) error {
	args := m.Called(ctx, userID, merchantID, data)
	return args.Error(0)
}

func TestIdentityEventConsumer_HandleMembershipChanged(t *testing.T) {
	mockService := new(MockOAuthTokenService)
	logger := log.GetLogger() // Or mock logger

	// Create consumer with nil MessageClient as we test handler logic directly
	// NewIdentityEventConsumer requires MessageClient but struct doesn't strictly need it for calling HandleMembershipChanged directly if unrelated
	// But NewIdentityEventConsumer uses it.
	// We can manually construct to avoid dependencies.
	consumer := &IdentityEventConsumer{
		log: log.NewHelper(logger),
		uc:  mockService,
	}

	ctx := context.Background()
	event := &pb.MembershipChanged{
		UserId:     "u1",
		MerchantId: "m1",
		Role:       enumsc.Role_ROLE_MERCHANT_OWNER,
	}

	msg := &hmbroker.TypedMessage[*pb.MembershipChanged]{
		Payload: event,
		Subject: "test",
	}

	mockService.On("UpdateRefreshTokenData", ctx, "u1", "m1", map[string]interface{}{"rol": enumsc.Role_ROLE_MERCHANT_OWNER}).Return(nil)

	err := consumer.HandleMembershipChanged(ctx, msg)

	assert.NoError(t, err)
	mockService.AssertExpectations(t)
}
