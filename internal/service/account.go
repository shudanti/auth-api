package service

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/go-helper/hclaims"
	"gitlab.com/wenill/go-helper/util/utime"
	"gitlab.com/wenill/go-helper/util/uvar"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/account"
)

type AccountService struct {
	pb.UnimplementedAccountServer

	uc  IAccountUsecase
	log *log.Helper
	ca  *conf.Config
}

func NewAccountService(uc IAccountUsecase, logger log.Logger, ca *conf.Config) *AccountService {
	return &AccountService{uc: uc, log: log.NewHelper(logger), ca: ca}
}

func (s *AccountService) CreateAccount(ctx context.Context, req *pb.CreateAccountRequest) (*pb.CreateAccountReply, error) {
	ret, err := s.uc.CreateAccount(ctx, req)
	if err != nil {
		return nil, err
	}

	return ret, nil
}
func (s *AccountService) UpdateAccount(ctx context.Context, req *pb.UpdateAccountRequest) (*pb.UpdateAccountReply, error) {
	return &pb.UpdateAccountReply{}, nil
}
func (s *AccountService) DeleteAccount(ctx context.Context, req *pb.DeleteAccountRequest) (*pb.DeleteAccountReply, error) {
	return &pb.DeleteAccountReply{}, nil
}

func (s *AccountService) GetAccount(ctx context.Context, req *pb.GetAccountRequest) (*pb.GetAccountReply, error) {
	//_, err := nlclaims.GetRequireClaims(ctx)
	//
	//if err != nil {
	//	return nil, err
	//}
	s.uc.GetAccount(ctx, req.Id)
	account, err := s.uc.GetAccount(ctx, req.Id)

	if err != nil {
		return nil, err
	}

	return &pb.GetAccountReply{
		Data: &pb.GetAccountReply_Data{
			Username:  account.Username,
			Name:      account.Name,
			Email:     uvar.Value(account.Email),
			Kind:      int32(account.Kind),
			CreatedAt: utime.TimeToTimeStamp(account.CreatedAt),
		},
	}, nil
}

func (s *AccountService) ListAccount(ctx context.Context, req *pb.ListAccountRequest) (*pb.ListAccountReply, error) {
	return &pb.ListAccountReply{}, nil
}

func (s *AccountService) AccountMe(ctx context.Context, req *pb.AccountMeRequest) (*pb.AccountMeReply, error) {
	claims, err := hclaims.GetRequireClaims(ctx)
	if err != nil {
		return nil, err
	}
	account, err := s.uc.GetAccount(ctx, claims.GetUserID())
	if err != nil {
		return nil, err
	}
	account, err = s.uc.Write(ctx, &entity.Account{
		ID:        0,
		Username:  uuid.New().String(),
		Password:  uuid.New().String(),
		Name:      account.Name,
		Email:     account.Email,
		Kind:      account.Kind,
		CreatedAt: account.CreatedAt,
	})
	if err != nil {
		return nil, err
	}

	return &pb.AccountMeReply{
		Data: &pb.AccountMeReply_Data{
			Username:  account.Username,
			Name:      account.Name,
			Email:     uvar.Value(account.Email),
			Kind:      int32(account.Kind),
			CreatedAt: utime.TimeToTimeStamp(account.CreatedAt),
		},
	}, nil
}
