package client

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"gitlab.com/wenill/auth-api/internal/conf"
	pbIdentity "gitlab.com/wenill/protobuf-go/pb/identity/identity"
)

type IdentityClient struct {
	client pbIdentity.IdentityServiceClient
	log    *log.Helper
}

func NewIdentityClient(cf *conf.Clients, logger log.Logger) (*IdentityClient, func(), error) {
	logHelper := log.NewHelper(log.With(logger, "client", "identity"))

	identityConf, ok := cf.Connections["identity"]
	if !ok || identityConf.GetGrpc() == nil {
		logHelper.Info("identity client not configured, GetUser will be unavailable")
		return &IdentityClient{log: logHelper}, func() {}, nil
	}

	conn, err := grpc.DialInsecure(
		context.Background(),
		grpc.WithEndpoint(identityConf.GetGrpc().Address),
		grpc.WithMiddleware(
			recovery.Recovery(),
		),
	)
	if err != nil {
		return nil, nil, err
	}

	client := pbIdentity.NewIdentityServiceClient(conn)
	return &IdentityClient{
		client: client,
		log:    logHelper,
	}, func() { conn.Close() }, nil
}

func (c *IdentityClient) GetUser(ctx context.Context, userID string) (map[string]string, error) {
	if c.client == nil {
		c.log.Warn("identity client not configured, returning empty data")
		return make(map[string]string), nil
	}

	resp, err := c.client.GetUser(ctx, &pbIdentity.GetUserRequest{Id: userID})
	if err != nil {
		c.log.WithContext(ctx).Warnw("failed to get user from identity", "user_id", userID, "error", err)
		return make(map[string]string), nil // Non-fatal, return empty data
	}

	return resp.GetData(), nil
}
