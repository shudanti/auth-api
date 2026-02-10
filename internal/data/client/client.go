package client

import (
	"github.com/google/wire"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewBaseAuthService,
	NewServiceTokenClient,
	NewIdentityClient,
	NewSystemInfo,
	NewTracer,
)
