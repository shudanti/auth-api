package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hclaims"
	"gitlab.com/wenill/go-helper/util/utime"
	"gitlab.com/wenill/go-helper/util/uvar"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/account"
	"gitlab.com/wenill/protobuf-go/pb/enumsc"
	"google.golang.org/protobuf/types/known/emptypb"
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
	if err := validateCreateAccountRequest(req); err != nil {
		return nil, err
	}

	ret, err := s.uc.CreateAccount(ctx, req)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

func (s *AccountService) CreateMemberAccount(ctx context.Context, req *pb.CreateMemberAccountRequest) (*pb.CreateAccountReply, error) {
	claims, err := hclaims.GetRequireClaims(ctx)
	if err != nil {
		return nil, err
	}

	if err := validateCreateMemberAccountRequest(req, claims); err != nil {
		return nil, err
	}

	ret, err := s.uc.CreateMemberAccount(ctx, req)
	if err != nil {
		return nil, err
	}

	return ret, nil
}

func (s *AccountService) UpdateAccount(ctx context.Context, req *pb.UpdateAccountRequest) (*emptypb.Empty, error) {
	_, err := hclaims.GetRequireClaims(ctx)
	if err != nil {
		return nil, err
	}

	err = s.uc.Update(ctx, &model.AccountPatch{
		Id:       req.Id,
		Name:     req.Name,
		Username: req.Username,
		Email:    req.Email,
		Phone:    req.Phone,
		Plan:     (*int32)(req.Plan),
		Status:   (*int32)(req.Status),
	})
	if err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *AccountService) DeleteAccount(ctx context.Context, req *pb.DeleteAccountRequest) (*pb.DeleteAccountReply, error) {
	return &pb.DeleteAccountReply{}, nil
}

func (s *AccountService) GetAccount(ctx context.Context, req *pb.GetAccountRequest) (*pb.GetAccountReply, error) {
	_, err := hclaims.GetRequireClaims(ctx)
	if err != nil {
		return nil, err
	}

	account, err := s.uc.GetAccount(ctx, req.Id)
	if err != nil {
		return nil, err
	}

	return &pb.GetAccountReply{
		Data: &pb.GetAccountReply_Data{
			Id:        account.ID,
			Username:  account.Username,
			Name:      account.Name,
			Email:     account.Email,
			Phone:     account.Phone,
			Plan:      enumsc.Plan(account.Plan),
			Kind:      enumsc.UserKind(account.Kind),
			Status:    enumsc.AccountStatus(account.Status),
			CreatedAt: utime.TimeToTimeStamp(account.CreatedAt),
			UpdatedAt: utime.TimeToTimeStamp(account.UpdatedAt),
			DeletedAt: utime.TimePtrToTimeStamp(account.DeletedAt),
		},
	}, nil
}

func (s *AccountService) ListAccount(ctx context.Context, req *pb.ListAccountRequest) (*pb.ListAccountReply, error) {
	_, err := hclaims.GetRequireClaims(ctx)
	if err != nil {
		return nil, err
	}

	filter := &model.AccountFilter{
		Ids:       req.Ids,
		Name:      req.Name,
		Username:  req.Username,
		Usernames: req.Usernames,
		Email:     req.Email,
		Phone:     req.Phone,
		Kind:      (*int32)(req.Kind),
		Plan:      (*int32)(req.Plan),
		Status:    (*int32)(req.Status),
		FromTime:  utime.TimeStampToTimePtr(req.FromTime),
		ToTime:    utime.TimeStampToTimePtr(req.ToTime),
	}

	count, err := s.uc.Count(ctx, filter)
	if err != nil {
		return nil, err
	}

	list, err := s.uc.GetList(ctx, filter, req.P)
	if err != nil {
		return nil, err
	}

	return &pb.ListAccountReply{
		Data: &pb.ListAccountReply_Data{
			Items: uvar.ConvertList(list, s.toAccountPb),
			Total: count,
		},
	}, nil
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

	return &pb.AccountMeReply{
		Data: &pb.AccountMeReply_Data{
			Id:        account.ID,
			Username:  account.Username,
			Name:      account.Name,
			Email:     account.Email,
			Kind:      enumsc.UserKind(account.Kind),
			CreatedAt: utime.TimeToTimeStamp(account.CreatedAt),
		},
	}, nil
}

func (s *AccountService) toAccountPb(dto *model.Account) *pb.ListAccountReply_Item {
	return &pb.ListAccountReply_Item{
		Id:        dto.ID,
		Username:  dto.Username,
		Name:      dto.Name,
		Email:     dto.Email,
		Phone:     dto.Phone,
		Kind:      enumsc.UserKind(dto.Kind),
		Plan:      enumsc.Plan(dto.Plan),
		Status:    enumsc.AccountStatus(dto.Status),
		CreatedAt: utime.TimeToTimeStamp(dto.CreatedAt),
	}
}

func validateCreateMemberAccountRequest(req *pb.CreateMemberAccountRequest, claim hclaims.IClaims) error {
	if req == nil {
		return apierr.NewInternalServer("request cannot be nil", "A1000") // herror:ignore
	}
	if req.Password == "" {
		return apierr.NewBadRequest("password is required", "A1002") // herror:ignore
	}
	if req.Name == "" {
		return apierr.NewBadRequest("name is required", "A1002") // herror:ignore
	}
	if req.Email == "" && req.Phone == "" && req.Username == "" {
		return apierr.NewBadRequest("email or phone or username is required", "A1002") // herror:ignore
	}

	if req.Kind == enumsc.UserKind_ADMIN && claim.GetKind() != int32(enumsc.UserKind_ADMIN) {
		return apierr.NewForbidden("only admin can create admin", "A1003")
	}

	return nil
}

func validateCreateAccountRequest(req *pb.CreateAccountRequest) error {
	if req == nil {
		return apierr.NewInternalServer("request cannot be nil", "A1000") // herror:ignore
	}

	switch req.Kind {
	case enumsc.UserKind_ADMIN:
		if req.Username == "" {
			return apierr.NewBadRequest("username is required", "A1002") // herror:ignore
		}
	case enumsc.UserKind_GUEST:
		if req.Username == "" {
			return apierr.NewBadRequest("username is required", "A1002") // herror:ignore
		}
	case enumsc.UserKind_USER, enumsc.UserKind_PARTNER:
		if req.Email == "" && req.Phone == "" {
			return apierr.NewBadRequest("email or phone is required", "A1002") // herror:ignore
		}
	}

	return nil
}
