package server

import (
	"github.com/google/wire"
	"gitlab.com/wenill/auth-api/internal/server/consumer"
)

// ProviderSet is server providers.
var ProviderSet = wire.NewSet(NewGRPCServer, NewHTTPServer, NewConsumerServer, consumer.ProviderSet)
