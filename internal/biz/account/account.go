package account

import (
	"context"
	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/entity"
	"gitlab.com/wenill/go-helper/hlog"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/account"
)

type IAccountRepo interface {
	Save(context.Context, *entity.Account) (*entity.Account, error)
	Update(context.Context, *entity.Account) (*entity.Account, error)
	FindByUsername(context.Context, string) (*entity.Account, error)
	ListAll(context.Context) ([]*entity.Account, error)
	UsernameExists(context.Context, string) (bool, error)
	FindById(context.Context, uint64) (*entity.Account, error)
}

type AccountUsecase struct {
	repo IAccountRepo
	log  hlog.ILogHelper
	cf   *conf.Config
}

func NewAccountUsecase(
	repo IAccountRepo,
	logger log.Logger,
	cf *conf.Config,
) *AccountUsecase {
	return &AccountUsecase{
		repo: repo,
		log:  log.NewHelper(log.With(logger, "biz", "account")),
		cf:   cf,
	}
}

func (uc *AccountUsecase) CreateAccount(ctx context.Context, req *pb.CreateAccountRequest) (*pb.CreateAccountReply, error) {
	acc, err := uc.Create(ctx, &entity.Account{
		Name:     req.Username,
		Username: req.Username,
		Password: req.Password,
		Kind:     1,
	})
	if err != nil {
		return nil, err
	}

	return &pb.CreateAccountReply{
		Message: "Created " + acc.Username,
	}, err
}

func (uc *AccountUsecase) GetAccount(ctx context.Context, id uint64) (*entity.Account, error) {
	account, err := uc.repo.FindById(ctx, id)
	return account, err
}
