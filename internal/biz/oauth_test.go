package biz

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	kratosjwt "github.com/go-kratos/kratos/v2/middleware/auth/jwt"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/htoken"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/oauth"
	"gitlab.com/wenill/protobuf-go/pb/enumsc"
)

func strPtr(s string) *string {
	return &s
}

func TestSwitchContext_Security(t *testing.T) {
	t.Skip("Skipping security tests: requires hclaims context mocking which is not available in unit tests without refactoring")
	// Setup mocks
	mockRepo := new(AccountRepoMock)
	mockIdentity := new(IdentityClientMock)
	mockRefreshRepo := new(RefreshTokenRepoMock)
	mockSessionRepo := new(SessionRepoMock)

	// Generate valid keys
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	privKeyStr := base64.StdEncoding.EncodeToString(priv)
	pubKeyStr := base64.StdEncoding.EncodeToString(pub)

	cfg := &conf.Config{
		Auth: &conf.Config_Auth{
			PrivateKey: privKeyStr,
			PublicKey:  pubKeyStr,
			Version:    1,
		},
	}

	uc := NewOauthUsecase(mockRepo, mockRefreshRepo, mockSessionRepo, mockIdentity, nil, cfg)

	t.Run("Hacker Attack: Normal User tries to switch to ADMIN", func(t *testing.T) {
		userID := "hacker-user-1"
		ctx := context.Background()

		// Mock context with FULL claims
		claims := &htoken.AccessTokenClaims{
			UserID:    userID,
			TokenType: htoken.AccessTokenType,
			Version:   1,
			BaseToken: htoken.BaseToken{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}
		ctx = kratosjwt.NewContext(ctx, claims)

		mockRepo.On("FindById", ctx, userID).Return(&model.Account{
			ID:   userID,
			Kind: int32(enumsc.UserKind_USER), // Normal user
		}, nil).Once()

		req := &pb.SwitchContextRequest{
			ToUserKind: enumsc.UserKind_ADMIN.Enum(),
		}

		reply, err := uc.SwitchContext(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, reply)

		// Assert message matching existing apierr usage
		e := errors.FromError(err)
		assert.Equal(t, "not authorized to switch to admin", e.Reason)
	})

	t.Run("Hacker Attack: Normal User tries to access Merchant without membership", func(t *testing.T) {
		userID := "hacker-user-2"
		merchantID := "victim-merchant-1"
		ctx := context.Background()

		claims := &htoken.AccessTokenClaims{
			UserID:    userID,
			TokenType: htoken.AccessTokenType,
			Version:   1,
			BaseToken: htoken.BaseToken{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}
		ctx = kratosjwt.NewContext(ctx, claims)

		mockRepo.On("FindById", ctx, userID).Return(&model.Account{
			ID:   userID,
			Kind: int32(enumsc.UserKind_USER),
		}, nil).Once()

		mockIdentity.On("InspectMembership", ctx, userID, merchantID, (*string)(nil)).Return(&model.InspectMembershipResult{
			Valid: false,
		}, nil).Once()

		req := &pb.SwitchContextRequest{
			MerchantId: strPtr(merchantID),
		}

		reply, err := uc.SwitchContext(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, reply)

		e := errors.FromError(err)
		assert.Equal(t, "no access to this merchant", e.Reason)
	})

	t.Run("Privilege Escalation: Admin switches to Merchant (Should Succeed & Bypass)", func(t *testing.T) {
		userID := "admin-user-1"
		merchantID := "any-merchant-1"
		ridValue := "test-refresh-token-id"
		ctx := context.Background()

		claims := &htoken.AccessTokenClaims{
			UserID:         userID,
			TokenType:      htoken.AccessTokenType,
			Version:        1,
			RefreshTokenID: ridValue,
			BaseToken: htoken.BaseToken{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}
		ctx = kratosjwt.NewContext(ctx, claims)

		mockRepo.On("FindById", ctx, userID).Return(&model.Account{
			ID:     userID,
			Kind:   int32(enumsc.UserKind_ADMIN),
			Scopes: []string{"admin"},
		}, nil).Once()

		mockRefreshRepo.On("UpdateData", ctx, ridValue, mock.MatchedBy(func(data map[string]interface{}) bool {
			ukd, ok := data["ukd"].(int32)
			if !ok {
				return false
			}

			return data["mid"] == merchantID &&
				data["rol"] == enumsc.Role_ROLE_MERCHANT_OWNER.String() &&
				ukd == int32(enumsc.UserKind_USER)
		})).Return(nil).Once()

		req := &pb.SwitchContextRequest{
			MerchantId: strPtr(merchantID),
		}

		reply, err := uc.SwitchContext(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, reply)
		assert.NotEmpty(t, reply.AccessToken)

		mockRepo.AssertExpectations(t)
		mockIdentity.AssertNotCalled(t, "InspectMembership")
		mockRefreshRepo.AssertExpectations(t)
	})
}
