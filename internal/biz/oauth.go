package biz

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"regexp"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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
	"google.golang.org/api/idtoken"
)

const (
	tokenTypeBearer      = "Bearer"
	sessionDuration      = 30 * 24 * time.Hour
	refreshTokenDuration = 30 * 24 * time.Hour
	accessTokenDuration  = time.Hour
	googleProvider       = "google"
)

var (
	phoneRegexp = regexp.MustCompile(`^\+?[0-9]+$`)
)

type IIdentityClient interface {
	GetUser(ctx context.Context, userID string) (map[string]string, error)
	InspectMembership(ctx context.Context, userID, merchantID string, locationID *string) (*model.InspectMembershipResult, error)
}

type OAuthUsecase struct {
	repo           IAccountRepo
	identityRepo   IAccountIdentityRepo
	sessionRepo    ISessionRepo
	identityClient IIdentityClient
	log            *log.Helper
	cf             *conf.Config
	publicKey      ed25519.PublicKey
	privateKey     ed25519.PrivateKey

	googleIDTokenVerifier func(ctx context.Context, idToken string, audiences []string) (*GoogleIDTokenPayload, error)
}

type GoogleIDTokenPayload struct {
	Subject       string
	Email         string
	EmailVerified bool
	Name          string
}

func NewOauthUsecase(
	repo IAccountRepo,
	identityRepo IAccountIdentityRepo,
	sessionRepo ISessionRepo,
	identityClient IIdentityClient,
	logger log.Logger,
	cf *conf.Config,
) *OAuthUsecase {
	return &OAuthUsecase{
		repo:                  repo,
		identityRepo:          identityRepo,
		sessionRepo:           sessionRepo,
		identityClient:        identityClient,
		log:                   log.NewHelper(log.With(logger, "biz", "oauth")),
		cf:                    cf,
		googleIDTokenVerifier: verifyGoogleIDToken,
	}
}

func verifyGoogleIDToken(ctx context.Context, token string, audiences []string) (*GoogleIDTokenPayload, error) {
	if len(audiences) == 0 {
		return nil, apierr.NewInternalServer("google client id is not configured", "A1033")
	}

	var lastErr error
	for _, audience := range audiences {
		payload, err := idtoken.Validate(ctx, token, audience)
		if err != nil {
			lastErr = err
			continue
		}

		email, _ := payload.Claims["email"].(string)
		emailVerified, _ := payload.Claims["email_verified"].(bool)
		name, _ := payload.Claims["name"].(string)
		return &GoogleIDTokenPayload{
			Subject:       payload.Subject,
			Email:         email,
			EmailVerified: emailVerified,
			Name:          name,
		}, nil
	}

	if lastErr != nil {
		return nil, apierr.NewUnauthorized("invalid google token", "A1030")
	}
	return nil, apierr.NewUnauthorized("invalid google token", "A1030")
}

func (uc *OAuthUsecase) GetAccessToken(ctx context.Context, req *pb.GetAccessTokenRequest) (*pb.GetAccessTokenReply, error) {
	acc, err := uc.Login(ctx, &model.Account{
		Username: req.GetClientId(),
		Password: req.GetClientSecret(),
	})
	if err != nil {
		return nil, err
	}

	uuidV7, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	refreshTokenID := uuidV7.String()

	// Embed account info in refresh token so refresh is fully stateless (no DB call)
	// Kind is now a top-level field in RefreshTokenClaims
	rtData := map[string]interface{}{}

	accessToken, refreshToken, exp, err := uc.generateTokenAndSaveSession(ctx, acc, rtData, refreshTokenID)
	if err != nil {
		return nil, err
	}

	return &pb.GetAccessTokenReply{
		AccessToken:  accessToken,
		TokenType:    tokenTypeBearer,
		ExpiresIn:    exp,
		RefreshToken: refreshToken,
		Scope:        "",
	}, nil
}

