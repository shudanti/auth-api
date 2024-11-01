package server

import (
	"gitlab.com/wenill/auth-api/internal/consume"
	"gitlab.com/wenill/go-helper/hmbroker"
)

func NewConsumerServer(
	sampleConsume *consume.SampleConsumes,
) *hmbroker.Server {
	svr := hmbroker.NewService()
	//svr.AddConsumes(sampleConsume.Consumers)
	return svr
}
