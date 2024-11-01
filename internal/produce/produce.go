package produce

import (
	"github.com/google/wire"
	"gitlab.com/wenill/auth-api/internal/biz/health"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewSampleProduce,
	wire.Bind(new(health.IHealthProducer), new(*SampleProduce)),
)
