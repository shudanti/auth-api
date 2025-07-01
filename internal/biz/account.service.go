package biz

import (
	"context"
	"fmt"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/util/uvar"
	"golang.org/x/crypto/bcrypt"
)

func (uc *AccountUsecase) Create(ctx context.Context, g *model.Account) (*model.Account, error) {
	exists, err := uc.repo.UsernameExists(ctx, uvar.Value(g.Username))
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("Username exists")
	}

	password := []byte(g.Password)
	hashedPassword, err := bcrypt.GenerateFromPassword(password, 1)
	if err != nil {
		return nil, fmt.Errorf("bcrypt error")
	}
	g.Password = string(hashedPassword)
	return uc.repo.Save(ctx, g)
}

func (uc *AccountUsecase) Write(ctx context.Context, g *model.Account) (*model.Account, error) {
	exists, err := uc.repo.UsernameExists(ctx, uvar.Value(g.Username))
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("Username exists")
	}
	return uc.repo.Save(ctx, g)
}
