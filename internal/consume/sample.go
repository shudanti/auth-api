package consume

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/go-helper/hlog"
	"gitlab.com/wenill/go-helper/hmbroker"
	"gitlab.com/wenill/go-helper/hmiddleware"
)

type IHealthConsume interface {
	MessageCheckPong(ctx context.Context, msg hmbroker.IConsumerMsg) error
}

type SampleConsumes struct {
	Consumers []hmbroker.IConsumer
	msgClient hmbroker.IMessageClient
	uc        IHealthConsume
	log       hlog.ILogHelper
	cf        *conf.Config
}

func NewSampleConsumes(
	msgClient hmbroker.IMessageClient,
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
	sc := &hmbroker.StreamConfig{
		Name:      "WENILL-AUTH-API",
		Retention: hmbroker.InterestPolicy,
		Subjects:  []string{"wenill-auth-api.>"},
	}

	cc := &hmbroker.ConsumerConfig{
		Durable:       "wenill-auth-api-consumer",
		FilterSubject: "wenill-auth-api.ping>",
		MaxDeliver:    3,
	}

	cons := hmbroker.NewConsumer(
		s.msgClient, sc, cc,
		s.uc.MessageCheckPong,
		hmiddleware.DefaultConsMiddlewares(hmiddleware.ConsumerRedeliveryOn(s.log))...,
	)
	return cons
}
