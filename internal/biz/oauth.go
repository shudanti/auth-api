package biz

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"regexp"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/spf13/cast"
	"gitlab.com/wenill/auth-api/internal/conf"
	"gitlab.com/wenill/auth-api/internal/model"
	"gitlab.com/wenill/go-helper/apierr"
	"gitlab.com/wenill/go-helper/hclaims"
	"gitlab.com/wenill/go-helper/hscope"
	"gitlab.com/wenill/go-helper/htoken"
	"gitlab.com/wenill/go-helper/util/uvar"
	pb "gitlab.com/wenill/protobuf-go/pb/auth/oauth"
	"gitlab.com/wenill/protobuf-go/pb/enumsc"
	"golang.org/x/crypto/bcrypt"
)

type IIdentityClient interface {
	GetUser(ctx context.Context, userID string) (map[string]string, error)
	InspectMembership(ctx context.Context, userID, merchantID string, locationID *string) (*model.InspectMembershipResult, error)
}

type IRefreshTokenRepo interface {
	FindByID(ctx context.Context, id string) (*model.RefreshToken, error)
	UpdateData(ctx context.Context, id string, data map[string]interface{}) error
	FindByUserIDAndMerchantID(ctx context.Context, userID, merchantID string) ([]*model.RefreshToken, error)
	Save(ctx context.Context, token *model.RefreshToken) error
}

type OAuthUsecase struct {
	repo             IAccountRepo
	refreshTokenRepo IRefreshTokenRepo
	sessionRepo      ISessionRepo
	identityClient   IIdentityClient
	log              *log.Helper
	cf               *conf.Config
	publicKey        ed25519.PublicKey
	privateKey       ed25519.PrivateKey
}

func NewOauthUsecase(
	repo IAccountRepo,
	refreshTokenRepo IRefreshTokenRepo,
	sessionRepo ISessionRepo,
	identityClient IIdentityClient,
	logger log.Logger,
	cf *conf.Config,
) *OAuthUsecase {
	return &OAuthUsecase{
		repo:             repo,
		refreshTokenRepo: refreshTokenRepo,
		sessionRepo:      sessionRepo,
		identityClient:   identityClient,
		log:              log.NewHelper(log.With(logger, "biz", "oauth")),
		cf:               cf,
	}
}

func (uc *OAuthUsecase) GetAccessToken(ctx context.Context, req *pb.GetAccessTokenRequest) (*pb.GetAccessTokenReply, error) {
	kind := cast.ToUint8(1)

	acc, err := uc.Login(ctx, &model.Account{
		Username: req.GetClientId(),
		Password: req.GetClientSecret(),
		Kind:     int32(kind),
	})
	if err != nil {
		return nil, err
	}

	uuidV7, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	refreshTokenID := uuidV7.String()

	// Save session to Redis (overwrites any previous session = limit 1 login)
	if err := uc.sessionRepo.Save(ctx, acc.ID, acc.Kind, &SessionData{
		RID:   refreshTokenID,
		Dirty: false,
	}, 30*24*time.Hour); err != nil {
		uc.log.WithContext(ctx).Warnf("failed to save session to redis: %v", err)
	}

	// Embed account info in refresh token so refresh is fully stateless (no DB call)
	// Kind is now a top-level field in RefreshTokenClaims
	rtData := map[string]interface{}{}

	accessToken, exp, err := uc.GenerateAccessToken(acc, uc.cf.GetAuth().GetPrivateKey(), nil, refreshTokenID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := uc.GenerateRefreshToken(acc, uc.cf.GetAuth().GetPrivateKey(), rtData, refreshTokenID)
	if err != nil {
		return nil, err
	}

	return &pb.GetAccessTokenReply{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    exp,
		RefreshToken: refreshToken,
		Scope:        "",
	}, nil
}

func (uc *OAuthUsecase) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenReply, error) {
	claims, err := uc.ValidateRefreshToken(req.GetRefreshToken(), uc.cf.GetAuth().GetPublicKey())
	if err != nil {
		return nil, err
	}

	var rtClaims *htoken.RefreshTokenClaims
	if c, ok := claims.(*htoken.RefreshTokenClaims); ok {
		rtClaims = c
	} else {
		return nil, apierr.NewUnauthorized("invalid token claims type", "A1010")
	}

	userID := rtClaims.UserID
	tokenID := rtClaims.TokenID
	userData := rtClaims.Data

	// Reconstruct account from refresh token JWT claims (no DB call)
	// Use GetKind() from interface which accesses the new top-level Kind field
	userKind := rtClaims.GetKind()

	acc := &model.Account{
		ID:       userID,
		Username: rtClaims.Username,
		Name:     rtClaims.GetName(),
		Kind:     userKind,
		Scopes:   rtClaims.GetScopes(),
	}

	if err := uc.verifySession(ctx, acc, userData, tokenID); err != nil {
		return nil, err
	}

	// Generate new access token with same rid (no new refresh token on normal refresh)
	accessToken, exp, err := uc.GenerateAccessToken(acc, uc.cf.GetAuth().GetPrivateKey(), userData, tokenID)
	if err != nil {
		return nil, err
	}

	return &pb.RefreshTokenReply{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   exp,
		Scope:       "user",
	}, nil
}

