package biz

import (
	"context"
	"fmt"

	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/apierr"
	"golang.org/x/crypto/bcrypt"
)

// check if account exists by unique identifiers (username, email, phone) per kind
func (uc *AccountUsecase) CheckIfAccountExists(ctx context.Context, g *model.Account) (bool, error) {
	return uc.repo.CheckIfExistsByUniqueKey(ctx, g.Username, g.Email, g.Phone, g.Kind)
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
