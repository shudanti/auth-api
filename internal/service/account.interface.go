package service

import (
	"context"
	"crypto/ed25519"
	"gitlab.com/wenill/auth-api/internal/dto"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/account"
	pb2 "gitlab.com/wenill/protobuf-go/pb/auth/oauth"
)

type IAccountUsecase interface {
	CreateAccount(ctx context.Context, req *pb.CreateAccountRequest) (*pb.CreateAccountReply, error)
	Login(ctx context.Context, g *dto.Account) (*dto.Account, error)
	GetAccount(ctx context.Context, id string) (*dto.Account, error)
	Write(ctx context.Context, g *dto.Account) (*dto.Account, error)
}

type IOAuthUsecase interface {
	GetAccessToken(ctx context.Context, req *pb2.GetAccessTokenRequest) (*pb2.GetAccessTokenReply, error)
	RefreshToken(ctx context.Context, req *pb2.RefreshTokenRequest) (*pb2.RefreshTokenReply, error)
	GenerateNewAuthKeyPair(_ context.Context) (ed25519.PublicKey, ed25519.PrivateKey, error)
}
