package consumer

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/nats-io/nats.go/jetstream"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/go-helper/hmbroker"
	"gitlab.com/wenill/go-helper/hmiddleware"
	pb "gitlab.com/wenill/protobuf-go/pb/health"
)

type IHealthConsume interface {
	MessageCheckPong(ctx context.Context, msg *hmbroker.TypedMessage[*pb.HealthCheckMessage]) error
}

type SampleConsumes struct {
	Consumers []hmbroker.IConsumer
	msgClient *hmbroker.MessageClient
	uc        IHealthConsume
	log       *log.Helper
	cf        *conf.Config
}

func NewSampleConsumes(
	msgClient *hmbroker.MessageClient,
	uc IHealthConsume,
	logger log.Logger,
) *SampleConsumes {
	ret := &SampleConsumes{
		msgClient: msgClient,
		uc:        uc,
		log:       log.NewHelper(log.With(logger, "consume", "auth")),
	}
	ret.Consumers = []hmbroker.IConsumer{
		ret.NewPongConsume(),
	}

	return ret
}

func (s *SampleConsumes) NewPongConsume() hmbroker.IConsumer {
	sc := jetstream.StreamConfig{
		Name:      "WENILL-AUTH-API",
		Retention: jetstream.InterestPolicy,
		Subjects:  []string{"wenill-auth-api.>"},
	}

	cc := jetstream.ConsumerConfig{
		Durable:       "wenill-auth-api-consumer",
		FilterSubject: "wenill-auth-api.ping>",
		MaxDeliver:    3,
	}

	cons := hmbroker.NewConsumer(
		s.msgClient, sc, cc,
		hmbroker.WrapTypedHandler(func(ctx context.Context, msg *hmbroker.TypedMessage[*pb.HealthCheckMessage]) error {
			return s.uc.MessageCheckPong(ctx, msg)
		}),
		hmiddleware.DefaultConsMiddlewares(hmiddleware.ConsumerRedeliveryOn(s.log))...,
	)
	return cons
}