func (uc *OAuthUsecase) GoogleLogin(ctx context.Context, req *pb.GoogleLoginRequest) (*pb.GetAccessTokenReply, error) {
	if req.GetIdToken() == "" {
		return nil, apierr.NewBadRequest("id_token is required", "A1032")
	}

	payload, err := uc.googleIDTokenVerifier(ctx, req.GetIdToken(), uc.cf.GetAuth().GetGoogleClientIds())
	if err != nil {
		return nil, err
	}
	if payload.Subject == "" || payload.Email == "" || !payload.EmailVerified {
		return nil, apierr.NewUnauthorized("google email is not verified", "A1031")
	}

	acc, err := uc.findOrCreateGoogleAccount(ctx, payload)
	if err != nil {
		return nil, err
	}

	uuidV7, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}

	accessToken, refreshToken, exp, err := uc.generateTokenAndSaveSession(ctx, acc, map[string]interface{}{}, uuidV7.String())
	if err != nil {
		return nil, err
	}

	return &pb.GetAccessTokenReply{
		AccessToken:  accessToken,
		TokenType:    tokenTypeBearer,
		ExpiresIn:    exp,
		RefreshToken: refreshToken,
		Scope:        "user",
	}, nil
}

func (uc *OAuthUsecase) findOrCreateGoogleAccount(ctx context.Context, payload *GoogleIDTokenPayload) (*model.Account, error) {
	accountID, err := uc.identityRepo.FindAccountID(ctx, googleProvider, payload.Subject)
	if err == nil && accountID != "" {
		return uc.repo.FindById(ctx, accountID)
	}
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}

	acc, err := uc.repo.FindByEmailAndKind(ctx, payload.Email, int32(enumsc.UserKind_USER))
	if err == nil {
		if err := uc.linkGoogleIdentity(ctx, acc.ID, payload); err != nil {
			return nil, err
		}
		return acc, nil
	}
	if err != nil && !errors.IsNotFound(err) {
		return nil, err
	}

	return uc.createGoogleAccount(ctx, payload)
}

func (uc *OAuthUsecase) linkGoogleIdentity(ctx context.Context, accountID string, payload *GoogleIDTokenPayload) error {
	return uc.identityRepo.Create(ctx, &model.AccountIdentity{
		AccountID:       accountID,
		Provider:        googleProvider,
		ProviderSubject: payload.Subject,
		Email:           payload.Email,
	})
}

