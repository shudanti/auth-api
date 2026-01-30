package server

import (
	"gitlab.com/wenill/auth-api/internal/server/consumer"
	"gitlab.com/wenill/go-helper/hmbroker"
)

func NewConsumerServer(
	sampleConsume *consumer.SampleConsumes,
	identityEventConsumer *consumer.IdentityEventConsumer,
) *hmbroker.Server {
	svr := hmbroker.NewService()
	//svr.AddConsumes(sampleConsume.Consumers)
	svr.AddConsumes(identityEventConsumer.Consumers())
	return svr
}
