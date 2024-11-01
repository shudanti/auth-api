//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
	"gitlab.com/wenill/auth-api/internal/biz"
	"gitlab.com/wenill/auth-api/internal/client"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/consume"
	"gitlab.com/wenill/auth-api/internal/data"
	"gitlab.com/wenill/auth-api/internal/produce"
	"gitlab.com/wenill/auth-api/internal/server"
	"gitlab.com/wenill/auth-api/internal/service"
)

// wireApp init kratos application.
func wireApp(*conf.Server, *conf.Data, *conf.Config, *conf.Clients, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, consume.ProviderSet, data.ProviderSet, client.ProviderSet, biz.ProviderSet, produce.ProviderSet, service.ProviderSet, newApp))
}
