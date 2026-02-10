package biz

import (
	"github.com/google/wire"
	"gitlab.com/wenill/auth-api/internal/biz/health"
	"gitlab.com/wenill/auth-api/internal/server/consumer"
	"gitlab.com/wenill/auth-api/internal/service"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	health.NewHealthUsecase,
	wire.Bind(new(service.IHealthUsecase), new(*health.HealthUsecase)),
	wire.Bind(new(consumer.IHealthConsume), new(*health.HealthUsecase)),
	NewAccountUsecase,
	wire.Bind(new(service.IAccountUsecase), new(*AccountUsecase)),
	NewOauthUsecase,
	wire.Bind(new(service.IOAuthUsecase), new(*OAuthUsecase)),
	wire.Bind(new(consumer.IOAuthTokenService), new(*OAuthUsecase)),
	NewServiceTokenUsecase,
	wire.Bind(new(service.IServiceTokenUsecase), new(*ServiceTokenUsecase)),
)

var _ service.IAccountUsecase = (*AccountUsecase)(nil)
