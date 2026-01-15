package data

import (
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/go-helper/hmbroker"
)

func NewMessageClient(c *conf.Data) (*hmbroker.MessageClient, func(), error) {
	return hmbroker.NewMessageClient(c.MessageBroker.Source)
}
