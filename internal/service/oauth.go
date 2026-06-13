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

type OauthService struct {
	pb.UnimplementedOauthServer

	uc  IOAuthUsecase
	log *log.Helper
	ca  *conf.Config
}

func NewOauthService(uc IOAuthUsecase, logger log.Logger, ca *conf.Config) *OauthService {
	return &OauthService{uc: uc, log: log.NewHelper(logger), ca: ca}
}

func (s *OauthService) GetAccessToken(ctx context.Context, req *pb.GetAccessTokenRequest) (*pb.GetAccessTokenReply, error) {
	ret, err := s.uc.GetAccessToken(ctx, req)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

func (s *OauthService) GoogleLogin(ctx context.Context, req *pb.GoogleLoginRequest) (*pb.GetAccessTokenReply, error) {
	return s.uc.GoogleLogin(ctx, req)
}

func (s *OauthService) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenReply, error) {
	ret, err := s.uc.RefreshToken(ctx, req)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

func (s *OauthService) GetPublicKey(ctx context.Context, _ *emptypb.Empty) (*pb.GetPublicKeyReply, error) {
	return &pb.GetPublicKeyReply{
		Data: &pb.GetPublicKeyReply_Data{
			PublicKey: s.ca.GetAuth().GetPublicKey(),
			Version:   s.ca.GetAuth().GetVersion(),
		},
	}, nil
}

func (s *OauthService) GenerateNewAuthKeyPair(ctx context.Context, _ *emptypb.Empty) (*pb.GenerateNewAuthKeyPairReply, error) {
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

func (s *OauthService) SwitchContext(ctx context.Context, req *pb.SwitchContextRequest) (*pb.SwitchContextReply, error) {
	return s.uc.SwitchContext(ctx, req)
}
