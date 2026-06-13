package biz

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/hsql"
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
	FindByEmailAndKind(context.Context, string, int32) (*model.Account, error)
	FindByPhone(context.Context, string) (*model.Account, error)
	Count(context.Context, *model.AccountFilter) (int64, error)
	CheckIfExistsByUniqueKey(context.Context, string, string, string, int32) (bool, error)
	ListAll(context.Context, *model.AccountFilter, hsql.IPaging) ([]*model.Account, error)
	UsernameExists(context.Context, string) (bool, error)
	FindById(context.Context, string) (*model.Account, error)
}

type IAccountIdentityRepo interface {
	FindAccountID(ctx context.Context, provider, subject string) (string, error)
	Create(ctx context.Context, identity *model.AccountIdentity) error
}

type AccountUsecase struct {
	repo     IAccountRepo
	producer IAccountProducer
	log      *log.Helper
	cf       *conf.Config
}

func NewAccountUsecase(
	repo IAccountRepo,
	producer IAccountProducer,
	logger log.Logger,
	cf *conf.Config,
) *AccountUsecase {
	uc := &AccountUsecase{
		repo:     repo,
		producer: producer,
		log:      log.NewHelper(log.With(logger, "biz", "account")),
		cf:       cf,
	}

	// Create first account if no accounts exist
	if err := uc.createFirstAccountIfNotExist(context.Background()); err != nil {
		uc.log.Warnf("Failed to create first account: %v", err)
	}

	return uc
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
	case enumsc.UserKind_PARTNER:
		scopes = append(scopes, "partner")
	case enumsc.UserKind_GUEST:
		scopes = append(scopes, "guest")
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

func (uc *AccountUsecase) GetList(ctx context.Context, filter *model.AccountFilter, page hsql.IPaging) ([]*model.Account, error) {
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

func (uc *AccountUsecase) createFirstAccountIfNotExist(ctx context.Context) error {
	// Check if any accounts exist
	count, err := uc.repo.Count(ctx, &model.AccountFilter{})
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	// Get credentials from config
	username := uc.cf.Auth.ClientId
	password := uc.cf.Auth.ClientSecret

	if username == "" || password == "" {
		uc.log.Warn("Skipping first account creation: client_id or client_secret not configured")
		return nil
	}

	// Create account
	_, err = uc.Create(ctx, &model.Account{
		Name:     "Auth Api Service",
		Username: username,
		Password: password, // Plain password, will be hashed in uc.Create
		Scopes:   []string{"admin", "service"},
		Kind:     int32(enumsc.UserKind_SERVICE),
		Plan:     int32(enumsc.Plan_NONE),
		Status:   int32(enumsc.AccountStatus_ENABLE),
	})

	if err == nil {
		uc.log.Info("First account created successfully")
	}
	return err
}
