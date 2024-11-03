package account

import (
	"context"
	"fmt"
	"gitlab.com/wenill/auth-api/internal/entity"
	"golang.org/x/crypto/bcrypt"
)

func (uc *AccountUsecase) Create(ctx context.Context, g *entity.Account) (*entity.Account, error) {
	exists, err := uc.repo.UsernameExists(ctx, g.Username)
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

func (uc *AccountUsecase) Write(ctx context.Context, g *entity.Account) (*entity.Account, error) {
	exists, err := uc.repo.UsernameExists(ctx, g.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("Username exists")
	}
	return uc.repo.Save(ctx, g)
}

func (uc *AccountUsecase) Login(ctx context.Context, g *entity.Account) (*entity.Account, error) {
	account, err := uc.repo.FindByUsername(ctx, g.Username)
	if err != nil {
		if err.Error() == "record not found" {
			return nil, fmt.Errorf("username not exists")
		} else {
			return nil, fmt.Errorf("find user error")
		}
	}

	password := []byte(g.Password)
	storedPassword := []byte(account.Password)
	err = bcrypt.CompareHashAndPassword(storedPassword, password)
	if err != nil {
		return nil, fmt.Errorf("password not match")
	}

	uc.log.WithContext(ctx).Infow("login_success", account)
	return account, nil
}