// verifySession checks if the session is valid in Redis.
// It returns nil if the session is valid, or an error if it is invalid or expired.
func (uc *OAuthUsecase) verifySession(ctx context.Context, acc *model.Account, userData map[string]interface{}, tokenID string) error {
	// --- Redis session check (fail-open) ---
	session, sessionErr := uc.sessionRepo.Get(ctx, acc.ID, acc.Kind)
	if sessionErr != nil {
		// Redis error → fail-open, log and continue
		uc.log.WithContext(ctx).Warnf("redis session check failed (fail-open): %v", sessionErr)
	} else if session == nil {
		// Cold start: no session in Redis → treat as dirty
		uc.log.WithContext(ctx).Infof("session not found in redis (cold start), validating membership")
		if err := uc.revalidateAndHealSession(ctx, acc, userData, tokenID); err != nil {
			return err
		}
	} else {
		// Session found in Redis
		if session.RID != tokenID {
			// Different rid = another device logged in → reject
			return apierr.NewUnauthorized("session expired, please login again", "A1020")
		}
		if session.Dirty {
			// Role changed → re-validate membership
			if err := uc.revalidateAndHealSession(ctx, acc, userData, tokenID); err != nil {
				return err
			}
		}
	}
	return nil
}

// revalidateAndHealSession checks membership for the current context and self-heals the Redis session.
func (uc *OAuthUsecase) revalidateAndHealSession(ctx context.Context, acc *model.Account, userData map[string]interface{}, tokenID string) error {
	mid, hasMid := userData["mid"].(string)
	if !hasMid {
		// No merchant context → just re-create session as clean
		_ = uc.sessionRepo.Save(ctx, acc.ID, acc.Kind, &SessionData{RID: tokenID, Dirty: false}, 30*24*time.Hour)
		return nil
	}

	// Validate membership for current merchant context
	var locationID *string
	if loc, ok := userData["loc"].(string); ok {
		locationID = &loc
	}
	membership, err := uc.identityClient.InspectMembership(ctx, acc.ID, mid, locationID)
	if err != nil {
		uc.log.WithContext(ctx).Warnf("failed to validate membership during session heal: %v", err)
		// Can't validate → fail-open, allow
		return nil
	}
	if membership == nil || !membership.Valid {
		// Membership revoked → force re-login
		_ = uc.sessionRepo.Delete(ctx, acc.ID, acc.Kind)
		return apierr.NewUnauthorized("membership revoked, please login again", "A1021")
	}

	// Update role in userData if it changed
	userData["rol"] = uvar.ToEnum[enumsc.Role](membership.Role)

	// Self-heal: re-create session as clean
	_ = uc.sessionRepo.Save(ctx, acc.ID, acc.Kind, &SessionData{RID: tokenID, Dirty: false}, 30*24*time.Hour)
	return nil
}

func (uc *OAuthUsecase) UpdateRefreshTokenData(ctx context.Context, userID, merchantID string, data map[string]interface{}) error {
	tokens, err := uc.refreshTokenRepo.FindByUserIDAndMerchantID(ctx, userID, merchantID)
	if err != nil {
		return err
	}
	for _, t := range tokens {
		if err := uc.refreshTokenRepo.UpdateData(ctx, t.ID, data); err != nil {
			uc.log.WithContext(ctx).Warnf("failed to update refresh token data for token %s: %v", t.ID, err)
		}
	}
	return nil
}

