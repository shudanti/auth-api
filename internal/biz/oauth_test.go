package biz

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"io"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/oauth"
	"golang.org/x/crypto/bcrypt"
)

func TestOAuthUsecase_GetAccessToken(t *testing.T) {
	repo := new(AccountRepoMock)
	logger := log.NewStdLogger(io.Discard)

	pub, priv, _ := ed25519.GenerateKey(nil)
	privKeyStr := base64.StdEncoding.EncodeToString(priv)
	pubKeyStr := base64.StdEncoding.EncodeToString(pub)

	cf := &conf.Config{
		Auth: &conf.Config_Auth{
			PrivateKey: privKeyStr,
			PublicKey:  pubKeyStr,
			Version:    1,
		},
	}

	identityClient := new(IdentityClientMock)
	refreshTokenRepo := new(RefreshTokenRepoMock)

	uc := NewOauthUsecase(repo, refreshTokenRepo, identityClient, logger, cf)

	t.Run("should get access token", func(t *testing.T) {
		grantType := "password"
		req := &pb.GetAccessTokenRequest{
			ClientId:     "testuser",
			ClientSecret: "password",
			GrantType:    &grantType,
		}

		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
		expectedAcc := &model.Account{
			ID:       "123",
			Username: "testuser",
			Password: string(hashedPassword),
			Kind:     1,
			Scopes:   []string{"user"},
		}

		ctx := context.Background()
		repo.On("FindByUsername", ctx, "testuser").Return(expectedAcc, nil)
		identityClient.On("GetUser", ctx, "123").Return(map[string]string{"role": "admin"}, nil)

		res, err := uc.GetAccessToken(ctx, req)

		assert.NoError(t, err)
		assert.NotEmpty(t, res.AccessToken)
		assert.NotEmpty(t, res.RefreshToken)
		assert.Equal(t, "Bearer", res.TokenType)
		assert.Equal(t, int32(time.Hour.Seconds()), res.ExpiresIn)

		repo.AssertExpectations(t)
	})
}
