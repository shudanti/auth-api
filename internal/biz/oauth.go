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
	identityClient   IIdentityClient
	log              *log.Helper
	cf               *conf.Config
	publicKey        ed25519.PublicKey
	privateKey       ed25519.PrivateKey
}

func NewOauthUsecase(
	repo IAccountRepo,
	refreshTokenRepo IRefreshTokenRepo,
	identityClient IIdentityClient,
	logger log.Logger,
	cf *conf.Config,
) *OAuthUsecase {
	return &OAuthUsecase{
		repo:             repo,
		refreshTokenRepo: refreshTokenRepo,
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

	accessToken, exp, err := uc.GenerateAccessToken(acc, uc.cf.GetAuth().GetPrivateKey(), nil, refreshTokenID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := uc.GenerateRefreshToken(acc, uc.cf.GetAuth().GetPrivateKey(), nil, refreshTokenID)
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
	acc, err := uc.repo.FindById(ctx, claims.GetUserID())

	if err != nil {
		return nil, err
	}

	var userData map[string]string
	var tokenID string
	if c, ok := claims.(*htoken.RefreshTokenClaims); ok {
		userData = c.Data
		tokenID = c.TokenID
	} else {
		// Fallback or error if claims type is unexpected
		return nil, apierr.NewUnauthorized("invalid token claims type", "A1010")
	}

	if tokenID != "" {
		storedToken, err := uc.refreshTokenRepo.FindByID(ctx, tokenID)
		if err == nil && storedToken != nil {
			// Merge data or prefer stored data
			// storedToken.Data is map[string]interface{}. Need conversion.
			userData = make(map[string]string)
			for k, v := range storedToken.Data {
				userData[k] = cast.ToString(v)
			}
			// Override account Kind if stored in refresh token data
			if ukd, ok := storedToken.Data["ukd"]; ok {
				acc.Kind = cast.ToInt32(ukd)
			}
		} else {
			uc.log.WithContext(ctx).Warnf("refresh token not found in db: %s", tokenID)
		}
	}

	uuidV7, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	refreshTokenID := uuidV7.String()

	accessToken, exp, err := uc.GenerateAccessToken(acc, uc.cf.GetAuth().GetPrivateKey(), userData, refreshTokenID)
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

	// Get account from DB to check Kind
	acc, err := uc.repo.FindById(ctx, userID)
	if err != nil {
		return nil, err
	}

	isAdmin := acc.Kind == int32(enumsc.UserKind_ADMIN)

	// Branch 1: Switch to a specific UserKind (e.g., back to Admin)
	if req.ToUserKind != nil {
		targetKind := *req.ToUserKind

		// Only allow switching to ADMIN if the user is actually an Admin
		if targetKind == enumsc.UserKind_ADMIN {
			if !isAdmin {
				return nil, apierr.NewForbidden("not authorized to switch to admin", "A1013")
			}

			// Clear context in refresh token
			emptyData := map[string]interface{}{
				"mid": nil,
				"loc": nil,
				"rol": nil,
				"ukd": nil,
			}
			if rid, ok := atClaims.Data["rid"]; ok {
				if err := uc.refreshTokenRepo.UpdateData(ctx, rid, emptyData); err != nil {
					uc.log.WithContext(ctx).Warnw("failed to clear refresh token data", "user_id", userID, "rid", rid, "error", err)
				}
			} else {
				uc.log.WithContext(ctx).Warnf("rid claim not found in access token, cannot clear refresh token data")
			}

			// Generate Admin token with no scoped data
			// Re-use request claims ID if possible? No, generating new access token.
			// Ideally we should pass the same RID to maintain session.
			rid := atClaims.Data["rid"]
			accessToken, exp, err := uc.GenerateAccessToken(acc, uc.cf.GetAuth().GetPrivateKey(), nil, rid)
			if err != nil {
				return nil, err
			}

			return &pb.SwitchContextReply{
				AccessToken: accessToken,
				TokenType:   "Bearer",
				ExpiresIn:   exp,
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

	var role string

	// Admin bypass: Admins can switch to any merchant without membership
	if isAdmin {
		role = enumsc.Role_ROLE_MERCHANT_OWNER.String()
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

	// Build scoped data (keys match MERCHANT_PLATFORM_DESIGN.md: mid, loc, rol)
	data := map[string]string{
		"mid": merchantID,
		"rol": role,
	}
	if locationID != nil {
		data["loc"] = *locationID
	}

	// Update refresh token data so future refreshes also return scoped tokens
	dataForDB := map[string]interface{}{
		"mid": merchantID,
		"rol": role,
	}
	if locationID != nil {
		dataForDB["loc"] = *locationID
	}
	// Store UserKind so refresh tokens use the switched Kind
	if isAdmin {
		dataForDB["ukd"] = int32(enumsc.UserKind_USER)
	}

	if rid, ok := atClaims.Data["rid"]; ok {
		if err := uc.refreshTokenRepo.UpdateData(ctx, rid, dataForDB); err != nil {
			uc.log.WithContext(ctx).Warnw("failed to update refresh token data", "user_id", userID, "merchant_id", merchantID, "rid", rid, "error", err)
			// Non-fatal, continue with token generation
		}
	} else {
		uc.log.WithContext(ctx).Warnf("rid claim not found in access token, cannot update refresh token data")
	}

	// When switching to merchant context, the access token Kind should be USER
	accForToken := *acc
	if isAdmin {
		accForToken.Kind = int32(enumsc.UserKind_USER)
	}

	// Generate scoped access token
	rid := atClaims.Data["rid"]
	accessToken, exp, err := uc.GenerateAccessToken(&accForToken, uc.cf.GetAuth().GetPrivateKey(), data, rid)
	if err != nil {
		return nil, err
	}

	return &pb.SwitchContextReply{
		AccessToken: accessToken,
		TokenType:   "Bearer",
		ExpiresIn:   exp,
	}, nil
}

func (uc *OAuthUsecase) GenerateAccessToken(account *model.Account, privateKey string, data map[string]string, refreshTokenID string) (string, int32, error) {
	expire := time.Hour

	scopesHash, err := hscope.EncodeScopes(account.Scopes)
	if err != nil {
		return "", 0, err
	}

	if refreshTokenID != "" {
		if data == nil {
			data = make(map[string]string)
		}
		data["rid"] = refreshTokenID
	}

	claims := htoken.AccessTokenClaims{
		UserID:     account.ID,
		Name:       account.Name,
		Username:   account.Username,
		Kind:       account.Kind,
		ScopesHash: scopesHash,
		Version:    uc.cf.GetAuth().GetVersion(),
		TokenType:  htoken.AccessTokenType,
		Data:       data,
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

func (uc *OAuthUsecase) GenerateRefreshToken(account *model.Account, privateKey string, data map[string]string, tokenID string) (string, error) {
	expire := time.Now().Add(time.Hour * 24 * 30)

	claims := htoken.RefreshTokenClaims{
		UserID:    account.ID,
		Username:  account.Username,
		TokenType: htoken.RefreshTokenType,
		Data:      data,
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

	dataInterface := make(map[string]interface{})
	for k, v := range data {
		dataInterface[k] = v
	}

	refreshToken := &model.RefreshToken{
		ID:           tokenID,
		RefreshToken: ss,
		AccountId:    account.ID,
		ExpiresIn:    uint(expire.Unix()), // Using Unix timestamp as uint
		Scope:        "",                  // Scope is not passed to this function currently
		Data:         dataInterface,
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
