package client

import (
	"context"
	"fmt"

	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/service"
	"gitlab.com/wenill/go-helper/hoauth"
	"gitlab.com/wenill/go-helper/hsystem"
	"gitlab.com/wenill/go-helper/htrace"
	oauthpb "gitlab.com/wenill/protobuf-go/pb/auth/oauth"
	"go.opentelemetry.io/otel/trace"
)

func NewBaseAuthService(logger log.Logger, cf *conf.Config, oauthService oauthpb.OauthServer) (hoauth.IOauthService, func(), error) {
	baseAuthService, closeFn, err := hoauth.NewOauthService(
		logger,
		cf.Auth.ClientId,
		cf.Auth.ClientSecret,
		oauthService,
	)
	if err != nil {
		return nil, nil, err
	}

	ctx := context.TODO()
	err = baseAuthService.GetNewPublicKey(ctx)
	if err != nil {
		return nil, closeFn, err
	}
	_, err = baseAuthService.GetNewAccessToken(ctx)
	if err != nil {
		fmt.Println("Base account auth-api not found!")
	}

	return baseAuthService, closeFn, nil
}

func NewSystemInfo(service hoauth.IOauthService) (hsystem.ISystemInfo, error) {
	if service.GetAccessToken() == "" {
		return nil, nil
	}
	sysInfo, err := hsystem.NewSystemAccount(service.GetAccessToken(), service.GetPublicKey())
	return sysInfo, err
}

func NewTracer(cf *conf.Config) trace.TracerProvider {
	return htrace.InitTracer(cf.Tracer)
}

type ServiceTokenAuthService hoauth.IOauthService

func NewServiceTokenClient(logger log.Logger, cf *conf.Config, serviceTokenService *service.ServiceTokenService) (ServiceTokenAuthService, func(), error) {
	// We use the same NewOauthService helper but with our specific service token implementation
	baseAuthService, closeFn, err := hoauth.NewOauthService(
		logger,
		cf.Auth.ClientId,
		cf.Auth.ClientSecret,
		serviceTokenService,
	)
	if err != nil {
		return nil, nil, err
	}

	ctx := context.TODO()
	err = baseAuthService.GetNewPublicKey(ctx)
	if err != nil {
		return nil, closeFn, err
	}
	_, err = baseAuthService.GetNewAccessToken(ctx)
	if err != nil {
		fmt.Println("Service token auth-api not functional!")
	}

	return baseAuthService, closeFn, nil
}