func (uc *OAuthUsecase) SwitchContext(ctx context.Context, req *pb.SwitchContextRequest) (*pb.SwitchContextReply, error) {
	// Get user from context (validated by middleware)
	claims, err := hclaims.GetRequireClaims(ctx)
	if err != nil {
		return nil, apierr.NewUnauthorized("invalid token", "A1010")
	}

	var atClaims *htoken.AccessTokenClaims
	if c, ok := claims.(*htoken.AccessTokenClaims); ok {
		atClaims = c
	} else {
		return nil, apierr.NewUnauthorized("invalid token claims type", "A1010")
	}

	userID := atClaims.UserID

	// Validate the refresh token from the request
	if req.GetRefreshToken() == "" {
		return nil, apierr.NewBadRequest("refresh_token is required", "A1016")
	}
	rtClaims, err := uc.ValidateRefreshToken(req.GetRefreshToken(), uc.cf.GetAuth().GetPublicKey())
	if err != nil {
		return nil, apierr.NewUnauthorized("invalid refresh token", "A1010")
	}
	rtc, ok := rtClaims.(*htoken.RefreshTokenClaims)
	if !ok || rtc.UserID != userID {
		return nil, apierr.NewUnauthorized("refresh token user mismatch", "A1010")
	}

	// Get account from DB to check Kind
	acc, err := uc.repo.FindById(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Verify session consistency using the same verification logic as RefreshToken
	// Use rtc.Data for userData
	if err := uc.verifySession(ctx, acc, rtc.Data, rtc.TokenID); err != nil {
		return nil, err
	}

	isAdmin := acc.Kind == int32(enumsc.UserKind_ADMIN)

	// Generate new rid for the new refresh token
	newUUID, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	newRID := newUUID.String()

	// Branch 1: Switch to a specific UserKind (e.g., back to Admin)
	if req.ToUserKind != nil {
		targetKind := *req.ToUserKind

		// Only allow switching to ADMIN if the user is actually an Admin
		if targetKind == enumsc.UserKind_ADMIN {
			if !isAdmin {
				return nil, apierr.NewForbidden("not authorized to switch to admin", "A1013")
			}

			// Issue new refresh token with no context (admin mode) but with account info
			// Kind is handled by GenerateRefreshToken via acc.Kind
			adminRtData := map[string]interface{}{}
			refreshToken, err := uc.GenerateRefreshToken(acc, uc.cf.GetAuth().GetPrivateKey(), adminRtData, newRID)
			if err != nil {
				return nil, err
			}

			// Update Redis with new rid
			if err := uc.sessionRepo.Save(ctx, acc.ID, acc.Kind, &SessionData{RID: newRID, Dirty: false}, 30*24*time.Hour); err != nil {
				uc.log.WithContext(ctx).Warnf("failed to update session in redis: %v", err)
			}

			// Generate Admin token with no scoped data
			accessToken, exp, err := uc.GenerateAccessToken(acc, uc.cf.GetAuth().GetPrivateKey(), nil, newRID)
			if err != nil {
				return nil, err
			}

			return &pb.SwitchContextReply{
				AccessToken:  accessToken,
				TokenType:    "Bearer",
				ExpiresIn:    exp,
				RefreshToken: refreshToken,
			}, nil
		}

		// For other UserKind switches, fall through to merchant logic or return error
		return nil, apierr.NewBadRequest("unsupported user kind for switch", "A1014")
	}

	// Branch 2: Switch to Merchant context
	merchantID := req.GetMerchantId()
	if merchantID == "" {
		return nil, apierr.NewBadRequest("merchant_id is required", "A1015")
	}

	var locationID *string
	if req.LocationId != nil {
		locationID = req.LocationId
	}

	var role int32

	// Admin bypass: Admins can switch to any merchant without membership
	if isAdmin {
		role = int32(enumsc.Role_ROLE_MERCHANT_OWNER)
	} else {
		// Normal user: Validate membership via identity-api
		membership, err := uc.identityClient.InspectMembership(ctx, userID, merchantID, locationID)
		if err != nil {
			uc.log.WithContext(ctx).Warnw("failed to inspect membership", "user_id", userID, "merchant_id", merchantID, "error", err)
			return nil, apierr.NewInternalServer("failed to verify membership", "A1011")
		}

		if membership == nil || !membership.Valid {
			return nil, apierr.NewForbidden("no access to this merchant", "A1012")
		}
		role = membership.Role
	}

	// Build scoped data (embedded in JWT refresh token claims)
	// Kind is handled by GenerateRefreshToken via accForToken.Kind
	data := map[string]interface{}{
		"mid": merchantID,
		"rol": role,
	}
	if locationID != nil {
		data["loc"] = *locationID
	}
	// ukd is no longer needed in data map as Kind is top-level
	// if isAdmin {
	// 	data["ukd"] = cast.ToString(int32(enumsc.UserKind_USER))
	// }

	// When switching to merchant context, the token Kind should be USER
	accForToken := *acc
	if isAdmin {
		accForToken.Kind = int32(enumsc.UserKind_USER)
	}

	// Issue new refresh token with context in JWT claims
	refreshToken, err := uc.GenerateRefreshToken(&accForToken, uc.cf.GetAuth().GetPrivateKey(), data, newRID)
	if err != nil {
		return nil, err
	}

	// Update Redis with new rid
	if err := uc.sessionRepo.Save(ctx, acc.ID, accForToken.Kind, &SessionData{RID: newRID, Dirty: false}, 30*24*time.Hour); err != nil {
		uc.log.WithContext(ctx).Warnf("failed to update session in redis: %v", err)
	}

	// Generate scoped access token
	accessToken, exp, err := uc.GenerateAccessToken(&accForToken, uc.cf.GetAuth().GetPrivateKey(), data, newRID)
	if err != nil {
		return nil, err
	}

	return &pb.SwitchContextReply{
		AccessToken:  accessToken,
		TokenType:    "Bearer",
		ExpiresIn:    exp,
		RefreshToken: refreshToken,
	}, nil
}

func (uc *OAuthUsecase) GenerateAccessToken(account *model.Account, privateKey string, data map[string]interface{}, refreshTokenID string) (string, int32, error) {
	expire := time.Hour

	scopesHash, err := hscope.EncodeScopes(account.Scopes)
	if err != nil {
		return "", 0, err
	}

	claims := htoken.AccessTokenClaims{
		UserID:         account.ID,
		Name:           account.Name,
		Username:       account.Username,
		Kind:           account.Kind,
		ScopesHash:     scopesHash,
		Version:        uc.cf.GetAuth().GetVersion(),
		TokenType:      htoken.AccessTokenType,
		Data:           data,
		RefreshTokenID: refreshTokenID,
		BaseToken: htoken.BaseToken{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expire)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	privateKeyBytes, _ := base64.StdEncoding.DecodeString(privateKey)

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, &claims)
	ss, err := token.SignedString(ed25519.PrivateKey(privateKeyBytes))
	if err != nil {
		return "", 0, err
	}

	return ss, int32(expire.Seconds()), nil
}

func (uc *OAuthUsecase) GenerateRefreshToken(account *model.Account, privateKey string, data map[string]interface{}, tokenID string) (string, error) {
	expire := time.Now().Add(time.Hour * 24 * 30)

	scopesHash, err := hscope.EncodeScopes(account.Scopes)
	if err != nil {
		return "", err
	}

	claims := htoken.RefreshTokenClaims{
		UserID:     account.ID,
		Username:   account.Username,
		Name:       account.Name,
		Kind:       account.Kind,
		TokenType:  htoken.RefreshTokenType,
		Data:       data,
		ScopesHash: scopesHash,
		BaseToken: htoken.BaseToken{
			TokenID:   tokenID,
			ExpiresAt: jwt.NewNumericDate(expire),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	privateKeyBytes, _ := base64.StdEncoding.DecodeString(privateKey)

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, &claims)
	ss, err := token.SignedString(ed25519.PrivateKey(privateKeyBytes))
	if err != nil {
		return "", err
	}

	refreshToken := &model.RefreshToken{
		ID:           tokenID,
		RefreshToken: ss,
		AccountId:    account.ID,
		ExpiresIn:    uint(expire.Unix()), // Using Unix timestamp as uint
		Scope:        "",                  // Scope is not passed to this function currently
		Data:         data,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	if err := uc.refreshTokenRepo.Save(context.Background(), refreshToken); err != nil {
		uc.log.Warnf("failed to save refresh token to db: %v", err)
		return "", err
	}

	return ss, nil
}

func (uc *OAuthUsecase) ValidateRefreshToken(token string, publicKey string) (htoken.IRefreshTokenClaims, error) {
	publicKeyBytes, _ := base64.StdEncoding.DecodeString(publicKey)
	claims, err := htoken.ParseRefreshToken(token, publicKeyBytes)
	return claims, err
}

func (uc *OAuthUsecase) GenerateNewAuthKeyPair(_ context.Context) (ed25519.PublicKey, ed25519.PrivateKey, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, nil, err
	}

	return publicKey, privateKey, nil
}

func (uc *OAuthUsecase) Login(ctx context.Context, g *model.Account) (*model.Account, error) {
	var account *model.Account
	var err error

	if strings.Contains(g.Username, "@") {
		account, err = uc.repo.FindByEmail(ctx, g.Username)
	} else if matched, _ := regexp.MatchString(`^\+?[0-9]+$`, g.Username); matched {
		account, err = uc.repo.FindByPhone(ctx, g.Username)
	} else {
		account, err = uc.repo.FindByUsername(ctx, g.Username)
	}

	if err != nil {
		if errors.IsNotFound(err) {
			return nil, apierr.NewBadRequest("account or password not match", "A1004") // herror:ignore
		}
		return nil, err
	}

	password := []byte(g.Password)
	storedPassword := []byte(account.Password)
	err = bcrypt.CompareHashAndPassword(storedPassword, password)
	if err != nil {
		return nil, apierr.NewBadRequest("account or password not match", "A1004") // herror:ignore
	}

	uc.log.WithContext(ctx).Infow("login_success", account.Username)
	return account, nil
}
