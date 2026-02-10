package client

import (
	"github.com/google/wire"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewBaseAuthService,
	NewIdentityClient,
	NewSystemInfo,
	NewTracer,
)
