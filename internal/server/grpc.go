package server

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/service"
	"gitlab.com/wenill/go-helper/hoauth"
	"gitlab.com/wenill/go-helper/htrace"
	"gitlab.com/wenill/protobuf-go/pb/auth/account"
	"gitlab.com/wenill/protobuf-go/pb/auth/oauth"
	"gitlab.com/wenill/protobuf-go/pb/health"
)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(c *conf.Server,
	healthSrv *service.HealthService,
	cnf *conf.Config,
	accountSvc *service.AccountService,
	oauthSvc *service.OauthService,
	oauthService hoauth.IOauthService,
	logger log.Logger) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			metadata.Server(),
			htrace.Server(htrace.InitTracer(cnf.Tracer)),
			validate.Validator(),
			oauthService.ValidateOAuthHandler(),
		),
	}
	if c.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Grpc.Network))
	}
	if c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}
	srv := grpc.NewServer(opts...)
	health.RegisterHealthServer(srv, healthSrv)
	account.RegisterAccountServer(srv, accountSvc)
	oauth.RegisterOauthServer(srv, oauthSvc)
	return srv
}
