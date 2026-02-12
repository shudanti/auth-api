package consumer

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"gitlab.com/wenill/auth-api/internal/data"
	"gitlab.com/wenill/go-helper/hmbroker"
	pb "gitlab.com/wenill/protobuf-go/pb/identity/event"
)

func TestIdentityEventConsumer_HandleMembershipChanged(t *testing.T) {
	logger := log.GetLogger()

	// SessionRepo with nil Redis client (SetDirty will be a no-op / return nil)
	sessionRepo := data.NewSessionRepo(nil, logger)

	consumer := &IdentityEventConsumer{
		log:         log.NewHelper(logger),
		sessionRepo: sessionRepo,
	}

	ctx := context.Background()
	event := &pb.MembershipChanged{
		UserId:     "u1",
		MerchantId: "m1",
	}

	msg := &hmbroker.TypedMessage[*pb.MembershipChanged]{
		Payload: event,
		Subject: "test",
	}

	// With nil Redis client, SetDirty returns nil (nil-safe)
	err := consumer.HandleMembershipChanged(ctx, msg)

	assert.NoError(t, err)
}
