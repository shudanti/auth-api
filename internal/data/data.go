package data

import (
	"github.com/google/wire"
	"gitlab.com/wenill/auth-api/internal/biz"
	"gitlab.com/wenill/auth-api/internal/data/client"
	"gitlab.com/wenill/auth-api/internal/data/producer"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	NewCounterRepo,
	NewMessageClient,
	NewAccountRepo,
	wire.Bind(new(biz.IAccountRepo), new(*AccountRepo)),
	client.ProviderSet,
	producer.ProviderSet,
)

var _ biz.IAccountRepo = (*AccountRepo)(nil)
