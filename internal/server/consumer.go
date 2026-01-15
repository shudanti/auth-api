package server

import (
	"gitlab.com/wenill/auth-api/internal/server/consumer"
	"gitlab.com/wenill/go-helper/hmbroker"
)

func NewConsumerServer(
	sampleConsume *consumer.SampleConsumes,
) *hmbroker.Server {
	svr := hmbroker.NewService()
	//svr.AddConsumes(sampleConsume.Consumers)
	return svr
}