func (uc *OAuthUsecase) createGoogleAccount(ctx context.Context, payload *GoogleIDTokenPayload) (*model.Account, error) {
	name := strings.TrimSpace(payload.Name)
	if name == "" {
		name = payload.Email
	}

	randomPassword, err := randomSecret()
	if err != nil {
		return nil, err
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(randomPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	acc := &model.Account{
		Name:     name,
		Username: payload.Email,
		Email:    payload.Email,
		Password: string(hashedPassword),
		Kind:     int32(enumsc.UserKind_USER),
		Scopes:   []string{"user"},
		Plan:     int32(enumsc.Plan_FREE),
		Status:   int32(enumsc.AccountStatus_ENABLE),
	}

	exists, err := uc.repo.CheckIfExistsByUniqueKey(ctx, acc.Username, acc.Email, acc.Phone, acc.Kind)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apierr.NewBadRequest("Account exists", "A1001")
	}

	acc, err = uc.repo.Save(ctx, acc)
	if err != nil {
		return nil, err
	}
	if err := uc.linkGoogleIdentity(ctx, acc.ID, payload); err != nil {
		return nil, err
	}
	return acc, nil
}

func randomSecret() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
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
		TokenType:   tokenTypeBearer,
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
		if err := uc.sessionRepo.Save(ctx, acc.ID, acc.Kind, &SessionData{RID: tokenID, Dirty: false}, sessionDuration); err != nil {
			uc.log.WithContext(ctx).Warnf("failed to save session to redis: %v", err)
		}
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
		if err := uc.sessionRepo.Delete(ctx, acc.ID, acc.Kind); err != nil {
			uc.log.WithContext(ctx).Warnf("failed to delete session from redis: %v", err)
		}
		return apierr.NewUnauthorized("membership revoked, please login again", "A1021")
	}

	// Update role in userData if it changed
	userData["rol"] = uvar.ToEnum[enumsc.Role](membership.Role)

	// Self-heal: re-create session as clean
	if err := uc.sessionRepo.Save(ctx, acc.ID, acc.Kind, &SessionData{RID: tokenID, Dirty: false}, sessionDuration); err != nil {
		uc.log.WithContext(ctx).Warnf("failed to save session to redis: %v", err)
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

			accessToken, refreshToken, exp, err := uc.generateTokenAndSaveSession(ctx, acc, adminRtData, newRID)
			if err != nil {
				return nil, err
			}

			return &pb.SwitchContextReply{
				AccessToken:  accessToken,
				TokenType:    tokenTypeBearer,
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

	// When switching to merchant context, the token Kind should be USER
	accForToken := *acc
	if isAdmin {
		accForToken.Kind = int32(enumsc.UserKind_USER)
	}

	accessToken, refreshToken, exp, err := uc.generateTokenAndSaveSession(ctx, &accForToken, data, newRID)
	if err != nil {
		return nil, err
	}

	return &pb.SwitchContextReply{
		AccessToken:  accessToken,
		TokenType:    tokenTypeBearer,
		ExpiresIn:    exp,
		RefreshToken: refreshToken,
	}, nil
}

func (uc *OAuthUsecase) generateTokenAndSaveSession(ctx context.Context, acc *model.Account, data map[string]interface{}, rid string) (accessToken, refreshToken string, exp int32, err error) {
	// Save session to Redis
	if err := uc.sessionRepo.Save(ctx, acc.ID, acc.Kind, &SessionData{
		RID:   rid,
		Dirty: false,
	}, sessionDuration); err != nil {
		uc.log.WithContext(ctx).Warnf("failed to save session to redis: %v", err)
	}

	accessToken, exp, err = uc.GenerateAccessToken(acc, uc.cf.GetAuth().GetPrivateKey(), data, rid)
	if err != nil {
		return "", "", 0, err
	}

	refreshToken, err = uc.GenerateRefreshToken(acc, uc.cf.GetAuth().GetPrivateKey(), data, rid)
	if err != nil {
		return "", "", 0, err
	}

	return accessToken, refreshToken, exp, nil
}

func (uc *OAuthUsecase) GenerateAccessToken(account *model.Account, privateKey string, data map[string]interface{}, refreshTokenID string) (string, int32, error) {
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
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(accessTokenDuration)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	privateKeyBytes, err := base64.StdEncoding.DecodeString(privateKey)
	if err != nil {
		return "", 0, err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, &claims)
	ss, err := token.SignedString(ed25519.PrivateKey(privateKeyBytes))
	if err != nil {
		return "", 0, err
	}

	return ss, int32(accessTokenDuration.Seconds()), nil
}

func (uc *OAuthUsecase) GenerateRefreshToken(account *model.Account, privateKey string, data map[string]interface{}, tokenID string) (string, error) {
	expire := time.Now().Add(refreshTokenDuration)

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

	privateKeyBytes, err := base64.StdEncoding.DecodeString(privateKey)
	if err != nil {
		return "", err
	}

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, &claims)
	ss, err := token.SignedString(ed25519.PrivateKey(privateKeyBytes))
	if err != nil {
		return "", err
	}

	return ss, nil
}

func (uc *OAuthUsecase) ValidateRefreshToken(token string, publicKey string) (htoken.IRefreshTokenClaims, error) {
	publicKeyBytes, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil {
		return nil, err
	}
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
	} else if phoneRegexp.MatchString(g.Username) {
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
