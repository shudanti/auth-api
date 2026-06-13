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
	NewMessageClient,
	// Repositories
	NewAccountRepo,
	wire.Bind(new(biz.IAccountRepo), new(*AccountRepo)),
	NewAccountIdentityRepo,
	wire.Bind(new(biz.IAccountIdentityRepo), new(*AccountIdentityRepo)),
	NewSessionRepo,
	wire.Bind(new(biz.ISessionRepo), new(*SessionRepo)),
	client.ProviderSet,
	wire.Bind(new(biz.IIdentityClient), new(*client.IdentityClient)),
	producer.ProviderSet,
)

var _ biz.IAccountRepo = (*AccountRepo)(nil)
var _ biz.IAccountIdentityRepo = (*AccountIdentityRepo)(nil)
