package biz

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/htoken"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/oauth"
	"gitlab.com/wenill/protobuf-go/pb/enumsc"
)

func TestSwitchContext_SessionCheck(t *testing.T) {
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

	t.Run("SwitchContext should fail if Redis session has different RID (Session Invalidated)", func(t *testing.T) {
		userID := "user-session-check-1"
		merchantID := "merchant-1"
		oldRID := "old-refresh-token-id"
		newRID := "new-refresh-token-id" // This is what Redis has (e.g. from a newer login)

		ctx := context.Background()

		// 1. Setup Context Claims (Access Token)
		// Access token is authenticated via middleware, but SwitchContext mainly relies on RefreshToken.
		// However, it extracts UserID from Access Token claims currently.
		claims := &htoken.AccessTokenClaims{
			UserID:         userID,
			TokenType:      htoken.AccessTokenType,
			RefreshTokenID: oldRID, // Access token is tied to old RID
			BaseToken: htoken.BaseToken{
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
				IssuedAt:  jwt.NewNumericDate(time.Now()),
			},
		}
		// Context with Access Token Claims
		// ctx = kratosjwt.NewContext(ctx, claims) // Incorrect key for hclaims
		ctx = context.WithValue(ctx, "Claims", claims)

		// 2. Setup Refresh Token (The one being used to switch)
		acc := &model.Account{
			ID:       userID,
			Username: "user1",
			Kind:     int32(enumsc.UserKind_USER),
		}
		// Generate a valid refresh token with the *OLD* RID and correct User ID
		// The key is proper validation of this token against Redis state
		rtData := map[string]interface{}{"nam": "User 1", "ukd": "1"}

		// Mock Save for GenerateRefreshToken
		mockRefreshRepo.On("Save", mock.Anything, mock.AnythingOfType("*model.RefreshToken")).Return(nil).Once()

		refreshToken, _ := uc.GenerateRefreshToken(acc, privKeyStr, rtData, oldRID)

		// 3. Mock Redis to return the *NEW* RID (Simulating invalidation)
		// This call is MISSING in current implementation, so this mock expectation will fail or be unused if bug exists
		mockSessionRepo.On("Get", ctx, userID, int32(enumsc.UserKind_USER)).Return(&SessionData{
			RID:   newRID, // Mismatch!
			Dirty: false,
		}, nil).Once()

		// 4. Mock AccountRepo (needed for SwitchContext logic)
		mockRepo.On("FindById", ctx, userID).Return(acc, nil).Once()

		// 5. Execute SwitchContext
		// Bug Reproduction: InspectMembership IS called because Redis check is missing
		mockIdentity.On("InspectMembership", ctx, userID, merchantID, (*string)(nil)).Return(&model.InspectMembershipResult{
			Valid: true,
			Role:  int32(enumsc.Role_ROLE_MERCHANT_OWNER),
		}, nil).Maybe()

		// If it proceeds, it will try to save session.
		// Note: Save uses acc.Kind which is int32.
		mockSessionRepo.On("Save", ctx, userID, mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()

		// And maybe update refresh token data
		// GenerateRefreshToken uses context.Background(), so we must match mock.Anything for context
		mockRefreshRepo.On("Save", mock.Anything, mock.Anything).Return(nil).Maybe()

		req := &pb.SwitchContextRequest{
			RefreshToken: refreshToken,
			MerchantId:   &merchantID,
		}
		reply, err := uc.SwitchContext(ctx, req)

		// 6. Assertions
		// If bug exists: SwitchContext succeeds (err == nil) because it ignores Redis
		// If fixed: SwitchContext fails (err!=nil) because RIDs don't match
		if err == nil {
			t.Log("SwitchContext SUCCEEDED -> Bug Reproduced (Redis session ignored)")
			// assert.Fail(t, "SwitchContext succeeded despite stale refresh token RID (Redis mismatch)")
		} else {
			e := errors.FromError(err)
			if e.Reason == "A1020" { // Session expired code
				t.Log("SwitchContext FAILED with A1020 -> Fix Verified")
			} else {
				t.Logf("SwitchContext FAILED with %v -> Unexpected error", err)
			}
		}
		// We expect failure for a correct implementation
		assert.Error(t, err, "SwitchContext should verify session validity against Redis")
		assert.Nil(t, reply)
	})
}

func TestRefreshToken_SessionCheck(t *testing.T) {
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

	t.Run("RefreshToken should succeed if Redis session matches RID", func(t *testing.T) {
		userID := "user-refresh-check-1"
		rid := "valid-refresh-token-id"
		ctx := context.Background()

		acc := &model.Account{
			ID:       userID,
			Username: "user1",
			Kind:     int32(enumsc.UserKind_USER),
			Scopes:   []string{"user"},
		}

		// 1. Generate Valid Refresh Token
		rtData := map[string]interface{}{"nam": "User 1", "ukd": "1"}
		mockRefreshRepo.On("Save", mock.Anything, mock.Anything).Return(nil).Once()
		refreshToken, _ := uc.GenerateRefreshToken(acc, privKeyStr, rtData, rid)

		// 2. Mock Redis to return correct RID
		mockSessionRepo.On("Get", ctx, userID, int32(enumsc.UserKind_USER)).Return(&SessionData{
			RID:   rid, // Match!
			Dirty: false,
		}, nil).Once()

		// 3. Execute RefreshToken
		// Mock GenerateAccessToken saving (RefreshToken generates access token)
		// GenerateRefreshToken inside actual call also calls Save per logic (GenerateAccessToken -> no repo call, GenerateRefreshToken -> no, wait)
		// RefreshToken only calls GenerateAccessToken. It does NOT call GenerateRefreshToken (unless dirty/cold start logic triggers, but here checking normal flow)
		// Normal flow: verifySession -> OK -> GenerateAccessToken -> Return.
		// It does NOT save new session if OK. And GenerateAccessToken doesn't use repo.

		req := &pb.RefreshTokenRequest{
			RefreshToken: refreshToken,
		}
		reply, err := uc.RefreshToken(ctx, req)

		// 4. Assertions
		assert.NoError(t, err)
		assert.NotNil(t, reply)
		assert.NotEmpty(t, reply.AccessToken)
	})

	t.Run("RefreshToken should fail if Redis session has different RID", func(t *testing.T) {
		userID := "user-refresh-check-2"
		oldRID := "old-rid"
		newRID := "new-rid"
		ctx := context.Background()

		acc := &model.Account{
			ID:       userID,
			Username: "user2",
			Kind:     int32(enumsc.UserKind_USER),
		}

		rtData := map[string]interface{}{"nam": "User 2", "ukd": "1"}
		mockRefreshRepo.On("Save", mock.Anything, mock.Anything).Return(nil).Once()
		refreshToken, _ := uc.GenerateRefreshToken(acc, privKeyStr, rtData, oldRID)

		// Mock Redis mismatch
		mockSessionRepo.On("Get", ctx, userID, int32(enumsc.UserKind_USER)).Return(&SessionData{
			RID:   newRID, // Mismatch!
			Dirty: false,
		}, nil).Once()

		req := &pb.RefreshTokenRequest{
			RefreshToken: refreshToken,
		}
		reply, err := uc.RefreshToken(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, reply)

		e := errors.FromError(err)
		assert.Equal(t, "session expired, please login again", e.Reason)
	})
}
