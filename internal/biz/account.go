package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/hdb"
	"gitlab.com/wenill/go-helper/hlog"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/account"
	"gitlab.com/wenill/protobuf-go/pb/enumsc"
)

type IAccountProducer interface {
	PublishAccountCreated(ctx context.Context, in *model.Account) error
}

type IAccountRepo interface {
	Save(context.Context, *model.Account) (*model.Account, error)
	Update(context.Context, *model.AccountPatch) error
	FindByUsername(context.Context, string) (*model.Account, error)
	FindByEmail(context.Context, string) (*model.Account, error)
	FindByPhone(context.Context, string) (*model.Account, error)
	Count(context.Context, *model.AccountFilter) (int64, error)
	CountOr(context.Context, *model.AccountFilter) (int64, error)
	ListAll(context.Context, *model.AccountFilter, hdb.IPaging) ([]*model.Account, error)
	UsernameExists(context.Context, string) (bool, error)
	FindById(context.Context, string) (*model.Account, error)
}

type AccountUsecase struct {
	repo     IAccountRepo
	producer IAccountProducer
	log      hlog.ILogHelper
	cf       *conf.Config
}

func NewAccountUsecase(
	repo IAccountRepo,
	producer IAccountProducer,
	logger log.Logger,
	cf *conf.Config,
) *AccountUsecase {
	return &AccountUsecase{
		repo:     repo,
		producer: producer,
		log:      log.NewHelper(log.With(logger, "biz", "account")),
		cf:       cf,
	}
}

func (uc *AccountUsecase) CreateAccount(ctx context.Context, req *pb.CreateAccountRequest) (*pb.CreateAccountReply, error) {
	name := req.Username
	if name == "" {
		if req.Email != "" {
			name = req.Email
		} else {
			name = req.Phone
		}
	}

	return uc.saveAndPublishAccount(ctx, &model.Account{
		Name:     name,
		Username: req.Username,
		Email:    req.Email,
		Phone:    req.Phone,
		Password: req.Password,
		Kind:     int32(req.GetKind()),
		Scopes:   uc.getScopes(req.GetKind()),
		Plan:     int32(enumsc.Plan_FREE),
		Status:   int32(enumsc.AccountStatus_ENABLE),
	})
}

func (uc *AccountUsecase) CreateMemberAccount(ctx context.Context, req *pb.CreateMemberAccountRequest) (*pb.CreateAccountReply, error) {
	return uc.saveAndPublishAccount(ctx, &model.Account{
		Name:     req.Name,
		Phone:    req.Phone,
		Email:    req.Email,
		Username: req.Username,
		Password: req.Password,
		Scopes:   uc.getScopes(req.GetKind()),
		Kind:     int32(req.GetKind()),
		Plan:     int32(req.GetPlan()),
		Status:   int32(req.GetStatus()),
	})
}

func (uc *AccountUsecase) getScopes(kind enumsc.UserKind) []string {
	var scopes []string
	switch kind {
	case enumsc.UserKind_ADMIN:
		scopes = append(scopes, "admin")
	case enumsc.UserKind_USER:
		scopes = append(scopes, "user")
	case enumsc.UserKind_SERVICE:
		scopes = append(scopes, "service")
	case enumsc.UserKind_STORE:
		scopes = append(scopes, "store", "user")
	default:
		scopes = []string{"user"}
	}
	return scopes
}

func (uc *AccountUsecase) saveAndPublishAccount(ctx context.Context, acc *model.Account) (*pb.CreateAccountReply, error) {
	acc, err := uc.Create(ctx, acc)
	if err != nil {
		return nil, err
	}

	err = uc.producer.PublishAccountCreated(ctx, acc)
	if err != nil {
		return nil, err
	}

	return &pb.CreateAccountReply{
		Data: &pb.CreateAccountReply_Data{
			Id: acc.ID,
		},
	}, nil
}

func (uc *AccountUsecase) GetAccount(ctx context.Context, id string) (*model.Account, error) {
	account, err := uc.repo.FindById(ctx, id)
	return account, err
}

func (uc *AccountUsecase) GetList(ctx context.Context, filter *model.AccountFilter, page hdb.IPaging) ([]*model.Account, error) {
	accounts, err := uc.repo.ListAll(ctx, filter, page)
	return accounts, err
}

func (uc *AccountUsecase) Count(ctx context.Context, filter *model.AccountFilter) (int64, error) {
	count, err := uc.repo.Count(ctx, filter)
	return count, err
}

func (uc *AccountUsecase) Update(ctx context.Context, patch *model.AccountPatch) error {
	err := uc.repo.Update(ctx, patch)
	return err
}
