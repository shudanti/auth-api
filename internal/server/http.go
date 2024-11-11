package server

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/metadata"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/validate"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/gorilla/handlers"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/service"
	"gitlab.com/wenill/go-helper/hoauth"
	"gitlab.com/wenill/go-helper/htrace"
	"gitlab.com/wenill/protobuf-go/pb/auth/account"
	"gitlab.com/wenill/protobuf-go/pb/auth/oauth"
	"gitlab.com/wenill/protobuf-go/pb/health"
	bhttp "net/http"
)

// NewHTTPServer new an HTTP server.
func NewHTTPServer(c *conf.Server,
	healthSrv *service.HealthService,
	cnf *conf.Config,
	accountSv *service.AccountService,
	oauthSv *service.OauthService,
	oauthService hoauth.IOauthService,
	logger log.Logger,
) *http.Server {
	var opts = []http.ServerOption{
		http.Middleware(
			recovery.Recovery(),
			metadata.Server(),
			htrace.Server(htrace.InitTracer(cnf.Tracer)),
			validate.Validator(),
			oauthService.ValidateOAuthHandler(),
		),
		http.Filter(handlers.CORS(
			handlers.AllowedHeaders([]string{"Content-Type", "Authorization", "X-Requested-With"}),
			handlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "HEAD", "OPTIONS", "PATCH"}),
			handlers.AllowedOrigins([]string{"*"}),
		)),
	}
	if c.Http.Network != "" {
		opts = append(opts, http.Network(c.Http.Network))
	}
	if c.Http.Addr != "" {
		opts = append(opts, http.Address(c.Http.Addr))
	}
	if c.Http.Timeout != nil {
		opts = append(opts, http.Timeout(c.Http.Timeout.AsDuration()))
	}

	srv := http.NewServer(opts...)

	if cnf.Env.AppEnv == "local" || cnf.Env.AppEnv == "dev" {
		fs := bhttp.FileServer(bhttp.Dir("./swagger/"))
		srv.HandlePrefix("/d/swagger/", bhttp.StripPrefix("/d/swagger/", fs))
	}

	account.RegisterAccountHTTPServer(srv, accountSv)
	oauth.RegisterOauthHTTPServer(srv, oauthSv)
	health.RegisterHealthHTTPServer(srv, healthSrv)
	return srv
}
