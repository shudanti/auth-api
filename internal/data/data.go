package data

import (
	"github.com/google/wire"
	"gitlab.com/wenill/auth-api/internal/biz/account"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	NewMessageClient,
	NewMongoData,
	NewAccountMongoRepo,
	NewAccountRepo,
	wire.Bind(new(account.IAccountRepo), new(*AccountMongoRepo)),
)
