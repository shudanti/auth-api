package biz

import (
	"context"
	"fmt"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/util/uvar"
	"golang.org/x/crypto/bcrypt"
)

// check if account exists by Count
func (uc *AccountUsecase) CheckIfAccountExists(ctx context.Context, g *model.Account) (bool, error) {
	filter := &model.AccountFilter{}
	kind := fmt.Sprintf("%d", g.Kind)

	if g.Phone != "" {
		filter.PhoneKindKey = uvar.Ptr(g.Phone + "_" + kind)
	}

	if g.Email != "" {
		filter.EmailKindKey = uvar.Ptr(g.Email + "_" + kind)
	}

	if g.Username != "" {
		filter.UsernameKindKey = uvar.Ptr(g.Username + "_" + kind)
	}

	count, err := uc.repo.CountOr(ctx, filter)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (uc *AccountUsecase) Create(ctx context.Context, g *model.Account) (*model.Account, error) {
	exists, err := uc.CheckIfAccountExists(ctx, g)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apierr.NewBadRequest("Account exists", "1000")
	}

	password := []byte(g.Password)
	hashedPassword, err := bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("bcrypt error")
	}
	g.Password = string(hashedPassword)
	return uc.repo.Save(ctx, g)
}

func (uc *AccountUsecase) Write(ctx context.Context, g *model.Account) (*model.Account, error) {
	exists, err := uc.repo.UsernameExists(ctx, g.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("username exists")
	}
	return uc.repo.Save(ctx, g)
}
