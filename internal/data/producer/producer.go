package producer

import (
	"github.com/google/wire"
	"gitlab.com/wenill/auth-api/internal/biz"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewAccountProduce,
	wire.Bind(new(biz.IAccountProducer), new(*AccountProduce)),
)
