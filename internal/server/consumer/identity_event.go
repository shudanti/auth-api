package consumer

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/nats-io/nats.go/jetstream"
	"gitlab.com/wenill/go-helper/hmbroker"
	"gitlab.com/wenill/go-helper/hmiddleware"
	pb "gitlab.com/wenill/protobuf-go/pb/identity/event"
)

// Interface to avoid import cycle with biz
type IOAuthTokenService interface {
	UpdateRefreshTokenData(ctx context.Context, userID, merchantID string, data map[string]interface{}) error
}

type IdentityEventConsumer struct {
	log       *log.Helper
	consumers []hmbroker.IConsumer
	uc        IOAuthTokenService
	msgClient *hmbroker.MessageClient
}

func NewIdentityEventConsumer(
	messageClient *hmbroker.MessageClient,
	logger log.Logger,
	uc IOAuthTokenService, // Injected via wire (needs bind in biz)
) *IdentityEventConsumer {
	logHelper := log.NewHelper(log.With(logger, "consumer", "identity_event"))

	s := &IdentityEventConsumer{
		log:       logHelper,
		uc:        uc,
		msgClient: messageClient,
	}

	// Stream Config
	sc := jetstream.StreamConfig{
		Name: "WENILL-IDENTITY-API",
		// We are consuming from Identity API stream
		Subjects: []string{"wenill-identity-api.>"},
		// We don't create the stream if it's owned by identity-api, but NewConsumer ensures it exists?
		// Usually consumer definitions include stream config to ensure it exists or match.
	}

	// Consumer Config
	cc := jetstream.ConsumerConfig{
		Durable:       "WENILL_AUTH_API_IDENTITY_MEMBERSHIP_CHANGED",
		FilterSubject: "wenill-identity-api.membership-changed.>",
		AckPolicy:     jetstream.AckExplicitPolicy,
	}

	// Handler
	handler := hmbroker.WrapTypedHandler(func(ctx context.Context, msg *hmbroker.TypedMessage[*pb.MembershipChanged]) error {
		return s.HandleMembershipChanged(ctx, msg)
	})

	c1 := hmbroker.NewConsumer(
		messageClient,
		sc,
		cc,
		handler,
		hmiddleware.DefaultConsMiddlewares(hmiddleware.ConsumerRedeliveryOn(logHelper))...,
	)

	s.consumers = []hmbroker.IConsumer{c1}
	return s
}

func (s *IdentityEventConsumer) Consumers() []hmbroker.IConsumer {
	return s.consumers
}

func (s *IdentityEventConsumer) HandleMembershipChanged(ctx context.Context, msg *hmbroker.TypedMessage[*pb.MembershipChanged]) error {
	event := msg.Payload
	s.log.Infof("received membership changed event for user %s, merchant %s, role %s", event.UserId, event.MerchantId, event.Role)

	data := map[string]interface{}{
		"rol": event.Role,
	}

	err := s.uc.UpdateRefreshTokenData(ctx, event.UserId, event.MerchantId, data)
	if err != nil {
		s.log.Errorf("failed to update refresh token data: %v", err)
		return err
	}

	return nil
}
