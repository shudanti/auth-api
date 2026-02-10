package client

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/hclient"
	"gitlab.com/wenill/go-helper/hoauth"
	pbIdentity "gitlab.com/wenill/protobuf-go/pb/identity/identity"
	"go.opentelemetry.io/otel/trace"
)

type IdentityClient struct {
	client pbIdentity.IdentityServiceClient
	log    *log.Helper
}

func NewIdentityClient(cf *conf.Clients, logger log.Logger, tp trace.TracerProvider, authSvc hoauth.IOauthService) (*IdentityClient, func(), error) {
	logHelper := log.NewHelper(log.With(logger, "client", "identity"))

	identityConf, ok := cf.Connections["identity_api"]
	if !ok || identityConf.GetGrpc() == nil {
		logHelper.Info("identity client not configured, GetUser will be unavailable")
		return &IdentityClient{log: logHelper}, func() {}, nil
	}

	addr := identityConf.GetGrpc().GetAddress()
	opts := []hclient.Option{
		hclient.WithAddress(addr),
		hclient.WithTracer(tp),
		hclient.WithMiddleware(authSvc.RefreshTokenHandler()),
	}

	if identityConf.GetGrpc().GetTimeout() != nil {
		opts = append(opts, hclient.WithTimeout(identityConf.GetGrpc().GetTimeout().AsDuration()))
	}

	if hclient.IsInternalConnection(addr) {
		opts = append(opts, hclient.WithInsecure())
	} else {
		opts = append(opts, hclient.WithTLS(""))
	}

	client, cleanup, err := hclient.NewClient(context.Background(), pbIdentity.NewIdentityServiceClient, opts...)
	if err != nil {
		return nil, nil, err
	}

	return &IdentityClient{
		client: client,
		log:    logHelper,
	}, cleanup, nil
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

	if resp.GetData() != nil {
		return resp.GetData().GetData(), nil
	}
	return make(map[string]string), nil
}

func (c *IdentityClient) InspectMembership(ctx context.Context, userID, merchantID string, locationID *string) (*model.InspectMembershipResult, error) {
	if c.client == nil {
		c.log.Warn("identity client not configured, cannot inspect membership")
		return nil, nil
	}

	req := &pbIdentity.InspectMembershipRequest{
		UserId:     userID,
		MerchantId: merchantID,
	}
	if locationID != nil {
		req.LocationId = locationID
	}

	resp, err := c.client.InspectMembership(ctx, req)
	if err != nil {
		c.log.WithContext(ctx).Warnw("failed to inspect membership", "user_id", userID, "merchant_id", merchantID, "error", err)
		return nil, err
	}

	data := resp.GetData()
	if data == nil {
		return nil, nil
	}

	result := &model.InspectMembershipResult{
		Valid:      data.GetValid(),
		MerchantID: merchantID,
	}
	if locationID != nil {
		result.LocationID = *locationID
	}
	if data.GetMembership() != nil {
		result.Role = data.GetMembership().GetRole().String()
	}

	return result, nil
}
