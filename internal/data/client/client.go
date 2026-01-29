package client

import (
	"github.com/google/wire"
	"gitlab.com/wenill/auth-api/internal/biz"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewBaseAuthService,
	NewIdentityClient,
	wire.Bind(new(biz.IIdentityClient), new(*IdentityClient)),
	NewSystemInfo,
	NewTracer,
)
