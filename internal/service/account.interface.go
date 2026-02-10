package service

import (
	"context"
	"crypto/ed25519"

	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/hsql"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/account"
	pb2 "gitlab.com/wenill/protobuf-go/pb/auth/oauth"
)

type IAccountUsecase interface {
	CreateAccount(ctx context.Context, req *pb.CreateAccountRequest) (*pb.CreateAccountReply, error)
	CreateMemberAccount(ctx context.Context, req *pb.CreateMemberAccountRequest) (*pb.CreateAccountReply, error)
	GetAccount(ctx context.Context, id string) (*model.Account, error)
	Write(ctx context.Context, g *model.Account) (*model.Account, error)
	Count(ctx context.Context, filter *model.AccountFilter) (int64, error)
	GetList(ctx context.Context, filter *model.AccountFilter, page hsql.IPaging) ([]*model.Account, error)
	Update(ctx context.Context, patch *model.AccountPatch) error
}

type IOAuthUsecase interface {
	GetAccessToken(ctx context.Context, req *pb2.GetAccessTokenRequest) (*pb2.GetAccessTokenReply, error)
	RefreshToken(ctx context.Context, req *pb2.RefreshTokenRequest) (*pb2.RefreshTokenReply, error)
	SwitchContext(ctx context.Context, req *pb2.SwitchContextRequest) (*pb2.SwitchContextReply, error)
	GenerateNewAuthKeyPair(_ context.Context) (ed25519.PublicKey, ed25519.PrivateKey, error)
	UpdateRefreshTokenData(ctx context.Context, userID, merchantID string, data map[string]interface{}) error
}

type IServiceTokenUsecase interface {
	GetAccessToken(ctx context.Context, req *pb2.GetAccessTokenRequest) (*pb2.GetAccessTokenReply, error)
	RefreshToken(ctx context.Context, req *pb2.RefreshTokenRequest) (*pb2.RefreshTokenReply, error)
	SwitchContext(ctx context.Context, req *pb2.SwitchContextRequest) (*pb2.SwitchContextReply, error)
	GenerateNewAuthKeyPair(_ context.Context) (ed25519.PublicKey, ed25519.PrivateKey, error)
}
