package consumer

import (
	"context"
	"strconv"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/nats-io/nats.go/jetstream"
	"gitlab.com/wenill/go-helper/hmbroker"
	"gitlab.com/wenill/go-helper/hmiddleware"
	pb "gitlab.com/wenill/protobuf-go/pb/identity/event"
)

// ISessionDirtySetter is a local interface to abstract session operations
type ISessionDirtySetter interface {
	SetDirty(ctx context.Context, userID string, userKind int32) error
}

type IdentityEventConsumer struct {
	log         *log.Helper
	consumers   []hmbroker.IConsumer
	sessionRepo ISessionDirtySetter
	msgClient   *hmbroker.MessageClient
}

func NewIdentityEventConsumer(
	messageClient *hmbroker.MessageClient,
	logger log.Logger,
	sessionRepo ISessionDirtySetter,
) *IdentityEventConsumer {
	logHelper := log.NewHelper(log.With(logger, "consumer", "identity_event"))

	s := &IdentityEventConsumer{
		log:         logHelper,
		sessionRepo: sessionRepo,
		msgClient:   messageClient,
	}

	// Stream Config
	sc := jetstream.StreamConfig{
		Name: "WENILL-IDENTITY-API",
		// We are consuming from Identity API stream
		Subjects: []string{"wenill-identity-api.>"},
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

	// Set dirty flag in Redis for all user kinds (we don't know which kind the user session is using)
	for _, kind := range []int32{1, 2} { // 1=USER, 2=ADMIN
		if err := s.sessionRepo.SetDirty(ctx, event.UserId, kind); err != nil {
			s.log.Warnf("failed to set session dirty for user %s kind %s: %v", event.UserId, strconv.Itoa(int(kind)), err)
		}
	}

	return nil
}
