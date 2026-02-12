package consumer

import (
	"github.com/google/wire"
	"gitlab.com/wenill/auth-api/internal/biz/health"
	"gitlab.com/wenill/auth-api/internal/data"
)

// ProviderSet is consumer providers.
var ProviderSet = wire.NewSet(
	NewSampleConsumes,
	ProvideHealthConsume,
	NewIdentityEventConsumer,
	ProvideSessionDirtySetter,
)

func ProvideHealthConsume(uc *health.HealthUsecase) IHealthConsume {
	return uc
}

func ProvideSessionDirtySetter(repo *data.SessionRepo) ISessionDirtySetter {
	return repo
}
