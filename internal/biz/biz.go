package biz

import (
	"github.com/google/wire"
	"gitlab.com/wenill/auth-api/internal/biz/account"
	"gitlab.com/wenill/auth-api/internal/biz/health"
	"gitlab.com/wenill/auth-api/internal/consume"
	"gitlab.com/wenill/auth-api/internal/service"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	health.NewHealthUsecase,
	wire.Bind(new(service.IHealthUsecase), new(*health.HealthUsecase)),
	wire.Bind(new(consume.IHealthConsume), new(*health.HealthUsecase)),
	account.NewAccountUsecase,
	wire.Bind(new(service.IAccountUsecase), new(*account.AccountUsecase)),
	account.NewOauthUsecase,
	wire.Bind(new(service.IOAuthUsecase), new(*account.OAuthUsecase)),
	wire.Bind(new(account.ILoginUC), new(*account.AccountUsecase)),
)
