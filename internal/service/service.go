package service

import (
	"github.com/google/wire"
	oauthpb "gitlab.com/wenill/protobuf-go/pb/auth/oauth"
)

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(
	NewHealthService,
	NewAccountService,
	NewOauthService,
	wire.Bind(new(oauthpb.OauthServer), new(*OauthService)),
	NewServiceTokenService,
)
