package service

import (
	"context"
	"encoding/base64"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/oauth"
	"google.golang.org/protobuf/types/known/emptypb"
)

type ServiceTokenService struct {
	pb.UnimplementedOauthServer
	uc  IServiceTokenUsecase
	log *log.Helper
	ca  *conf.Config
}

func NewServiceTokenService(uc IServiceTokenUsecase, logger log.Logger, ca *conf.Config) *ServiceTokenService {
	return &ServiceTokenService{uc: uc, log: log.NewHelper(logger), ca: ca}
}

func (s *ServiceTokenService) GetAccessToken(ctx context.Context, req *pb.GetAccessTokenRequest) (*pb.GetAccessTokenReply, error) {
	return s.uc.GetAccessToken(ctx, req)
}

func (s *ServiceTokenService) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenReply, error) {
	return s.uc.RefreshToken(ctx, req)
}

func (s *ServiceTokenService) GetPublicKey(ctx context.Context, _ *emptypb.Empty) (*pb.GetPublicKeyReply, error) {
	return &pb.GetPublicKeyReply{
		Data: &pb.GetPublicKeyReply_Data{
			PublicKey: s.ca.GetAuth().GetPublicKey(),
			Version:   s.ca.GetAuth().GetVersion(),
		},
	}, nil
}

func (s *ServiceTokenService) GenerateNewAuthKeyPair(ctx context.Context, _ *emptypb.Empty) (*pb.GenerateNewAuthKeyPairReply, error) {
	publicKey, privateKey, err := s.uc.GenerateNewAuthKeyPair(ctx)
	if err != nil {
		return nil, err
	}

	return &pb.GenerateNewAuthKeyPairReply{
		Data: &pb.GenerateNewAuthKeyPairReply_Data{
			PublicKey:  base64.StdEncoding.EncodeToString(publicKey),
			PrivateKey: base64.StdEncoding.EncodeToString(privateKey),
			Version:    time.Now().Unix(),
		},
	}, nil
}

func (s *ServiceTokenService) SwitchContext(ctx context.Context, req *pb.SwitchContextRequest) (*pb.SwitchContextReply, error) {
	return s.uc.SwitchContext(ctx, req)
}
