package biz

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/oauth"
	"gitlab.com/wenill/protobuf-go/pb/enumsc"
)

func newTestOAuthUsecase(t *testing.T, repo *AccountRepoMock, identities *AccountIdentityRepoMock, sessions *SessionRepoMock) *OAuthUsecase {
	t.Helper()

	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	cfg := &conf.Config{
		Auth: &conf.Config_Auth{
			PrivateKey:      base64.StdEncoding.EncodeToString(priv),
			PublicKey:       base64.StdEncoding.EncodeToString(pub),
			Version:         1,
			GoogleClientIds: []string{"merchant-web-client-id"},
		},
	}

	uc := NewOauthUsecase(repo, identities, sessions, new(IdentityClientMock), nil, cfg)
	uc.googleIDTokenVerifier = func(_ context.Context, idToken string, audiences []string) (*GoogleIDTokenPayload, error) {
		assert.Equal(t, []string{"merchant-web-client-id"}, audiences)
		switch idToken {
		case "verified-token":
			return &GoogleIDTokenPayload{
				Subject:       "google-sub-1",
				Email:         "owner@example.com",
				EmailVerified: true,
				Name:          "Store Owner",
			}, nil
		case "unverified-token":
			return &GoogleIDTokenPayload{
				Subject:       "google-sub-2",
				Email:         "new@example.com",
				EmailVerified: false,
				Name:          "Unverified User",
			}, nil
		default:
			return nil, errors.Unauthorized("A1030", "invalid google token")
		}
	}
	return uc
}

func TestOAuthUsecase_GoogleLogin(t *testing.T) {
	t.Run("uses linked google identity and returns app tokens", func(t *testing.T) {
		ctx := context.Background()
		repo := new(AccountRepoMock)
		repo.Test(t)
		identities := new(AccountIdentityRepoMock)
		sessions := new(SessionRepoMock)
		uc := newTestOAuthUsecase(t, repo, identities, sessions)

		acc := &model.Account{
			ID:       "account-1",
			Name:     "Store Owner",
			Username: "owner@example.com",
			Email:    "owner@example.com",
			Kind:     int32(enumsc.UserKind_USER),
			Scopes:   []string{"user"},
		}

		identities.On("FindAccountID", ctx, "google", "google-sub-1").Return("account-1", nil).Once()
		repo.On("FindById", ctx, "account-1").Return(acc, nil).Once()
		sessions.On("Save", ctx, "account-1", int32(enumsc.UserKind_USER), mock.AnythingOfType("*biz.SessionData"), sessionDuration).Return(nil).Once()

		reply, err := uc.GoogleLogin(ctx, &pb.GoogleLoginRequest{IdToken: "verified-token"})

		assert.NoError(t, err)
		assert.NotNil(t, reply)
		assert.NotEmpty(t, reply.AccessToken)
		assert.NotEmpty(t, reply.RefreshToken)
		assert.Equal(t, tokenTypeBearer, reply.TokenType)
		identities.AssertExpectations(t)
		repo.AssertExpectations(t)
		sessions.AssertExpectations(t)
	})

	t.Run("creates a user account and links google identity when email is new", func(t *testing.T) {
		ctx := context.Background()
		repo := new(AccountRepoMock)
		repo.Test(t)
		identities := new(AccountIdentityRepoMock)
		sessions := new(SessionRepoMock)
		uc := newTestOAuthUsecase(t, repo, identities, sessions)

		identities.On("FindAccountID", ctx, "google", "google-sub-1").Return("", nil).Once()
		repo.On("FindByEmailAndKind", ctx, "owner@example.com", int32(enumsc.UserKind_USER)).Return(nil, errors.NotFound("A1005", "account not found")).Once()
		repo.On("CheckIfExistsByUniqueKey", ctx, "owner@example.com", "owner@example.com", "", int32(enumsc.UserKind_USER)).Return(false, nil).Once()
		repo.On("Save", ctx, mock.MatchedBy(func(acc *model.Account) bool {
			return acc.Name == "Store Owner" &&
				acc.Username == "owner@example.com" &&
				acc.Email == "owner@example.com" &&
				acc.Kind == int32(enumsc.UserKind_USER) &&
				acc.Plan == int32(enumsc.Plan_FREE) &&
				acc.Status == int32(enumsc.AccountStatus_ENABLE)
		})).Return(&model.Account{
			ID:       "new-account-1",
			Name:     "Store Owner",
			Username: "owner@example.com",
			Email:    "owner@example.com",
			Kind:     int32(enumsc.UserKind_USER),
			Scopes:   []string{"user"},
		}, nil).Once()
		identities.On("Create", ctx, mock.MatchedBy(func(identity *model.AccountIdentity) bool {
			return identity.AccountID == "new-account-1" &&
				identity.Provider == "google" &&
				identity.ProviderSubject == "google-sub-1" &&
				identity.Email == "owner@example.com"
		})).Return(nil).Once()
		sessions.On("Save", ctx, "new-account-1", int32(enumsc.UserKind_USER), mock.AnythingOfType("*biz.SessionData"), sessionDuration).Return(nil).Once()

		reply, err := uc.GoogleLogin(ctx, &pb.GoogleLoginRequest{IdToken: "verified-token"})

		assert.NoError(t, err)
		assert.NotEmpty(t, reply.AccessToken)
		assert.NotEmpty(t, reply.RefreshToken)
		identities.AssertExpectations(t)
		repo.AssertExpectations(t)
		sessions.AssertExpectations(t)
	})

	t.Run("rejects unverified google email", func(t *testing.T) {
		ctx := context.Background()
		repo := new(AccountRepoMock)
		repo.Test(t)
		uc := newTestOAuthUsecase(t, repo, new(AccountIdentityRepoMock), new(SessionRepoMock))

		reply, err := uc.GoogleLogin(ctx, &pb.GoogleLoginRequest{IdToken: "unverified-token"})

		assert.Error(t, err)
		assert.Nil(t, reply)
		e := errors.FromError(err)
		assert.Equal(t, "A1031", e.Metadata["error_code"])
	})
}
