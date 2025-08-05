package data

import (
	"github.com/google/wire"
	"gitlab.com/wenill/auth-api/internal/biz"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(
	NewData,
	NewCounterRepo,
	NewMessageClient,
	NewAccountRepo,
	wire.Bind(new(biz.IAccountRepo), new(*AccountRepo)),
)

var _ biz.IAccountRepo = (*AccountRepo)(nil)
